.PHONY: help deps deps/up deps/down run/api test clean swagger

# Variáveis
APP_NAME=challenge-api-clean
API_CMD=./cmd/api
PORT=8080

help: ## Mostra esta mensagem de ajuda
	@echo "Comandos disponíveis:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2}'

deps: ## Instala as dependências do projeto
	@echo "Instalando dependências..."
	@go mod download
	@go mod tidy

deps/up: ## Sobe as dependências (Docker Compose)
	@echo "Subindo dependências..."
	@docker-compose up -d

deps/down: ## Para as dependências (Docker Compose)
	@echo "Parando dependências..."
	@docker-compose down

run/api: ## Roda a API
	@echo "Rodando API na porta $(PORT)..."
	@PORT=$(PORT) go run $(API_CMD)/main.go

test: ## Roda os testes
	@echo "Rodando testes..."
	@go test -v ./...

test/coverage: ## Roda os testes com cobertura
	@echo "Rodando testes com cobertura..."
	@go test -v -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "Cobertura gerada em coverage.html"

swagger: ## Gera a documentação Swagger
	@echo "Gerando documentação Swagger..."
	@swag init -g cmd/api/main.go -o docs

clean: ## Limpa arquivos gerados
	@echo "Limpando arquivos..."
	@rm -f coverage.out coverage.html
	@go clean

build: ## Compila o projeto
	@echo "Compilando projeto..."
	@go build -o bin/$(APP_NAME) $(API_CMD)/main.go
