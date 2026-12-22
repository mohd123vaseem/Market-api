.PHONY: build run

build :
	go build -o bin/api.exe ./cmd/api

run : build
	@./bin/api.exe

migrate-up : 
# 	@echo "Running migrations..."
	@go run ./cmd/migrate/main.go up

migrate-down : 
# 	@echo "Rolling back migrations..."
	@go run ./cmd/migrate/main.go down