.PHONY: test race vet build docker
test:
	go test ./... -count=1
race:
	go test -race ./... -count=1
vet:
	go vet ./...
build:
	go build ./...
docker:
	docker build -t xinzhou-specialty-agri-20260823:local .
