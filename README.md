# qube

Isolated development environments per project. Declare packages in `qube.yaml`, and qube automatically classifies them as tools or services, then spins up Docker containers.

## Install

### From GitHub Releases

Download the latest binary from [Releases](https://github.com/kantahoshino/qube/releases) and place it in your PATH.

```bash
# macOS (Apple Silicon)
curl -Lo qube.tar.gz https://github.com/kantahoshino/qube/releases/latest/download/qube_darwin_arm64.tar.gz
tar xzf qube.tar.gz && mv qube /usr/local/bin/

# macOS (Intel)
curl -Lo qube.tar.gz https://github.com/kantahoshino/qube/releases/latest/download/qube_darwin_amd64.tar.gz
tar xzf qube.tar.gz && mv qube /usr/local/bin/

# Linux (amd64)
curl -Lo qube.tar.gz https://github.com/kantahoshino/qube/releases/latest/download/qube_linux_amd64.tar.gz
tar xzf qube.tar.gz && mv qube /usr/local/bin/
```

### From source

```bash
go install github.com/kantahoshino/qube@latest
```

## Prerequisites

- [Docker](https://docs.docker.com/get-docker/)

## Quick Start

```bash
qube init            # Create qube.yaml
qube add postgres    # Add PostgreSQL
qube add redis       # Add Redis
qube add go          # Add Go toolchain
qube up              # Start everything
```

Connection info is written to `.qube/env`:

```
DATABASE_URL=postgres://qube:qube@localhost:5432/qube?sslmode=disable
REDIS_URL=redis://localhost:6379
```

## Commands

| Command | Description |
|---------|-------------|
| `qube init` | Create a new `qube.yaml` in the current directory |
| `qube add <pkg>` | Add a package |
| `qube remove <pkg>` | Remove a package |
| `qube up` | Start the environment |
| `qube down` | Stop the environment (data persists) |
| `qube destroy` | Stop and remove all data |
| `qube status` | Show environment state |
| `qube list` | List project packages |
| `qube search [query]` | Search available packages |
| `qube shell` | Open a shell in the container |
| `qube run <cmd>` | Run a one-shot command in the container |

## Available Packages

### Tools

| Package | Docker Image |
|---------|-------------|
| go | `golang:latest` |
| node | `node:lts` |
| python | `python:3` |
| rust | `rust:latest` |
| protoc | `namely/protoc-all:latest` |
| golangci-lint | `golangci/golangci-lint:latest` |
| pnpm | `node:lts` |

### Services

| Package | Port | Docker Image |
|---------|------|-------------|
| postgres | 5432 | `postgres:16` |
| mysql | 3306 | `mysql:8` |
| redis | 6379 | `redis:7` |
| mongo | 27017 | `mongo:7` |

## Project Structure

Running `qube up` generates the following in your project:

```
your-project/
├── qube.yaml                    # Your config
└── .qube/
    ├── env                      # Service connection variables
    ├── status.json              # Environment state
    └── generated/
        └── docker-compose.yml   # Auto-generated compose file
```

Add `.qube/` to your `.gitignore`.

## License

MIT
