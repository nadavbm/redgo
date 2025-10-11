NAME ?= redgobackend
TAG ?= latest
REPO ?= nadavbm/${NAME}

# build container
.PHONY: build
build:
	docker build -t ${REPO}:${TAG} .
