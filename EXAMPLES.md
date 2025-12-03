# 🎯 HBF Demo - Примеры использования

Практические примеры использования HBF Demo для различных сценариев сетевой безопасности.

## 📚 Содержание

1. [Базовая защита](#базовая-защита)
2. [DDoS Protection](#ddos-protection)
3. [Микросегментация](#микросегментация)
4. [Zero Trust Network](#zero-trust-network)
5. [Compliance и Audit](#compliance-и-audit)
6. [Kubernetes Integration](#kubernetes-integration)
7. [Multi-tenant окружения](#multi-tenant-окружения)

---

## 🛡️ Базовая защита

### Сценарий 1: Защита базовых сервисов

Закрываем стандартные порты от внешних атак.

```bash
# Блокировка SSH
curl -X POST http://localhost:8080/api/rules \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Block SSH from Internet",
    "direction": "ingress",
    "action": "drop",
    "protocol": "tcp",
    "dest_port": 22,
    "priority": 100,
    "enabled": true,
    "description": "Prevent SSH brute-force attacks"
  }'

# Блокировка RDP
curl -X POST http://localhost:8080/api/rules \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Block RDP",
    "direction": "ingress",
    "action": "drop",
    "protocol": "tcp",
    "dest_port": 3389,
    "priority": 100,
    "enabled": true,
    "description": "Block Remote Desktop Protocol"
  }'

# Блокировка Telnet
curl -X POST http://localhost:8080/api/rules \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Block Telnet",
    "direction": "ingress",
    "action": "drop",
    "protocol": "tcp",
    "dest_port": 23,
    "priority": 100,
    "enabled": true,
    "description": "Block insecure Telnet protocol"
  }'
```

### Сценарий 2: Разрешение только необходимого трафика

Whitelist подход - разрешаем только известные сервисы.

```bash
# Разрешаем HTTP
curl -X POST http://localhost:8080/api/rules \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Allow HTTP",
    "direction": "ingress",
    "action": "allow",
    "protocol": "tcp",
    "dest_port": 80,
    "priority": 10,
    "enabled": true
  }'

# Разрешаем HTTPS
curl -X POST http://localhost:8080/api/rules \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Allow HTTPS",
    "direction": "ingress",
    "action": "allow",
    "protocol": "tcp",
    "dest_port": 443,
    "priority": 10,
    "enabled": true
  }'

# Блокируем все остальное (Default Deny)
curl -X POST http://localhost:8080/api/rules \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Default Deny All",
    "direction": "ingress",
    "action": "drop",
    "protocol": "any",
    "priority": 1000,
    "enabled": true,
    "description": "Block all other traffic"
  }'
```

---

## 🚫 DDoS Protection

### Сценарий 3: Базовая защита от DDoS

```bash
# Блокировка ICMP flood
curl -X POST http://localhost:8080/api/rules \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Block ICMP flood",
    "direction": "ingress",
    "action": "drop",
    "protocol": "icmp",
    "priority": 5,
    "enabled": true,
    "description": "Prevent ICMP flood attacks"
  }'

# Защита от SYN flood на веб-сервер
curl -X POST http://localhost:8080/api/rules \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Rate limit web traffic",
    "direction": "ingress",
    "action": "drop",
    "protocol": "tcp",
    "dest_port": 80,
    "priority": 20,
    "enabled": false,
    "description": "Enable during attack - requires rate limiting in eBPF"
  }'
```

### Сценарий 4: Блокировка известных bad actors

```bash
# Блокировка конкретной подсети
curl -X POST http://localhost:8080/api/rules \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Block malicious subnet",
    "direction": "ingress",
    "action": "drop",
    "protocol": "any",
    "source_ip": "198.51.100.0/24",
    "priority": 1,
    "enabled": true,
    "description": "Block known malicious IP range"
  }'

# Блокировка одного IP
curl -X POST http://localhost:8080/api/rules \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Block attacker IP",
    "direction": "ingress",
    "action": "drop",
    "protocol": "any",
    "source_ip": "203.0.113.42/32",
    "priority": 1,
    "enabled": true,
    "description": "Block specific attacker"
  }'
```

---

## 🔐 Микросегментация

### Сценарий 5: Three-tier архитектура

```bash
# Web tier -> App tier (только 8080)
curl -X POST http://localhost:8080/api/rules \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Web to App",
    "direction": "ingress",
    "action": "allow",
    "protocol": "tcp",
    "source_ip": "10.0.1.0/24",
    "dest_ip": "10.0.2.0/24",
    "dest_port": 8080,
    "priority": 10,
    "enabled": true,
    "description": "Allow web tier to app tier"
  }'

# App tier -> DB tier (только PostgreSQL)
curl -X POST http://localhost:8080/api/rules \
  -H "Content-Type: application/json" \
  -d '{
    "name": "App to Database",
    "direction": "egress",
    "action": "allow",
    "protocol": "tcp",
    "source_ip": "10.0.2.0/24",
    "dest_ip": "10.0.3.0/24",
    "dest_port": 5432,
    "priority": 10,
    "enabled": true,
    "description": "Allow app tier to database"
  }'

# Блокируем прямой доступ Web -> DB
curl -X POST http://localhost:8080/api/rules \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Block Web to DB",
    "direction": "egress",
    "action": "drop",
    "protocol": "tcp",
    "source_ip": "10.0.1.0/24",
    "dest_ip": "10.0.3.0/24",
    "priority": 5,
    "enabled": true,
    "description": "Prevent direct web to database access"
  }'
```

### Сценарий 6: Микросервисная архитектура

```bash
# User Service -> Auth Service
curl -X POST http://localhost:8080/api/rules \
  -H "Content-Type: application/json" \
  -d '{
    "name": "UserService to AuthService",
    "direction": "egress",
    "action": "allow",
    "protocol": "tcp",
    "source_ip": "10.1.1.10/32",
    "dest_ip": "10.1.1.20/32",
    "dest_port": 9090,
    "priority": 10,
    "enabled": true
  }'

# Payment Service -> только с API Gateway
curl -X POST http://localhost:8080/api/rules \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Only Gateway to Payment",
    "direction": "ingress",
    "action": "allow",
    "protocol": "tcp",
    "source_ip": "10.1.1.5/32",
    "dest_ip": "10.1.1.30/32",
    "dest_port": 8443,
    "priority": 5,
    "enabled": true
  }'

# Блокировать весь остальной трафик к Payment Service
curl -X POST http://localhost:8080/api/rules \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Block other to Payment",
    "direction": "ingress",
    "action": "drop",
    "protocol": "any",
    "dest_ip": "10.1.1.30/32",
    "priority": 100,
    "enabled": true
  }'
```

---

## 🔒 Zero Trust Network

### Сценарий 7: Полный Zero Trust

```bash
# Шаг 1: Блокируем весь external трафик
curl -X POST http://localhost:8080/api/rules \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Block all external",
    "direction": "ingress",
    "action": "drop",
    "protocol": "any",
    "source_ip": "0.0.0.0/0",
    "priority": 1000,
    "enabled": true,
    "description": "Default deny external"
  }'

# Шаг 2: Разрешаем только внутреннюю сеть
curl -X POST http://localhost:8080/api/rules \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Allow internal network",
    "direction": "ingress",
    "action": "allow",
    "protocol": "any",
    "source_ip": "10.0.0.0/8",
    "priority": 5,
    "enabled": true
  }'

# Шаг 3: Разрешаем доверенные подсети
curl -X POST http://localhost:8080/api/rules \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Allow VPN network",
    "direction": "ingress",
    "action": "allow",
    "protocol": "any",
    "source_ip": "172.16.0.0/12",
    "priority": 5,
    "enabled": true,
    "description": "VPN users"
  }'

# Шаг 4: Разрешаем конкретные сервисы для конкретных IP
curl -X POST http://localhost:8080/api/rules \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Allow admin SSH",
    "direction": "ingress",
    "action": "allow",
    "protocol": "tcp",
    "source_ip": "192.168.1.100/32",
    "dest_port": 22,
    "priority": 1,
    "enabled": true,
    "description": "Admin workstation SSH access"
  }'
```

---

## 📊 Compliance и Audit

### Сценарий 8: PCI DSS Compliance

```bash
# Требование 1.2.1: Ограничить исходящий трафик
curl -X POST http://localhost:8080/api/rules \
  -H "Content-Type: application/json" \
  -d '{
    "name": "PCI: Restrict outbound from CDE",
    "direction": "egress",
    "action": "drop",
    "protocol": "any",
    "source_ip": "10.10.10.0/24",
    "priority": 10,
    "enabled": true,
    "description": "Cardholder Data Environment isolation"
  }'

# Разрешаем только необходимые соединения
curl -X POST http://localhost:8080/api/rules \
  -H "Content-Type: application/json" \
  -d '{
    "name": "PCI: Allow CDE to Payment Gateway",
    "direction": "egress",
    "action": "allow",
    "protocol": "tcp",
    "source_ip": "10.10.10.0/24",
    "dest_ip": "203.0.113.50/32",
    "dest_port": 443,
    "priority": 5,
    "enabled": true
  }'

# Требование 1.3.2: Входящий трафик только на необходимые порты
curl -X POST http://localhost:8080/api/rules \
  -H "Content-Type: application/json" \
  -d '{
    "name": "PCI: Allow only HTTPS to CDE",
    "direction": "ingress",
    "action": "allow",
    "protocol": "tcp",
    "dest_ip": "10.10.10.0/24",
    "dest_port": 443,
    "priority": 5,
    "enabled": true
  }'
```

### Сценарий 9: GDPR Data Protection

```bash
# Блокировать экспорт данных в non-EU регионы
curl -X POST http://localhost:8080/api/rules \
  -H "Content-Type: application/json" \
  -d '{
    "name": "GDPR: Block non-EU data export",
    "direction": "egress",
    "action": "drop",
    "protocol": "any",
    "source_ip": "10.20.0.0/16",
    "priority": 1,
    "enabled": true,
    "description": "Block data export from EU servers"
  }'

# Разрешить только в пределах EU
curl -X POST http://localhost:8080/api/rules \
  -H "Content-Type: application/json" \
  -d '{
    "name": "GDPR: Allow EU region",
    "direction": "egress",
    "action": "allow",
    "protocol": "any",
    "source_ip": "10.20.0.0/16",
    "dest_ip": "10.20.0.0/16",
    "priority": 5,
    "enabled": true
  }'
```

---

## ☸️ Kubernetes Integration

### Сценарий 10: Pod-to-Pod Security

```bash
# Разрешить трафик только между Pod'ами одного namespace
curl -X POST http://localhost:8080/api/rules \
  -H "Content-Type: application/json" \
  -d '{
    "name": "K8s: Same namespace only",
    "direction": "ingress",
    "action": "allow",
    "protocol": "tcp",
    "source_ip": "10.244.1.0/24",
    "dest_ip": "10.244.1.0/24",
    "priority": 10,
    "enabled": true,
    "description": "production namespace isolation"
  }'

# Блокировать кросс-namespace трафик
curl -X POST http://localhost:8080/api/rules \
  -H "Content-Type: application/json" \
  -d '{
    "name": "K8s: Block cross-namespace",
    "direction": "ingress",
    "action": "drop",
    "protocol": "any",
    "source_ip": "10.244.0.0/16",
    "dest_ip": "10.244.1.0/24",
    "priority": 5,
    "enabled": true
  }'
```

### Сценарий 11: Ingress Controller Protection

```bash
# Разрешить только Ingress Controller
curl -X POST http://localhost:8080/api/rules \
  -H "Content-Type: application/json" \
  -d '{
    "name": "K8s: Only from Ingress",
    "direction": "ingress",
    "action": "allow",
    "protocol": "tcp",
    "source_ip": "10.244.0.10/32",
    "dest_port": 8080,
    "priority": 5,
    "enabled": true,
    "description": "Ingress controller IP"
  }'

# Блокировать прямой доступ
curl -X POST http://localhost:8080/api/rules \
  -H "Content-Type: application/json" \
  -d '{
    "name": "K8s: Block direct pod access",
    "direction": "ingress",
    "action": "drop",
    "protocol": "tcp",
    "dest_port": 8080,
    "priority": 100,
    "enabled": true
  }'
```

---

## 🏢 Multi-tenant окружения

### Сценарий 12: Tenant Isolation

```bash
# Tenant A - изоляция
curl -X POST http://localhost:8080/api/rules \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Tenant-A: Block to others",
    "direction": "egress",
    "action": "drop",
    "protocol": "any",
    "source_ip": "10.100.0.0/24",
    "priority": 5,
    "enabled": true,
    "description": "Prevent tenant A from accessing other tenants"
  }'

# Tenant A - allow internal
curl -X POST http://localhost:8080/api/rules \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Tenant-A: Allow internal",
    "direction": "egress",
    "action": "allow",
    "protocol": "any",
    "source_ip": "10.100.0.0/24",
    "dest_ip": "10.100.0.0/24",
    "priority": 1,
    "enabled": true
  }'

# Tenant B - аналогично
curl -X POST http://localhost:8080/api/rules \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Tenant-B: Block to others",
    "direction": "egress",
    "action": "drop",
    "protocol": "any",
    "source_ip": "10.101.0.0/24",
    "priority": 5,
    "enabled": true
  }'
```

---

## 🎯 Сложные сценарии

### Сценарий 13: Service Mesh Integration

```bash
# Разрешить только с sidecar proxy
curl -X POST http://localhost:8080/api/rules \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Mesh: Only from proxy",
    "direction": "ingress",
    "action": "allow",
    "protocol": "tcp",
    "source_port": 15001,
    "priority": 5,
    "enabled": true,
    "description": "Envoy sidecar source port"
  }'

# Блокировать direct service-to-service
curl -X POST http://localhost:8080/api/rules \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Mesh: Block direct calls",
    "direction": "ingress",
    "action": "drop",
    "protocol": "tcp",
    "priority": 10,
    "enabled": true,
    "description": "Force traffic through mesh"
  }'
```

### Сценарий 14: Development vs Production

```bash
# Development - разрешить все
curl -X POST http://localhost:8080/api/rules \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Dev: Allow all",
    "direction": "ingress",
    "action": "allow",
    "protocol": "any",
    "dest_ip": "10.200.0.0/16",
    "priority": 1,
    "enabled": true,
    "description": "Development environment"
  }'

# Production - strict rules
curl -X POST http://localhost:8080/api/rules \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Prod: Default deny",
    "direction": "ingress",
    "action": "drop",
    "protocol": "any",
    "dest_ip": "10.100.0.0/16",
    "priority": 1000,
    "enabled": true,
    "description": "Production default deny"
  }'
```

---

## 🔄 Динамические сценарии

### Сценарий 15: Временные правила (Maintenance Window)

```bash
# Временно открыть SSH для обслуживания
curl -X POST http://localhost:8080/api/rules \
  -H "Content-Type: application/json" \
  -d '{
    "name": "TEMP: Maintenance SSH",
    "direction": "ingress",
    "action": "allow",
    "protocol": "tcp",
    "source_ip": "192.168.1.100/32",
    "dest_port": 22,
    "priority": 1,
    "enabled": true,
    "description": "REMOVE AFTER MAINTENANCE - 2024-01-15 23:00"
  }'

# После обслуживания удалить правило:
# curl -X DELETE http://localhost:8080/api/rules/{rule_id}
```

### Сценарий 16: Incident Response

```bash
# При обнаружении атаки - блокировать немедленно
curl -X POST http://localhost:8080/api/rules \
  -H "Content-Type: application/json" \
  -d '{
    "name": "INCIDENT: Block attacker",
    "direction": "ingress",
    "action": "drop",
    "protocol": "any",
    "source_ip": "203.0.113.0/24",
    "priority": 1,
    "enabled": true,
    "description": "Emergency block - ticket INC-12345"
  }'

# Блокировать весь трафик на скомпрометированный сервис
curl -X POST http://localhost:8080/api/rules \
  -H "Content-Type: application/json" \
  -d '{
    "name": "INCIDENT: Isolate compromised service",
    "direction": "ingress",
    "action": "drop",
    "protocol": "any",
    "dest_ip": "10.0.5.42/32",
    "priority": 1,
    "enabled": true,
    "description": "Service isolation - security incident"
  }'
```

---

## 📝 Скрипты для автоматизации

### Массовое создание правил

```bash
#!/bin/bash
# create-tenant-rules.sh - Создание правил для нового tenant

TENANT_ID=$1
TENANT_SUBNET=$2

echo "Creating rules for Tenant: $TENANT_ID"

# Правило 1: Внутренний трафик
curl -X POST http://localhost:8080/api/rules \
  -H "Content-Type: application/json" \
  -d "{
    \"name\": \"Tenant-${TENANT_ID}: Allow internal\",
    \"direction\": \"ingress\",
    \"action\": \"allow\",
    \"protocol\": \"any\",
    \"source_ip\": \"${TENANT_SUBNET}\",
    \"dest_ip\": \"${TENANT_SUBNET}\",
    \"priority\": 10,
    \"enabled\": true
  }"

# Правило 2: Блокировка внешнего трафика
curl -X POST http://localhost:8080/api/rules \
  -H "Content-Type: application/json" \
  -d "{
    \"name\": \"Tenant-${TENANT_ID}: Block external\",
    \"direction\": \"egress\",
    \"action\": \"drop\",
    \"protocol\": \"any\",
    \"source_ip\": \"${TENANT_SUBNET}\",
    \"priority\": 100,
    \"enabled\": true
  }"

echo "Rules created for Tenant $TENANT_ID"
```

### Использование:
```bash
chmod +x create-tenant-rules.sh
./create-tenant-rules.sh "customer-123" "10.123.0.0/24"
```

---

## 🧪 Тестирование правил

### Проверка созданных правил

```bash
# Список всех правил
curl -s http://localhost:8080/api/rules | jq

# Фильтр по enabled
curl -s http://localhost:8080/api/rules | jq '.[] | select(.enabled==true)'

# Поиск по имени
curl -s http://localhost:8080/api/rules | jq '.[] | select(.name | contains("SSH"))'

# Правила с высоким приоритетом
curl -s http://localhost:8080/api/rules | jq '.[] | select(.priority<50)'
```

### Симуляция атак (для тестирования)

```bash
# ICMP flood test (после создания правила блокировки)
docker run -it --rm --network hbf-network alpine sh -c \
  "ping -f hbf-agent-1"

# Port scan test
docker run -it --rm --network hbf-network alpine sh -c \
  "for port in 22 80 443 3306 5432; do nc -zv hbf-agent-1 \$port; done"

# Проверка логов
docker logs hbf-agent-1 | grep -i "blocked\|dropped"
```

---

## 📊 Мониторинг эффективности

```bash
# Получить статистику
curl -s http://localhost:8080/api/stats | jq

# Периодическая проверка (каждые 5 секунд)
watch -n 5 'curl -s http://localhost:8080/api/stats | jq'

# Экспорт статистики в файл
curl -s http://localhost:8080/api/stats | jq > stats-$(date +%Y%m%d-%H%M%S).json
```

---

## 🎓 Best Practices

### 1. Именование правил
- Используйте префиксы: `PROD:`, `DEV:`, `TEMP:`, `INCIDENT:`
- Включайте дату для временных правил
- Добавляйте номера тикетов в description

### 2. Приоритеты
- 1-10: Critical security rules
- 11-50: Important application rules
- 51-100: Standard rules
- 101-500: Low priority rules
- 501-1000: Default deny rules

### 3. Тестирование
- Всегда тестируйте на dev окружении
- Создавайте правило с `enabled: false`
- Проверяйте логи перед включением
- Имейте rollback план

### 4. Документация
- Используйте поле `description`
- Документируйте назначение каждого правила
- Указывайте владельца/команду

---

**Сохраните эти примеры для быстрого применения в ваших сценариях! 🚀**