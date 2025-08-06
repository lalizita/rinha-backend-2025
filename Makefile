
.PHONY: all up down logs ps

all: up

up:
	@echo "Starting all services..."
	@docker compose -f ./payment-processor/docker-compose.yaml up -d
	@docker compose up 

down:
	@echo "Stopping all services..."
	@docker compose down
	@docker compose -f ./payment-processor/docker-compose.yaml down

logs:
	@echo "Showing logs for all services..."
	@docker compose logs -f
	@docker compose -f ./payment-processor/docker-compose.yaml logs -f

ps:
	@echo "Checking status of all services..."
	@docker compose ps
	@docker compose -f ./payment-processor/docker-compose.yaml ps
