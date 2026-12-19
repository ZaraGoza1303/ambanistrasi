.PHONY: run build tidy test vet fmt swagger

APP_NAME=ambanistrasi

run:
	go run ./src

build:
	go build -o bin/$(APP_NAME) ./src

tidy:
	go mod tidy

test:
	go test ./...

vet:
	go vet ./...

fmt:
	gofmt -w .

swagger:
	swag init -d ./src -g main.go -o docs
