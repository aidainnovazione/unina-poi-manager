package internal

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"poi-manager/internal/config"
	"poi-manager/internal/controller"
	"poi-manager/internal/pb"
	"poi-manager/internal/repository"
	"poi-manager/internal/service"
	"poi-manager/pkg/logger"
	"poi-manager/pkg/utils"

	"strings"
	"sync"

	"poi-manager/pkg/authz"

	"github.com/MicahParks/keyfunc/v3"
	"github.com/golang-jwt/jwt/v5"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	echoSwagger "github.com/swaggo/echo-swagger"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/reflection"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protojson"
)

var once sync.Once

type PoiManager struct {
	version       string
	logger        logger.Logger
	e             *echo.Echo
	repo          *repository.Queries
	grpcConn      *grpc.ClientConn
	poiController *controller.PoiController
}

func Main(version string, e *echo.Echo, logger logger.Logger, repo *repository.Queries) *PoiManager {
	poiService := service.NewPoiService(repo)
	poiController := controller.NewPoiController(poiService, logger)

	return &PoiManager{
		version: version,
		logger:  logger,
		e:       e,
		// repo:    repo,
		repo:          repo,
		poiController: poiController,
	}
}

func (pm *PoiManager) Start() error {

	err := pm.startGrpc()
	if err != nil {
		return err
	}

	err = pm.connectToGrpcServer(context.Background())
	if err != nil {
		return err
	}

	// Load echo middlewares
	pm.loadMiddlewares()

	// Load routes
	pm.LoadRoutes()

	host := config.AppConfig.Service.Host
	port := config.AppConfig.Service.Port
	pm.logger.Infof("Starting server on %s:%d", host, port)
	return pm.e.Start(fmt.Sprintf("%s:%d", host, port))
}

func (pm *PoiManager) startGrpc() error {
	once.Do(func() {
		grpcPort := config.AppConfig.Service.GrpcPort
		address := fmt.Sprintf("%s:%d", config.AppConfig.Service.Host, grpcPort)
		pm.logger.Infof("Starting gRPC server on %d", grpcPort)

		grpcServer := grpc.NewServer(
			grpc.UnaryInterceptor(jwtInterceptor(config.AppConfig.Authentication)),
		)

		go func() {
			lis, err := net.Listen("tcp", address)
			if err != nil {
				return
			}

			// Register reflection service on gRPC server.
			reflection.Register(grpcServer)

			// register grpc services

			pb.RegisterPoiServiceServer(grpcServer, pm.poiController)

			// Serve gRPC server
			grpcServer.Serve(lis)
		}()
	})

	return nil
}

func jwtInterceptor(conf config.AuthenticationConfig) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
		if !conf.Enabled {
			// If authentication is disabled, just call the handler
			return handler(ctx, req)
		}

		// Extract metadata
		md, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			return nil, errors.New("missing metadata")
		}
		// Extract the HTTP request path from metadata
		httpPath := ""
		if pathValues := md.Get("path"); len(pathValues) > 0 {
			httpPath = pathValues[0]
		}
		if isSkipUrls(httpPath, conf.SkipUrls) {
			return handler(ctx, req)
		}

		// Get token from authorization header
		authHeader := md["authorization"]
		if len(authHeader) == 0 {
			return nil, status.Errorf(codes.Unauthenticated, "missing authorization header")
		}

		// Extract token (format: Bearer <token>)
		tokenString := strings.TrimPrefix(authHeader[0], "Bearer ")
		if tokenString == authHeader[0] {
			return nil, status.Errorf(codes.Unauthenticated, "malformed authorization header")
		}

		// Load JWKS
		k, err := keyfunc.NewDefaultCtx(context.Background(), []string{config.AppConfig.Authentication.JwksUrl})
		if err != nil {
			return nil, err
		}

		// Parse and validate the JWT
		token, err := jwt.Parse(tokenString, k.Keyfunc)
		if err != nil || !token.Valid {
			return nil, errors.New("invalid or expired token")
		}

		// get the claims
		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			return nil, errors.New("invalid claims")
		}

		var roles []string
		switch v := claims[config.AppConfig.Authentication.RolesClaim].(type) {
		case string:
			roles = strings.Split(v, ",")
		case []interface{}:
			for _, role := range v {
				if s, ok := role.(string); ok {
					roles = append(roles, s)
				}
			}
		case []string:
			roles = v
		default:
			return nil, errors.New("invalid roles claim in jwt")
		}

		username, ok := claims[config.AppConfig.Authentication.UsernameClaim].(string)
		if !ok {
			return nil, errors.New("invalid username claim in jwt")
		}
		tenant, ok := claims[config.AppConfig.Authentication.TenantClaim].(string)
		if !ok {
			return nil, errors.New("invalid tenant claim in jwt")
		}
		user := authz.User{
			Username: username,
			Tenant:   tenant,
			Groups:   roles,
		}
		ctx = context.WithValue(ctx, authz.UserCtxKey, user)

		// Call the handler if authentication passes
		return handler(ctx, req)
	}
}

// connectToGrpcServer connects to the gRPC server.
func (s *PoiManager) connectToGrpcServer(ctx context.Context) error {

	url := fmt.Sprintf("%s:%d", config.AppConfig.Service.Host, config.AppConfig.Service.GrpcPort)
	conn, err := grpc.NewClient(url, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {

		return err
	}
	s.grpcConn = conn

	return nil
}

func (s *PoiManager) loadMiddlewares() {
	s.e.HideBanner = true

	s.e.Use(
		middleware.Recover(),
	)
}

func isSkipUrls(path string, urls []string) bool {
	for _, url := range urls {
		if path == url || path == "" || strings.HasPrefix(path, url) {
			return true
		}
	}
	return false

}

func (s *PoiManager) LoadRoutes() error {

	// Serve Swagger UI at /swagger
	s.e.GET("/swagger/*", echoSwagger.EchoWrapHandler(
		echoSwagger.DocExpansion("none"),
		echoSwagger.URL("/swagger/doc.json"), // Directly point to your endpoint
	))

	// Serve the OpenAPI file
	s.e.GET("/swagger/doc.json", func(c echo.Context) error {
		return c.File("assets/swagger/metadata.swagger.json")
	})

	marshaler := &runtime.JSONPb{
		MarshalOptions: protojson.MarshalOptions{UseProtoNames: true, EmitUnpopulated: true},
	}

	gwmux := runtime.NewServeMux(
		runtime.WithMarshalerOption("multipart/form-data", &utils.MultipartFormPb{
			Marshaler: marshaler,
		}),
		runtime.WithMetadata(func(ctx context.Context, r *http.Request) metadata.MD {
			md := make(map[string]string)
			if method, ok := runtime.RPCMethod(ctx); ok {
				md["method"] = method
			}
			if pattern, ok := runtime.HTTPPathPattern(ctx); ok {
				md["path"] = pattern
			}
			return metadata.New(md)
		}),
	)

	// Register gRPC services with the gateway
	err := pb.RegisterPoiServiceHandler(context.Background(), gwmux, s.grpcConn)
	if err != nil {
		return fmt.Errorf("failed to register gRPC service: %w", err)
	}

	s.e.Any("/*", echo.WrapHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gwmux.ServeHTTP(w, r)
	})))

	return nil
}
