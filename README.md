# Compile proto

protoc --go_out=. --go_opt=paths=source_relative \
    --go-grpc_out=. --go-grpc_opt=paths=source_relative \
    greet/greetpb/greet.proto

# Generate go.mod
go mod init

# Generate go.sum
go tidy

# Run server
