package controller

import (
	"context"
	"fmt"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"

	"poi-manager/internal/dtos"
	"poi-manager/internal/model"
	"poi-manager/internal/pb"
	"poi-manager/internal/service"
	"poi-manager/pkg/authz"
	"poi-manager/pkg/logger"
)

type PoiController struct {
	pb.UnimplementedPoiServiceServer
	poiService *service.PoiService
	logger     logger.Logger
}

func NewPoiController(poiService *service.PoiService, logger logger.Logger) *PoiController {
	return &PoiController{poiService: poiService, logger: logger}
}

func (c *PoiController) CreatePoi(ctx context.Context, req *pb.CreatePoiRequest) (*pb.PoiResponse, error) {
	user, err := authz.GetUserFromContext(ctx)
	if err != nil {
		c.logger.Errorf("RegisterTrip error: user not authenticated: %v", err)
		return nil, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	dto := dtos.PoiDTO{
		Poi: &pb.Poi{
			Name:        req.Name,
			Description: req.Description,
			Latitude:    req.Latitude,
			Longitude:   req.Longitude,
		},
	}

	poi, err := c.poiService.CreatePoi(ctx, dto.ToModel(), user.Username, user.Tenant)
	if err != nil {
		return nil, err
	}

	dto.FromModel(poi)
	return &pb.PoiResponse{
		Poi: dto.Poi,
	}, nil
}

func (c *PoiController) CreatePois(ctx context.Context, req *pb.CreatePoisRequest) (*pb.ListPoisResponse, error) {
	user, err := authz.GetUserFromContext(ctx)
	if err != nil {
		c.logger.Errorf("RegisterTrip error: user not authenticated: %v", err)
		return nil, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	pois := make([]dtos.PoiDTO, len(req.Pois))
	for i, p := range req.Pois {
		pois[i] = dtos.PoiDTO{
			Poi: &pb.Poi{
				Name:        p.Name,
				Description: p.Description,
				Latitude:    p.Latitude,
				Longitude:   p.Longitude,
				User:        user.Username,
				Tenant:      user.Tenant,
			},
		}
	}

	models := make([]model.Poi, len(pois))
	for i, dto := range pois {
		models[i] = dto.ToModel()
	}

	createdPois, err := c.poiService.CreatePois(ctx, models)
	if err != nil {
		return nil, err
	}

	response := &pb.ListPoisResponse{}
	for _, poi := range createdPois {
		dto := dtos.PoiDTO{}
		dto.FromModel(&poi)
		response.Pois = append(response.Pois, dto.Poi)
	}

	return response, nil
}

func (c *PoiController) GetPoi(ctx context.Context, req *pb.GetPoiRequest) (*pb.PoiResponse, error) {
	user, err := authz.GetUserFromContext(ctx)
	if err != nil {
		c.logger.Errorf("RegisterTrip error: user not authenticated: %v", err)
		return nil, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	poi, err := c.poiService.GetPoi(ctx, req.Id, user.Tenant)
	if err != nil {
		return nil, err
	}

	dto := dtos.PoiDTO{}
	dto.FromModel(poi)

	return &pb.PoiResponse{
		Poi: dto.Poi,
	}, nil
}

func (c *PoiController) ListPois(ctx context.Context, req *pb.ListPoisRequest) (*pb.ListPoisResponse, error) {
	user, err := authz.GetUserFromContext(ctx)
	if err != nil {
		c.logger.Errorf("RegisterTrip error: user not authenticated: %v", err)
		return nil, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	pois, err := c.poiService.ListPois(ctx, req.Limit, req.Offset, user.Tenant)
	if err != nil {
		return nil, err
	}

	response := &pb.ListPoisResponse{}
	for _, poi := range pois {
		dto := dtos.PoiDTO{}
		dto.FromModel(&poi)
		response.Pois = append(response.Pois, dto.Poi)
	}

	return response, nil
}

func (c *PoiController) UpdatePoi(ctx context.Context, req *pb.UpdatePoiRequest) (*pb.PoiResponse, error) {
	user, err := authz.GetUserFromContext(ctx)
	if err != nil {
		c.logger.Errorf("RegisterTrip error: user not authenticated: %v", err)
		return nil, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	dto := dtos.PoiDTO{
		Poi: &pb.Poi{
			Id:          req.Id,
			Name:        req.Name,
			Description: req.Description,
			Latitude:    req.Latitude,
			Longitude:   req.Longitude,
		},
	}

	updatedPoi, err := c.poiService.UpdatePoi(ctx, dto.ToModel(), user.Username, user.Tenant)
	if err != nil {
		return nil, err
	}

	dto.FromModel(updatedPoi)
	return &pb.PoiResponse{
		Poi: dto.Poi,
	}, nil
}

func (c *PoiController) DeletePoi(ctx context.Context, req *pb.DeletePoiRequest) (*emptypb.Empty, error) {
	user, erro := authz.GetUserFromContext(ctx)
	if erro != nil {
		c.logger.Errorf("RegisterTrip error: user not authenticated: %v", erro)
		return nil, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	err := c.poiService.DeletePoi(ctx, req.Id, user.Username, user.Tenant)
	if err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

func (c *PoiController) ListPoisGeoJSONByBBox(ctx context.Context, req *pb.ListPoisGeoJSONByBBoxRequest) (*pb.ListPoisGeoJSONByBBoxResponse, error) {
	user, err := authz.GetUserFromContext(ctx)
	if err != nil {
		c.logger.Errorf("ListPoisGeoJSONByBBox error: user not authenticated: %v", err)
		return nil, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	geojson, err := c.poiService.ListPoisGeoJSONByBBox(ctx, req.MinLat, req.MaxLat, req.MinLon, req.MaxLon, user.Tenant)
	if err != nil {
		return nil, err
	}

	return &pb.ListPoisGeoJSONByBBoxResponse{
		Geojson: geojson,
	}, nil
}

func (c *PoiController) UploadFile(ctx context.Context, req *pb.PoiUploadFileRequest) (*pb.PoiUploadFileResponse, error) {
	user, erro := authz.GetUserFromContext(ctx)
	if erro != nil {
		c.logger.Errorf("RegisterTrip error: user not authenticated: %v", erro)
		return nil, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	if req.File == nil || req.File.Content == nil {
		return nil, fmt.Errorf("file is required")
	}

	var poiDtos []*dtos.PoiDTO
	var err error

	poiDto := &dtos.PoiDTO{}
	switch req.File.ContentType {
	// read the csv file and print rows
	case "text/csv", "application/csv", "text/comma-separated-values":
		poiDtos, err = poiDto.ReadCSV(req.File.Content)
		if err != nil {
			return nil, status.Errorf(codes.InvalidArgument, "failed to read csv file: %s", err.Error())
		}
	case "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", "application/vnd.ms-excel":
		poiDtos, err = poiDto.ReadXLS(req.File.Content)
		if err != nil {
			return nil, status.Errorf(codes.InvalidArgument, "failed to read xlsx file: %s", err.Error())
		}
	default:
		return nil, status.Errorf(codes.InvalidArgument, "unsupported file type: %s", req.File.ContentType)
	}

	poi := make([]model.Poi, 0)
	for _, poiDto := range poiDtos {
		model := poiDto.ToModel()
		model.User = user.Username
		model.Tenant = user.Tenant
		poi = append(poi, model)
	}

	_, err = c.poiService.CreatePois(ctx, poi)
	if err != nil {
		return nil, fmt.Errorf("failed to upload POIs: %w", err)
	}

	return &pb.PoiUploadFileResponse{
		Filename: req.File.Filename,
		Message:  "Poi uploaded successfully",
	}, nil
}
