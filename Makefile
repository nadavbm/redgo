# docker
up:
	docker-compose down
	docker-compose up -d redis
	sleep 3
	docker-compose up -d --build api
	docker-compose up -d --build backend

down:
	docker-compose down 

# build container
.PHONY: build
build:
	cd api && make build
	sleep 1
	cd backend && make build
