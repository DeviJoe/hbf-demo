# 📋 HBF Demo - Шпаргалка команд

Быстрая справка по командам для работы с HBF Demo.

## 🚀 Быстрый старт

```bash
# Запуск всей системы
docker-compose up -d --build

# Или через Makefile
make demo
```

## 🔍 Проверка статуса

```bash
# Статус всех контейнеров
docker-compose ps

# Здоровье системы
make health

# Или вручную
curl http://localhost:8080/api/health
```

## 📊 Доступ к интерфейсам

| Сервис | URL | Логин | Пароль |
|--------|-----|-------|--------|
| Control Plane UI | http://localhost:8080 | - | - |
| RabbitMQ Management | http://localhost:15672 | guest | guest |

## 📝 Логи

```bash
# Все логи в реальном времени
docker-compose logs -f

# Конкретные сервисы
docker logs -f hbf-control-plane
docker logs -f hbf-agent-1
docker logs -f hbf-agent-2
docker logs -f hbf-rabbitmq

# Последние 100 строк
docker logs --tail 100 hbf-agent-1

# С фильтром
docker logs hbf-agent-1 | grep -i "error\|rule"
```

## 🔧 REST API

### Получить все правила
```bash
curl http://localhost:8080/api/rules | jq
```

### Создать правило
```bash
curl -X POST http://localhost:8080/api/rules \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Block SSH",
    "direction": "ingress",
    "action": "drop",
    "protocol": "tcp",
    "dest_port": 22,
    "priority": 100,
    "enabled": true
  }' | jq
```

### Обновить правило
```bash
curl -X PUT http://localhost:8080/api/rules/{rule_id} \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Block SSH - Updated",
    "enabled": false
  }' | jq
```

### Удалить правило
```bash
curl -X DELETE http://localhost:8080/api/rules/{rule_id}
```

### Получить статистику
```bash
curl http://localhost:8080/api/stats | jq
```

## 🎮 Примеры правил

### Блокировка SSH
```bash
curl -X POST http://localhost:8080/api/rules \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Block SSH from external",
    "direction": "ingress",
    "action": "drop",
    "protocol": "tcp",
    "source_ip": "0.0.0.0/0",
    "dest_port": 22,
    "priority": 100,
    "enabled": true,
    "description": "Block all SSH access"
  }'
```

### Блокировка ICMP (ping)
```bash
curl -X POST http://localhost:8080/api/rules \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Block ICMP ping",
    "direction": "ingress",
    "action": "drop",
    "protocol": "icmp",
    "priority": 50,
    "enabled": true,
    "description": "Block all ping requests"
  }'
```

### Разрешить трафик из локальной сети
```bash
curl -X POST http://localhost:8080/api/rules \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Allow local network",
    "direction": "ingress",
    "action": "allow",
    "protocol": "any",
    "source_ip": "192.168.0.0/16",
    "priority": 10,
    "enabled": true,
    "description": "Allow all traffic from local network"
  }'
```

### Блокировка конкретного порта UDP
```bash
curl -X POST http://localhost:8080/api/rules \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Block DNS external",
    "direction": "egress",
    "action": "drop",
    "protocol": "udp",
    "dest_port": 53,
    "priority": 200,
    "enabled": true,
    "description": "Block outgoing DNS to external servers"
  }'
```

## 🐚 Работа с контейнерами

### Войти в контейнер
```bash
# Control Plane
docker exec -it hbf-control-plane sh

# Agent
docker exec -it hbf-agent-1 sh

# RabbitMQ
docker exec -it hbf-rabbitmq sh
```

### Перезапуск сервисов
```bash
# Все сервисы
docker-compose restart

# Конкретный сервис
docker-compose restart data-plane-1
docker-compose restart control-plane
```

### Масштабирование агентов
```bash
# Запустить 5 агентов
docker-compose up -d --scale data-plane-2=5

# Проверить
docker-compose ps
```

## 🧪 Тестирование

### Быстрый тест
```bash
./scripts/quick-test.sh
```

### Ручное тестирование фильтрации
```bash
# 1. Создайте правило для блокировки ICMP
curl -X POST http://localhost:8080/api/rules \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Block ICMP",
    "direction": "ingress",
    "action": "drop",
    "protocol": "icmp",
    "priority": 50,
    "enabled": true
  }'

# 2. Подождите 2-3 секунды

# 3. Попробуйте пинговать агент
docker run -it --rm --network hbf-network alpine ping hbf-agent-1

# Пакеты должны дропаться
```

### Проверка eBPF программ
```bash
# Войти в агент
docker exec -it hbf-agent-1 sh

# Установить bpftool (если нет)
apk add --no-cache bpftool

# Список загруженных программ
bpftool prog list

# Список BPF maps
bpftool map list

# Дамп конкретной map (замените ID)
bpftool map dump id 123
```

## 🛑 Остановка и очистка

```bash
# Остановить все сервисы
docker-compose down

# Остановить и удалить volumes
docker-compose down -v

# Полная очистка (включая образы)
docker-compose down -v --rmi all --remove-orphans

# Или через Makefile
make clean
```

## 📈 Мониторинг

### Статистика ресурсов
```bash
# Реалтайм мониторинг
docker stats

# Через Makefile
make stats
make monitor
```

### Проверка RabbitMQ
```bash
# Статус очередей
docker exec hbf-rabbitmq rabbitmqctl list_queues

# Статус exchanges
docker exec hbf-rabbitmq rabbitmqctl list_exchanges

# Статус подключений
docker exec hbf-rabbitmq rabbitmqctl list_connections
```

## 🐛 Отладка

### Проверка сети
```bash
# Информация о сети
docker network inspect hbf-network

# Проверка связности
docker exec hbf-agent-1 ping hbf-rabbitmq
docker exec hbf-agent-1 ping hbf-control-plane
```

### Проверка eBPF
```bash
# Проверка поддержки eBPF в ядре
uname -r
ls -la /sys/fs/bpf

# Проверка capabilities контейнера
docker inspect hbf-agent-1 | grep -i privileged
docker inspect hbf-agent-1 | grep -A 10 CapAdd

# Проверка BPF filesystem
docker exec hbf-agent-1 ls -la /sys/fs/bpf
```

### Экспорт логов
```bash
# Все логи в файл
docker-compose logs > logs-$(date +%Y%m%d-%H%M%S).txt

# Логи конкретного сервиса
docker logs hbf-agent-1 > agent1-$(date +%Y%m%d-%H%M%S).log

# Через Makefile
make backup-logs
```

## 🔄 Обновление

```bash
# Получить последние изменения
git pull origin main

# Пересобрать и перезапустить
docker-compose down
docker-compose up -d --build

# Проверить
docker-compose ps
./scripts/quick-test.sh
```

## 🎤 Подготовка к демонстрации

```bash
# 1. Полная очистка и запуск
make demo

# 2. Проверка
make health
make stats

# 3. Быстрый тест
./scripts/quick-test.sh

# 4. Открыть UI в браузере (macOS)
make ui

# 5. Открыть RabbitMQ Management (macOS)
make rabbitmq

# 6. Подготовить терминал с логами
docker logs -f hbf-agent-1
```

## 📱 Полезные однострочники

```bash
# Количество правил
curl -s http://localhost:8080/api/rules | jq '. | length'

# Список имен всех правил
curl -s http://localhost:8080/api/rules | jq '.[].name'

# Включенные правила
curl -s http://localhost:8080/api/rules | jq '.[] | select(.enabled==true)'

# Правила с приоритетом < 100
curl -s http://localhost:8080/api/rules | jq '.[] | select(.priority<100)'

# Удалить все правила
curl -s http://localhost:8080/api/rules | jq -r '.[].id' | \
  xargs -I {} curl -X DELETE http://localhost:8080/api/rules/{}

# Перезапустить все агенты
docker ps --filter name=hbf-agent --format "{{.Names}}" | \
  xargs -I {} docker restart {}

# Показать IP адреса всех контейнеров
docker inspect -f '{{.Name}} - {{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}' \
  $(docker ps -q --filter network=hbf-network)
```

## 🎯 Горячие клавиши Make команд

```bash
make help          # Показать все доступные команды
make build         # Собрать образы
make up            # Запустить систему
make down          # Остановить систему
make restart       # Перезапустить
make logs          # Все логи
make logs-agent1   # Логи агента 1
make stats         # Статистика
make clean         # Очистка
make demo          # Полная подготовка к демо
make test-api      # Тест API
```

## 💡 Советы

### Для разработки
```bash
# Локальный запуск Control Plane (без Docker)
cd control-plane
export RABBITMQ_URL="amqp://guest:guest@localhost:5672/"
go run main.go

# Локальный запуск Data Plane (требуется Linux + sudo)
cd data-plane
export RABBITMQ_URL="amqp://guest:guest@localhost:5672/"
export NETWORK_INTERFACE="eth0"
sudo -E go run main.go
```

### Для отладки
```bash
# Verbose логи Docker Compose
docker-compose --verbose up

# Проверка конфигурации
docker-compose config

# Проверка без запуска
docker-compose up --no-start
```

### Для производительности
```bash
# Использовать BuildKit для быстрой сборки
DOCKER_BUILDKIT=1 docker-compose build

# Параллельная сборка
docker-compose build --parallel
```

---

## 🆘 Экстренная помощь

Если что-то сломалось:

```bash
# 1. Полная остановка
docker-compose down -v

# 2. Очистка Docker
docker system prune -a

# 3. Перезапуск Docker (если нужно)
sudo systemctl restart docker

# 4. Свежий старт
docker-compose up -d --build --force-recreate
```

---

**Сохраните эту шпаргалку для быстрого доступа к командам! 📌**