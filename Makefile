NETWORK_NAME=app-network
COMPOSE_CTRL=docker-compose.controller.yml
COMPOSE_AGENT_WORKER=docker-compose.agent-worker.yml

.PHONY: setup up down restart logs ps clean

setup:
	@swag init -g controller/cmd/main.go -o controller/docs
	@swag init -g worker/cmd/main.go -o worker/docs
	@docker network inspect $(NETWORK_NAME) >/dev/null 2>&1 || \
	docker network create $(NETWORK_NAME)
	@echo "Network $(NETWORK_NAME) is ready."

up: setup
	docker compose -f $(COMPOSE_CTRL) up -d --force-recreate --build
	docker compose -f $(COMPOSE_AGENT_WORKER) up -d --force-recreate --build

down:
	docker compose -f $(COMPOSE_AGENT_WORKER) down
	docker compose -f $(COMPOSE_CTRL) down

ps:
	docker compose -f $(COMPOSE_CTRL) -f $(COMPOSE_AGENT_WORKER) ps

logs:
	docker compose -f $(COMPOSE_CTRL) -f $(COMPOSE_AGENT_WORKER) logs -f

clean: down
	docker network rm $(NETWORK_NAME) || true