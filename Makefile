.SILENT:

main_package_path = ./cmd/todo
bin_name = todoapp
bin_dir = ./bin

compose = docker compose --env-file configs/.env

.PHONY: build
build:
	@mkdir -p ${bin_dir}
	GOARCH=amd64 GOOS=darwin go build -o ${bin_dir}/${bin_name}-darwin ${main_package_path}
	GOARCH=amd64 GOOS=linux go build -o ${bin_dir}/${bin_name}-linux ${main_package_path}
	GOARCH=amd64 GOOS=windows go build -o ${bin_dir}/${bin_name}-windows ${main_package_path}

.PHONY: run
run: build
	${bin_dir}/${bin_name}-windows

.PHONY: clean
clean:
	@echo "Cleaning up..."
	@rm -rf ${bin_dir}

.PHONY: swagger
swagger:
	swag init -g cmd/todo/main.go -o api/docs

.PHONY: deps
deps:
	go mod download
	go mod tidy

.PHONY: lint
lint:
	golangci-lint run

docker-up:
	${compose} up --build

docker-down:
	${compose} down

docker-logs:
	${compose} logs -f

docker-clean:
	${compose} down -v