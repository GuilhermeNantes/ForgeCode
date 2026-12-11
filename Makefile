# ForgeCode — Comando CI

.PHONY: all test build fmt vet ci clean run help

# Nome do módulo e binário
BINARY_NAME := forgecode
MAIN_PATH := ./cmd/forgecode

all: help

help: ## Exibe esta ajuda
	@echo "ForgeCode - Modular Developer Toolkit"
	@echo ""
	@echo "Comandos disponíveis:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}'

test: ## Executa todos os testes automatizados
	go test ./...

build: ## Constrói o binário da aplicação
	go build -o $(BINARY_NAME) $(MAIN_PATH)

fmt: ## Formata o código-fonte com gofmt
	gofmt -w .

vet: ## Executa go vet para análise estática
	go vet ./...

ci: fmt vet test build ## Executa o pipeline completo (formatação, vet, teste e build)

run: build ## Constrói e executa o binário
	./$(BINARY_NAME)

clean: ## Remove artefatos de build
	rm -f $(BINARY_NAME)

mod-tidy: ## Ajusta as dependências do módulo Go
	go mod tidy
