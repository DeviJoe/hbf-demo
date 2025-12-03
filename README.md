# HBF Demo - Host-Based Firewall с eBPF

Демонстрационная система host-based firewall с event-driven архитектурой на базе eBPF и Go.

## 🎯 Описание проекта

HBF Demo — это современный подход к управлению сетевой безопасностью на уровне хоста, использующий технологии eBPF (extended Berkeley Packet Filter) для высокопроизводительной фильтрации пакетов и event-driven архитектуру для распределенного управления правилами.

### Ключевые особенности

- ⚡ **Высокая производительность** - фильтрация пакетов на уровне ядра Linux через XDP
- 🔄 **Event-driven архитектура** - реактивное распространение правил через RabbitMQ
- 🎛️ **Централизованное управление** - единая Control Plane для всех агентов
- 🌐 **Веб-интерфейс** - простой и интуитивный UI для управления правилами
- 📊 **Мониторинг в реальном времени** - статистика пакетов и работы firewall
- 🐳 **Контейнеризация** - полностью упакован в Docker для простого развертывания

## 🏗️ Архитектура

Система состоит из трех основных компонентов:

### 1. Control Plane (Плоскость управления)
- Централизованное хранилище правил firewall
- REST API для управления правилами
- Веб-интерфейс для администрирования
- Публикация событий изменения правил в RabbitMQ

### 2. Data Plane Agents (Агенты на нодах)
- Получение правил через RabbitMQ
- Компиляция и загрузка eBPF программ в ядро
- Применение правил фильтрации на сетевом интерфейсе
- Сбор статистики о заблокированных/пропущенных пакетах

### 3. Event Gateway (RabbitMQ)
- Асинхронная доставка команд от Control Plane к агентам
- Гарантированная доставка сообщений
- Масштабируемость и отказоустойчивость

```
┌─────────────────────────────────────────────────────────────┐
│                      Control Plane                          │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐      │
│  │   Web UI     │  │  REST API    │  │   Storage    │      │
│  └──────────────┘  └──────────────┘  └──────────────┘      │
│                           │                                 │
│                           │ Publish Events                  │
└───────────────────────────┼─────────────────────────────────┘
                            │
                    ┌───────▼────────┐
                    │   RabbitMQ     │
                    │ (Event Gateway)│
                    └───────┬────────┘
                            │ Subscribe
              ┌─────────────┴─────────────┐
              │                           │
    ┌─────────▼─────────┐       ┌────────▼────────┐
    │  Data Plane       │       │  Data Plane     │
    │  Agent 1          │       │  Agent 2        │
    │  ┌─────────────┐  │       │  ┌────────────┐ │
    │  │ eBPF/XDP    │  │       │  │ eBPF/XDP   │ │
    │  │ Firewall    │  │       │  │ Firewall   │ │
    │  └─────────────┘  │       │  └────────────┘ │
    │       Node 1      │       │      Node 2     │
    └───────────────────┘       └─────────────────┘
```

## 🚀 Быстрый старт

### Требования

- Docker 20.10+
- Docker Compose 2.0+
- Для Linux: kernel 5.4+ с поддержкой eBPF и XDP
- Для macOS: система запустится, но eBPF работать не будет (только для разработки UI)

### Запуск системы

1. **Клонируйте репозиторий:**
   ```bash
   cd hbf-demo
   ```

2. **Запустите все сервисы:**
   ```bash
   docker-compose up --build
   ```

3. **Откройте веб-интерфейс:**
   - Control Plane UI: http://localhost:8080
   - RabbitMQ Management: http://localhost:15672 (guest/guest)

### Первое правило

После запуска системы откройте http://localhost:8080 и создайте первое правило:

1. Нажмите "Add New Rule"
2. Заполните поля:
   - Name: "Block SSH from external"
   - Direction: Ingress
   - Action: Drop
   - Protocol: TCP
   - Destination Port: 22
   - Priority: 100
3. Нажмите "Save Rule"

Правило автоматически распространится на все агенты через RabbitMQ и будет применено в eBPF.

## 📁 Структура проекта

```
hbf-demo/
├── control-plane/              # Сервис управления
│   ├── main.go                 # Точка входа
│   ├── handlers/               # HTTP handlers
│   ├── models/                 # Модели данных
│   ├── storage/                # In-memory хранилище
│   ├── publisher/              # RabbitMQ publisher
│   ├── static/                 # Веб-интерфейс
│   │   └── index.html
│   ├── go.mod
│   └── Dockerfile
│
├── data-plane/                 # Агент на нодах
│   ├── main.go                 # Точка входа
│   ├── ebpf/                   # eBPF программы
│   │   ├── firewall.c          # eBPF код на C
│   │   └── manager.go          # Go обертка
│   ├── consumer/               # RabbitMQ consumer
│   ├── applier/                # Применение правил
│   ├── go.mod
│   └── Dockerfile
│
├── docker-compose.yml          # Оркестрация сервисов
├── README.md                   # Этот файл
└── DEMO_GUIDE.md              # Руководство по демонстрации
```

## 🎓 Концепции

### eBPF (extended Berkeley Packet Filter)

eBPF позволяет запускать песочницу программ в контексте ядра Linux без изменения исходного кода ядра или загрузки модулей. В нашем случае eBPF программы работают на уровне XDP (eXpress Data Path) - самой ранней точке обработки пакетов в ядре, обеспечивая максимальную производительность.

### XDP (eXpress Data Path)

XDP предоставляет высокопроизводительный, программируемый путь обработки пакетов в драйвере сетевой карты. Наши eBPF программы анализируют каждый входящий пакет и принимают решение (DROP/PASS) до того, как пакет попадет в сетевой стек ядра.

### Event-Driven Architecture

Вместо традиционного polling-подхода, система использует событийную модель:
- Control Plane публикует события изменения правил
- Все агенты подписаны на эти события
- Изменения применяются асинхронно и независимо
- Гарантируется согласованность через RabbitMQ

## 🔧 API Reference

### REST API Endpoints

**GET /api/rules** - Получить все правила
```bash
curl http://localhost:8080/api/rules
```

**POST /api/rules** - Создать новое правило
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

**PUT /api/rules/{id}** - Обновить правило
```bash
curl -X PUT http://localhost:8080/api/rules/{id} \
  -H "Content-Type: application/json" \
  -d '{"enabled": false}'
```

**DELETE /api/rules/{id}** - Удалить правило
```bash
curl -X DELETE http://localhost:8080/api/rules/{id}
```

**GET /api/stats** - Получить статистику
```bash
curl http://localhost:8080/api/stats
```

## 📊 Мониторинг

### Логи агентов
```bash
docker logs -f hbf-agent-1
docker logs -f hbf-agent-2
```

### Статистика eBPF
Агенты периодически выводят статистику о заблокированных и пропущенных пакетах.

### RabbitMQ Management UI
Откройте http://localhost:15672 для мониторинга очередей и обмена сообщениями.

## 🧪 Тестирование

### Проверка работы firewall

1. **Подключитесь к контейнеру агента:**
   ```bash
   docker exec -it hbf-agent-1 sh
   ```

2. **Создайте правило для блокировки ICMP:**
   Через UI создайте правило с Protocol=ICMP, Action=Drop

3. **Проверьте блокировку:**
   ```bash
   # Из другого контейнера или хоста
   ping <IP агента>
   # Пакеты должны дропаться
   ```

## 🛠️ Разработка

### Локальная разработка Control Plane
```bash
cd control-plane
go mod download
go run main.go
```

### Локальная разработка Data Plane
```bash
cd data-plane
go mod download
# Требуется Linux с поддержкой eBPF
sudo go run main.go
```

### Компиляция eBPF программы вручную
```bash
clang -O2 -g -target bpf -c data-plane/ebpf/firewall.c -o firewall.o
```

## 🐛 Troubleshooting

### Агент не может загрузить eBPF программу
- Проверьте, что контейнер запущен в privileged режиме
- Убедитесь, что ядро поддерживает eBPF: `uname -r` (должно быть >= 5.4)
- Проверьте наличие `/sys/fs/bpf`

### Агент не получает события из RabbitMQ
- Проверьте логи RabbitMQ: `docker logs hbf-rabbitmq`
- Убедитесь, что exchange создан: зайдите в Management UI

### На macOS eBPF не работает
- Это нормально, macOS не поддерживает eBPF
- Для тестирования используйте Linux VM или WSL2 на Windows

## 📝 Лицензия

Этот проект создан для демонстрационных целей и конференций.

## 🤝 Участие в разработке

Проект создан как демонстрационный пример технологий eBPF и event-driven архитектуры.

## 📚 Дополнительные ресурсы

- [eBPF Documentation](https://ebpf.io/)
- [XDP Tutorial](https://github.com/xdp-project/xdp-tutorial)
- [Cilium eBPF Library](https://github.com/cilium/ebpf)
- [RabbitMQ Documentation](https://www.rabbitmq.com/documentation.html)

---

**Разработано для демонстрации возможностей eBPF и современных подходов к сетевой безопасности**