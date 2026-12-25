build_proto:
	protoc \
	  --go_out=./library_proto \
	  --go_opt=paths=source_relative \
	  --go-grpc_out=./library_proto \
	  --go-grpc_opt=paths=source_relative \
	  library.proto