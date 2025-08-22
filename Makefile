
.PHONY: build run clean install deps help dev

BINARY_NAME=branchy
BUILD_DIR=./bin
MAIN_FILE=main.go

GREEN=\033[0;32m
YELLOW=\033[1;33m
RED=\033[0;31m
NC=\033[0m

help:
	@echo "$(GREEN)Branchy - TUI Git Client$(NC)"
	@echo ""
	@echo "$(YELLOW)Доступные команды:$(NC)"
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  $(GREEN)%-15s$(NC) %s\n", $$1, $$2}' $(MAKEFILE_LIST)

deps:
	@echo "$(YELLOW)Установка зависимостей...$(NC)"
	go mod download
	go mod tidy

build: deps
	@echo "$(YELLOW)Сборка $(BINARY_NAME)...$(NC)"
	@mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(BINARY_NAME) $(MAIN_FILE)
	@echo "$(GREEN)✓ Сборка завершена: $(BUILD_DIR)/$(BINARY_NAME)$(NC)"

run:
	@echo "$(YELLOW)Запуск $(BINARY_NAME)...$(NC)"
	go run $(MAIN_FILE)

dev: build run

install: build
	@echo "$(YELLOW)Установка $(BINARY_NAME)...$(NC)"
	go install
	@echo "$(GREEN)✓ $(BINARY_NAME) установлен в GOPATH/bin$(NC)"

clean:
	@echo "$(YELLOW)Очистка...$(NC)"
	@rm -rf $(BUILD_DIR)
	@rm -f $(BINARY_NAME)
	@echo "$(GREEN)✓ Очистка завершена$(NC)"

test:
	@echo "$(YELLOW)Запуск тестов...$(NC)"
	go test -v ./...

fmt:
	@echo "$(YELLOW)Форматирование кода...$(NC)"
	go fmt ./...
	@echo "$(GREEN)✓ Код отформатирован$(NC)"

vet:
	@echo "$(YELLOW)Проверка кода...$(NC)"
	go vet ./...
	@echo "$(GREEN)✓ Проверка завершена$(NC)"

lint: fmt vet

check: deps lint test

r: run
b: build
c: clean