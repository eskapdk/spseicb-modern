# SPSEICB Modern - Full-Stack Boilerplate

Production-ready boilerplate for SPSEICB re-engineering project.

## Tech Stack

- **Backend:** Golang 1.26+ with Gin, GORM, PostgreSQL
- **Frontend:** React 19 + TypeScript + Tanstack ecosystem
- **Infrastructure:** Docker, Docker Compose, GitHub Actions

## Quick Start

```bash
# Start all services
make up

# Run migrations
make migrate-up

# Access applications
# Frontend: http://localhost:5173
# Backend: http://localhost:8080
# Backend Health: http://localhost:8080/health
# pgAdmin: http://localhost:5050 (admin@spseicb.local / admin)

```

## Documentation

See docs/ for complete documentation:

- Design Specification
- Implementation Plans
- Architecture Overview

## Project Structure

```bash
spseicb-modern/
├── backend/     # Golang API (Clean Architecture)
├── frontend/    # React SPA (Feature-based)
├── docs/        # Documentation
└── .github/     # CI/CD workflows
```

## Development

### Prerequisites

- Docker Desktop 24+
- Node.js 20.x LTS
- Go 1.26+
- Make

### Setup

1. Clone repository
2. Copy environment files:

```bash
cp backend/.env.example backend/.env
cp frontend/.env.example frontend/.env
```

1. Start services: make up
2. Run migrations: make migrate-up

### Available Commands

```bash
make up          # Start all Docker services
make down        # Stop all Docker services
make logs        # View Docker logs
make migrate-up  # Run database migrations
make test        # Run all tests (backend + frontend)
make clean       # Clean up containers and volumes
```

### License

MIT
