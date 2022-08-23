dev:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o app-service
	docker rmi -f payment-service-dev:1.0
	docker-compose -f docker-compose-dev.yml up -d --force-recreate

staging:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o app-service
	docker rmi -f payment-service-staging:1.0
	docker-compose -f docker-compose-staging.yml up -d --force-recreate

pro:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o app-service
	docker rmi -f payment-service-pro:1.0
	docker-compose -f docker-compose-pro.yml up -d --force-recreate
