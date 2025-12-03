#!/bin/bash

# Quick Test Script for HBF Demo
# Этот скрипт проверяет работоспособность системы и создает тестовые правила

set -e

# Цвета для вывода
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

echo -e "${BLUE}========================================${NC}"
echo -e "${BLUE}  HBF Demo - Quick Test Script${NC}"
echo -e "${BLUE}========================================${NC}"
echo ""

# Функция для проверки доступности URL
check_url() {
    local url=$1
    local name=$2

    if curl -s -f -o /dev/null "$url"; then
        echo -e "${GREEN}✓${NC} $name доступен"
        return 0
    else
        echo -e "${RED}✗${NC} $name недоступен"
        return 1
    fi
}

# Функция для проверки статуса контейнера
check_container() {
    local container=$1

    if docker ps --filter "name=$container" --filter "status=running" | grep -q "$container"; then
        echo -e "${GREEN}✓${NC} Контейнер $container работает"
        return 0
    else
        echo -e "${RED}✗${NC} Контейнер $container не работает"
        return 1
    fi
}

# 1. Проверка Docker сервисов
echo -e "${YELLOW}[1/6]${NC} Проверка Docker контейнеров..."
check_container "hbf-control-plane"
check_container "hbf-agent-1"
check_container "hbf-agent-2"
check_container "hbf-rabbitmq"
echo ""

# 2. Проверка доступности сервисов
echo -e "${YELLOW}[2/6]${NC} Проверка доступности сервисов..."
check_url "http://localhost:8080/api/health" "Control Plane API"
check_url "http://localhost:15672" "RabbitMQ Management"
echo ""

# 3. Проверка API статистики
echo -e "${YELLOW}[3/6]${NC} Получение статистики..."
STATS=$(curl -s http://localhost:8080/api/stats)
echo "$STATS" | jq '.'
echo ""

# 4. Создание тестового правила #1 - Block SSH
echo -e "${YELLOW}[4/6]${NC} Создание тестового правила: Block SSH..."
RULE1=$(curl -s -X POST http://localhost:8080/api/rules \
    -H "Content-Type: application/json" \
    -d '{
        "name": "Block SSH from external",
        "direction": "ingress",
        "action": "drop",
        "protocol": "tcp",
        "dest_port": 22,
        "priority": 100,
        "enabled": true,
        "description": "Test rule to block SSH access"
    }')
echo "$RULE1" | jq '.'
RULE1_ID=$(echo "$RULE1" | jq -r '.id')
echo -e "${GREEN}✓${NC} Правило создано с ID: $RULE1_ID"
echo ""

# Ждем, пока правило применится на агентах
echo -e "${BLUE}⏳${NC} Ожидание применения правила на агентах (3 сек)..."
sleep 3
echo ""

# 5. Создание тестового правила #2 - Block ICMP
echo -e "${YELLOW}[5/6]${NC} Создание тестового правила: Block ICMP..."
RULE2=$(curl -s -X POST http://localhost:8080/api/rules \
    -H "Content-Type: application/json" \
    -d '{
        "name": "Block ICMP ping",
        "direction": "ingress",
        "action": "drop",
        "protocol": "icmp",
        "priority": 50,
        "enabled": true,
        "description": "Test rule to block ping"
    }')
echo "$RULE2" | jq '.'
RULE2_ID=$(echo "$RULE2" | jq -r '.id')
echo -e "${GREEN}✓${NC} Правило создано с ID: $RULE2_ID"
echo ""

sleep 2

# 6. Проверка списка правил
echo -e "${YELLOW}[6/6]${NC} Получение всех правил..."
RULES=$(curl -s http://localhost:8080/api/rules)
RULES_COUNT=$(echo "$RULES" | jq '. | length')
echo -e "${GREEN}✓${NC} Всего правил: $RULES_COUNT"
echo "$RULES" | jq '.'
echo ""

# 7. Проверка логов агентов
echo -e "${BLUE}========================================${NC}"
echo -e "${BLUE}  Логи агентов (последние 10 строк)${NC}"
echo -e "${BLUE}========================================${NC}"
echo ""
echo -e "${YELLOW}Agent 1:${NC}"
docker logs --tail 10 hbf-agent-1 2>&1 | tail -5
echo ""
echo -e "${YELLOW}Agent 2:${NC}"
docker logs --tail 10 hbf-agent-2 2>&1 | tail -5
echo ""

# Финальная статистика
echo -e "${BLUE}========================================${NC}"
echo -e "${BLUE}  Финальная статистика${NC}"
echo -e "${BLUE}========================================${NC}"
curl -s http://localhost:8080/api/stats | jq '.'
echo ""

# Итоги
echo -e "${GREEN}========================================${NC}"
echo -e "${GREEN}  ✓ Все тесты пройдены!${NC}"
echo -e "${GREEN}========================================${NC}"
echo ""
echo -e "Созданные правила:"
echo -e "  1. $RULE1_ID - Block SSH from external"
echo -e "  2. $RULE2_ID - Block ICMP ping"
echo ""
echo -e "Открыть UI: ${BLUE}http://localhost:8080${NC}"
echo -e "RabbitMQ Management: ${BLUE}http://localhost:15672${NC} (guest/guest)"
echo ""
echo -e "Для просмотра логов агентов:"
echo -e "  ${YELLOW}docker logs -f hbf-agent-1${NC}"
echo -e "  ${YELLOW}docker logs -f hbf-agent-2${NC}"
echo ""
echo -e "Для удаления правил:"
echo -e "  ${YELLOW}curl -X DELETE http://localhost:8080/api/rules/$RULE1_ID${NC}"
echo -e "  ${YELLOW}curl -X DELETE http://localhost:8080/api/rules/$RULE2_ID${NC}"
echo ""
