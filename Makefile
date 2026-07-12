.PHONY: up down logs migrate-up test clean help

.DEFAULT_GOAL := help

help:
    @echo "Available commands:"
    @echo "  make up          - Start all services"
    @echo "  make down        - Stop all services"
    @echo "  make logs        - View logs"
    @echo "  make migrate-up  - Run migrations"
    @echo "  make test        - Run tests"
    @echo "  make clean       - Clean up"

up:
    docker-compose up -d
    @echo "Services started!"

down:
    docker-compose down

logs:
    docker-compose logs -f

migrate-up:
    cd backend && make migrate-up

test:
    cd backend && make test
    cd frontend && npm test

clean:
    docker-compose down -v
    rm -rf backend/tmp
    rm -rf frontend/node_modules