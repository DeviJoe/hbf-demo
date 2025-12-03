.PHONY: help build up down logs clean test restart stats ui rabbitmq agent1 agent2

help: ## Показать справку
	@echo "HBF Demo - Host-Based Firewall"
	@echo ""
	@echo "Доступные команды:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2}'

build: ## Собрать все Docker образы
	@echo "🔨 Сборка Docker образов..."
	docker-compose build

up: ## Запустить все сервисы
	@echo "🚀 Запуск HBF Demo..."
	docker-compose up -d
	@echo ""
	@echo "✅ Сервисы запущены!"
	@echo "📊 Control Plane UI: http://localhost:8080"
	@echo "🐰 RabbitMQ Management: http://localhost:15672 (guest/guest)"
	@echo ""
	@echo "Для просмотра логов: make logs"

up-build: ## Пересобрать и запустить все сервисы
	@echo "🔨 Пересборка и запуск..."
	docker-compose up -d --build

down: ## Остановить все сервисы
	@echo "🛑 Остановка сервисов..."
	docker-compose down

clean: ## Остановить и удалить все контейнеры, сети и volumes
	@echo "🧹 Очистка..."
	docker-compose down -v --remove-orphans
	@echo "✅ Очистка завершена"

restart: down up ## Перезапустить все сервисы

logs: ## Показать логи всех сервисов
	docker-compose logs -f

logs-control: ## Показать логи Control Plane
	docker-compose logs -f control-plane

logs-agent1: ## Показать логи агента 1
	docker-compose logs -f data-plane-1

logs-agent2: ## Показать логи агента 2
	docker-compose logs -f data-plane-2

logs-rabbitmq: ## Показать логи RabbitMQ
	docker-compose logs -f rabbitmq

stats: ## Показать статистику контейнеров
	docker-compose ps
	@echo ""
	@echo "📊 Статистика Docker:"
	docker stats --no-stream hbf-control-plane hbf-agent-1 hbf-agent-2 hbf-rabbitmq

ui: ## Открыть UI в браузере (macOS)
	@echo "🌐 Открытие UI..."
	open http://localhost:8080

rabbitmq: ## Открыть RabbitMQ Management UI (macOS)
	@echo "🐰 Открытие RabbitMQ Management..."
	open http://localhost:15672

shell-control: ## Войти в контейнер Control Plane
	docker exec -it hbf-control-plane sh

shell-agent1: ## Войти в контейнер агента 1
	docker exec -it hbf-agent-1 sh

shell-agent2: ## Войти в контейнер агента 2
	docker exec -it hbf-agent-2 sh

test-api: ## Тестовые запросы к API
	@echo "🧪 Тестирование API..."
	@echo ""
	@echo "1. Проверка здоровья:"
	curl -s http://localhost:8080/api/health | jq
	@echo ""
	@echo "2. Получение статистики:"
	curl -s http://localhost:8080/api/stats | jq
	@echo ""
	@echo "3. Список правил:"
	curl -s http://localhost:8080/api/rules | jq

create-test-rule: ## Создать тестовое правило
	@echo "📝 Создание тестового правила..."
	curl -X POST http://localhost:8080/api/rules \
		-H "Content-Type: application/json" \
		-d '{ \
			"name": "Block SSH", \
			"direction": "ingress", \
			"action": "drop", \
			"protocol": "tcp", \
			"dest_port": 22, \
			"priority": 100, \
			"enabled": true, \
			"description": "Test rule to block SSH" \
		}' | jq

dev-control: ## Запустить Control Plane локально (для разработки)
	cd control-plane && go run main.go

dev-agent: ## Запустить Data Plane локально (требуется Linux + sudo)
	cd data-plane && sudo go run main.go

deps-control: ## Установить зависимости Control Plane
	cd control-plane && go mod download

deps-agent: ## Установить зависимости Data Plane
	cd data-plane && go mod download

deps: deps-control deps-agent ## Установить все зависимости

format: ## Форматировать Go код
	cd control-plane && go fmt ./...
	cd data-plane && go fmt ./...

lint: ## Проверить код линтером (требуется golangci-lint)
	cd control-plane && golangci-lint run
	cd data-plane && golangci-lint run

demo: clean build up ## Полная подготовка к демонстрации
	@echo ""
	@echo "🎬 Система готова к демонстрации!"
	@echo ""
	@echo "Откройте:"
	@echo "  - Control Plane UI: http://localhost:8080"
	@echo "  - RabbitMQ Management: http://localhost:15672"
	@echo ""
	@echo "Для просмотра логов агентов: make logs-agent1"
	@echo ""

check-requirements: ## Проверить системные требования
	@echo "🔍 Проверка требований..."
	@echo ""
	@echo "Docker version:"
	@docker --version
	@echo ""
	@echo "Docker Compose version:"
	@docker-compose --version
	@echo ""
	@echo "Kernel version:"
	@uname -r
	@echo ""
	@echo "eBPF support:"
	@if [ -d "/sys/fs/bpf" ]; then echo "✅ /sys/fs/bpf exists"; else echo "⚠️  /sys/fs/bpf not found"; fi
	@echo ""

backup-logs: ## Сохранить все логи в файл
	@echo "💾 Сохранение логов..."
	@mkdir -p logs
	docker-compose logs > logs/all-services-$(shell date +%Y%m%d-%H%M%S).log
	@echo "✅ Логи сохранены в директории logs/"

scale-agents: ## Масштабировать количество агентов (usage: make scale-agents N=3)
	@echo "📈 Масштабирование агентов до $(N) инстансов..."
	docker-compose up -d --scale data-plane-2=$(N)

health: ## Проверить здоровье всех сервисов
	@echo "🏥 Проверка здоровья сервисов..."
	@echo ""
	@echo "Control Plane:"
	@curl -s http://localhost:8080/api/health || echo "❌ Недоступен"
	@echo ""
	@echo ""
	@echo "RabbitMQ:"
	@docker exec hbf-rabbitmq rabbitmq-diagnostics check_running || echo "❌ Недоступен"
	@echo ""
	@echo "Агенты:"
	@docker ps --filter name=hbf-agent --format "table {{.Names}}\t{{.Status}}"

monitor: ## Мониторинг в реальном времени
	watch -n 2 'docker stats --no-stream hbf-control-plane hbf-agent-1 hbf-agent-2 hbf-rabbitmq'
