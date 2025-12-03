# 🚀 HBF Demo - Quickstart Guide

## За 5 минут до работающей системы!

### Шаг 1: Проверка требований

```bash
# Проверьте Docker
docker --version
# Нужно: >= 20.10

docker compose version
# Нужно: >= 2.0
```

### Шаг 2: Запуск системы

```bash
# Перейдите в директорию проекта
cd hbf-demo

# Запустите все сервисы
docker compose up -d --build
```

**Подождите 30 секунд** пока все сервисы запустятся.

### Шаг 3: Проверка

```bash
# Проверьте статус
docker compose ps

# Все сервисы должны быть "Up"
```

### Шаг 4: Откройте UI

Откройте в браузере: **http://localhost:8080**

🎉 **Готово!** Система работает!

---

## 🎮 Первое правило

1. В UI нажмите **"Add New Rule"**
2. Заполните:
   - **Name**: Block SSH
   - **Direction**: Ingress
   - **Action**: Drop
   - **Protocol**: TCP
   - **Destination Port**: 22
   - **Priority**: 100
3. Включите **"Enable immediately"**
4. Нажмите **"Save Rule"**

Правило создано и автоматически применено на всех агентах! ✅

---

## 📊 Проверка работы

```bash
# Посмотрите логи агента
docker logs -f hbf-agent-1

# Вы увидите:
# Received event: type=create, rule_id=...
# Rule created: Block SSH
# Applied rule: ... (internal ID: 1, priority: 100)
```

---

## 🧪 Быстрый тест

```bash
# Автоматический тест всей системы
./scripts/quick-test.sh
```

---

## 🌐 Доступные интерфейсы

| Сервис | URL | Логин | Пароль |
|--------|-----|-------|--------|
| **Control Plane UI** | http://localhost:8080 | - | - |
| **RabbitMQ Management** | http://localhost:15672 | guest | guest |

---

## 📝 Полезные команды

```bash
# Остановить систему
docker compose down

# Перезапустить
docker compose restart

# Логи всех сервисов
docker compose logs -f

# Статистика через API
curl http://localhost:8080/api/stats | jq

# Список правил
curl http://localhost:8080/api/rules | jq
```

---

## 🎯 Использование Makefile

Если у вас установлен `make`:

```bash
# Запуск
make demo

# Логи
make logs

# Остановка
make down

# Очистка
make clean

# Показать все команды
make help
```

---

## 🐛 Проблемы?

### UI не открывается

```bash
# Проверьте логи
docker logs hbf-control-plane

# Перезапустите
docker compose restart control-plane
```

### Агенты не работают

```bash
# На macOS - это нормально, eBPF работает только на Linux
# Для тестов используйте Linux VM

# Проверьте логи
docker logs hbf-agent-1
```

### Полная перезагрузка

```bash
docker compose down -v
docker compose up -d --build
```

---

## 📚 Дальнейшее изучение

- **README.md** - Полная документация
- **DEMO_GUIDE.md** - Руководство по презентации
- **EXAMPLES.md** - Примеры правил
- **CHEATSHEET.md** - Шпаргалка команд
- **LINUX_DEPLOYMENT.md** - Развертывание на Linux

---

## 🎤 Для демонстрации на конференции

```bash
# 1. Чистый старт
make demo

# 2. Проверка
make health

# 3. Тест
./scripts/quick-test.sh

# 4. Откройте UI
open http://localhost:8080  # macOS
# или просто откройте в браузере

# 5. Готово к презентации! 🎉
```

Следуйте **DEMO_GUIDE.md** для детального сценария.

---

## ⚡ Создание правил через API

### Block SSH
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
  }'
```

### Block ICMP
```bash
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
```

### Allow HTTP
```bash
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
```

---

## 🎓 Архитектура в двух словах

```
┌─────────────┐
│ Control     │  ← Вы создаете правило здесь
│ Plane + UI  │
└──────┬──────┘
       │ Публикует событие
       ▼
┌─────────────┐
│  RabbitMQ   │  ← Event bus
└──────┬──────┘
       │ Рассылает всем агентам
   ────┴────
   │        │
   ▼        ▼
┌─────┐  ┌─────┐
│Agent│  │Agent│  ← Применяют правила в eBPF
│  1  │  │  2  │
└─────┘  └─────┘
```

**Изменение одного правила → мгновенно на всех нодах!**

---

## ✨ Что делает эту систему особенной?

1. **eBPF** - фильтрация на уровне ядра (миллионы пакетов/сек)
2. **Event-Driven** - реактивное распространение правил
3. **Микросервисы** - независимое масштабирование
4. **Go** - производительность и простота
5. **Docker** - запуск одной командой

---

## 🤝 Нужна помощь?

- Читайте **README.md** для детальной информации
- Проверьте **CHEATSHEET.md** для команд
- См. **EXAMPLES.md** для примеров правил
- Следуйте **DEMO_GUIDE.md** для презентации

---

**Система готова к работе! Начните с создания первого правила! 🎉**

**Поддержка**: Проверьте логи через `docker compose logs -f`
