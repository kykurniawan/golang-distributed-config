# Distributed Config

This project separates the **Controller** and **Agent/Worker** services into two distinct Docker Compose files to allow for independent lifecycles while maintaining connectivity via a shared network.

## Project Structure

- `docker-compose.controller.yml`: Manages the Controller service and its persistent data.
- `docker-compose.agent-worker.yml`: Manages the Worker and Agent services.
- `Makefile`: Automates the network creation and container management.

---

## Prerequisites

- **Docker** and **Docker Compose** installed.
- **Make** installed (standard on Linux/macOS; for Windows, use WSL or Git Bash).

---

## Getting Started

### 1. Build and Start Services

To create the shared network and launch all services simultaneously, run:

```bash
make up

```

_This command creates the `app-network`, builds the images, and starts the containers in the background._

### 2. Check Service Status

To see which containers are running and their current health:

```bash
make ps

```

### 3. Monitor Logs

To follow the output from all services (Controller, Worker, and Agent):

```bash
make logs

```

---

## Lifecycle Management

| Command      | Action                                                    |
| ------------ | --------------------------------------------------------- |
| `make up`    | Create network and start all services                     |
| `make down`  | Stop and remove all containers                            |
| `make clean` | Stop containers and **delete** the shared network         |
| `make setup` | Only create the `app-network` (run automatically by `up`) |

---

## Service Communication

The services communicate across Compose files using a dedicated external bridge network named **`app-network`**.

- **Controller URL**: reachable by the agent at `http://controller:8080`
- **Worker URL**: reachable by the agent at `http://worker:8081`

---

## Troubleshooting

If you encounter a "network not found" error, ensure you have run `make setup` or `make up`. The services are configured with `external: true` for the network, meaning they expect the network to exist before they start.

## Available Environment Variables

### Controller

| Variable | Description | Example |
| -------- | ----------- | ------- |
| `AGENT_SECRET` | Agent secret used for authentication | `agent-secret` |
| `ADMIN_SECRET` | Admin secret used for authentication | `admin-secret` |
| `DATABASE_PATH` | Path to the SQLite database | `controller.db` |

### Agent

| Variable | Description | Example |
| -------- | ----------- | ------- |
| `CONTROLLER_URL` | Controller URL | `http://controller:8080` |
| `WORKER_URL` | Worker URL | `http://worker:8081` |
| `AGENT_SECRET` | Agent secret used for authentication | `agent-secret` |