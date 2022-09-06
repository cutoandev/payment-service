dev:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o app-service
	docker rmi -f payment-service-dev:1.0
	docker-compose -f docker-compose-dev.yml up -d --force-recreate

prod:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o app-service
	docker rmi -f payment-service-prod:1.0
	docker-compose -f docker-compose-prod.yml up -d --force-recreate
