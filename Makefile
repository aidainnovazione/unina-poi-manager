.PHONY: sqlc-generate proto release publish

sqlc-generate:
	@sqlc generate

PROTO_DIR=proto
PROTO_OUT=internal/pb
THIRD_PARTY_DIR=third_party

proto:
	@protoc \
		-I proto/ \
		-I $(shell go list -m -f '{{.Dir}}' github.com/grpc-ecosystem/grpc-gateway/v2) \
		--go_out=. \
		--go-grpc_out=. \
		--grpc-gateway_out=. \
		--openapiv2_out=cmd/assets/swagger \
		--openapiv2_opt=allow_merge=true,merge_file_name=poi-manager \
		proto/**/*.proto

release:
	goreleaser release --snapshot --clean

publish:
	goreleaser --clean --skip=validate --skip=announce