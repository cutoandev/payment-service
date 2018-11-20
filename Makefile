local:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o app-service
	docker rmi -f payment-service-local:1.0
	docker-compose -f docker-compose-local.yml up --force-recreate

dev:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o app-service
	docker rmi -f payment-service-dev:1.0
	docker-compose -f docker-compose-dev.yml up --force-recreate

staging:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o app-service
	docker rmi -f payment-service-staging:1.0
	docker-compose -f docker-compose-staging.yml up --force-recreate

pro:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o app-service
	docker rmi -f payment-service-pro:1.0
	docker-compose -f docker-compose-pro.yml up --force-recreate
