.PHONY: build up down logs swagger

build:
	docker-compose build

up:
	docker-compose up -d

down:
	docker-compose down

swagger:
	swag init -g src/main.go --output docs --parseDependency --parseInternal

run-app:
	go run src/main.go