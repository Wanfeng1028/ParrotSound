.PHONY: all server dubbing-service voice-service user-service build gen run-gateway run-dubbing run-voice run-user docker-up docker-down tidy vet test

build: server dubbing-service voice-service user-service

server:
	go build -ldflags="-s -w" -o ./server ./cmd/server

dubbing-service:
	go build -ldflags="-s -w" -o ./dubbing-service ./cmd/dubbing-service

voice-service:
	go build -ldflags="-s -w" -o ./voice-service ./cmd/voice-service

user-service:
	go build -ldflags="-s -w" -o ./user-service ./cmd/user-service

gen:
	kitex -module parrot-backend-go idl/user.thrift
	kitex -module parrot-backend-go idl/voice.thrift
	kitex -module parrot-backend-go idl/dubbing.thrift

run-gateway:
	go run ./cmd/server

run-dubbing:
	go run ./cmd/dubbing-service

run-voice:
	go run ./cmd/voice-service

run-user:
	go run ./cmd/user-service

docker-up:
	docker compose up -d --build

docker-down:
	docker compose down

tidy:
	go mod tidy

vet:
	go vet ./...

test:
	go test ./...
