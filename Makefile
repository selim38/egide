# Raccourcis pour les commandes courantes. « make » sans argument affiche l'aide.
.DEFAULT_GOAL := help

.PHONY: help build test lint check

help: ## Affiche cette aide
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "  make %-8s %s\n", $$1, $$2}'

build: ## Compile bin/egide
	go build -o bin/egide ./cmd/egide

test: ## Tests, avec le détecteur d'accès concurrents
	go test -race ./...

lint: ## golangci-lint
	golangci-lint run ./...

check: lint test ## Ce que la CI exécute
