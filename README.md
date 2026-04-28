# poi-manager

A Go microservice that manages **Points of Interest (POIs)** — geolocated places (monuments, fountains, bus stops, etc.) — for mobility applications. It exposes both a **gRPC** API and a **REST** API (via [grpc-gateway](https://github.com/grpc-ecosystem/grpc-gateway)) and supports bulk upload from CSV/GeoJSON.

## Features

- CRUD on POIs (single and batch)
- Bulk upload from **CSV** or **GeoJSON** with automatic field validation and duplicate detection
- List endpoint with pagination, sorting, and filtering by category / free-text search
- **GeoJSON export** by bounding box (`min_lat`, `max_lat`, `min_lon`, `max_lon`) — drop-in for Leaflet, Mapbox, OpenLayers, etc.
- JWT authentication via [Casdoor](https://casdoor.org/) (or any OIDC provider exposing JWKS)
- Auto-generated OpenAPI / Swagger docs

## Tech stack

- Go 1.24
- gRPC + grpc-gateway (REST is generated from `.proto`)
- PostgreSQL (TimescaleDB image works fine — no time-series features required)
- [sqlc](https://sqlc.dev/) for type-safe queries
- [goreleaser](https://goreleaser.com/) for release builds

## Repository layout

```
cmd/                Service entrypoint and runtime resources
  main.go
  res/configuration.yaml      Default config (uses placeholders — see Configuration)
  assets/swagger/             Auto-generated OpenAPI specs
internal/           Business logic (handlers, repository, models, dtos)
internal/pb/        Generated Go code from .proto
proto/              Protobuf definitions (REST + gRPC contract)
docker/             Dockerfile and docker config overlay
docker-compose.yaml Local PostgreSQL for development
italian_pois.csv    Sample bulk-upload file
poi-manager.http    Example HTTP requests (REST Client format)
sqlc.yaml           sqlc generation config
.goreleaser.yaml    Release build config
Makefile            Common build/codegen targets
```

## Quickstart

```bash
# 1. Clone and configure
cp .env.example .env
# edit .env with your DB password and Casdoor URL

# 2. Start PostgreSQL
docker compose up -d

# 3. Edit cmd/res/configuration.yaml — replace REPLACE_ME for the DB password
#    and set authentication.jwksUrl to your Casdoor / OIDC JWKS URL.

# 4. Build and run
go build -o poi-manager ./cmd
./poi-manager
```

The service listens on:

| Port | Protocol | Purpose |
|---|---|---|
| `9090` | REST  | HTTP API (grpc-gateway) |
| `9091` | gRPC  | Native gRPC API |

OpenAPI / Swagger UI is served alongside the REST API (see `cmd/assets/swagger/`).

## Configuration

Runtime config is loaded from `cmd/res/configuration.yaml` (or a file pointed to by `--config`). The committed file contains placeholders only:

| Section | Key | Notes |
|---|---|---|
| `service` | `port`, `grpcPort` | Bind ports |
| `database` | `host`, `port`, `username`, `password`, `database` | Replace `REPLACE_ME` for the password (or load from env) |
| `authentication` | `enabled`, `jwksUrl`, `usernameClaim`, `tenantClaim`, `rolesClaim`, `skipUrls` | Set `jwksUrl` to your Casdoor `/.well-known/jwks` endpoint |

For Docker, `docker/res/configuration.yaml` is used and the host points to `host.docker.internal`.

## Development

```bash
# Generate Go code from .proto (REST + gRPC + Swagger)
make proto

# Generate type-safe DB queries from sqlc.yaml
make sqlc-generate

# Snapshot release build
make release
```

## API examples

See [`poi-manager.http`](./poi-manager.http) for ready-to-run requests. The flow is: get a Bearer token from your OIDC provider, then hit the REST endpoints.

```http
# List POIs
GET http://localhost:9090/api/v1/pois?limit=100&offset=0
Authorization: Bearer <token>

# Bounding-box GeoJSON
GET http://localhost:9090/api/v1/pois/geojson?min_lat=45.0&max_lat=46.0&min_lon=9.0&max_lon=10.0
Authorization: Bearer <token>

# Bulk upload (CSV)
POST http://localhost:9090/api/v1/pois/upload
Authorization: Bearer <token>
Content-Type: multipart/form-data
# (multipart body with field "file" containing a CSV)
```

A sample CSV is provided in [`italian_pois.csv`](./italian_pois.csv).

## License

See [`LICENSE`](./LICENSE) (add one before publishing — typically MIT or Apache-2.0).
