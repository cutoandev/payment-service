local:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o app-service
	docker rmi -f payment-service-local:1.0
	docker-compose -f ../user-service/docker-compose-local.yml up payment-service -d --force-recreate

dev:
	make dev-close
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o app-service
	docker-compose -f docker-compose-dev.yml up -d --force-recreate

dev-close:
	docker-compose -f docker-compose-dev.yml down
	docker rmi -f payment-service-dev:1.0

prod:
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -o app-service
	docker rmi -f payment-service-prod:1.0
	docker-compose -f docker-compose-prod.yml up -d --force-recreate
