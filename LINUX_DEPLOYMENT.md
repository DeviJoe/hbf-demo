# 🐧 Развертывание HBF Demo на Linux

Это руководство описывает процесс развертывания HBF Demo на Linux виртуальной машине или сервере для production-ready демонстрации с полной поддержкой eBPF.

## 📋 Требования к системе

### Минимальные требования:
- **OS**: Ubuntu 20.04+, Debian 11+, CentOS 8+, или любой Linux с kernel 5.4+
- **CPU**: 2 cores
- **RAM**: 4 GB
- **Disk**: 10 GB свободного места
- **Network**: Интернет соединение для установки зависимостей

### Проверка версии ядра:
```bash
uname -r
# Должно быть >= 5.4.0
```

### Проверка поддержки eBPF:
```bash
# Проверка наличия /sys/fs/bpf
ls -la /sys/fs/bpf

# Если директория не существует, создайте ее:
sudo mkdir -p /sys/fs/bpf
sudo mount -t bpf bpf /sys/fs/bpf

# Добавьте в /etc/fstab для автоматического монтирования:
echo "bpf /sys/fs/bpf bpf defaults 0 0" | sudo tee -a /etc/fstab
```

## 🚀 Быстрая установка

### Шаг 1: Установка Docker и Docker Compose

**Ubuntu/Debian:**
```bash
# Обновление пакетов
sudo apt-get update

# Установка зависимостей
sudo apt-get install -y \
    ca-certificates \
    curl \
    gnupg \
    lsb-release \
    jq

# Добавление Docker GPG ключа
sudo mkdir -p /etc/apt/keyrings
curl -fsSL https://download.docker.com/linux/ubuntu/gpg | \
    sudo gpg --dearmor -o /etc/apt/keyrings/docker.gpg

# Добавление Docker репозитория
echo \
  "deb [arch=$(dpkg --print-architecture) signed-by=/etc/apt/keyrings/docker.gpg] \
  https://download.docker.com/linux/ubuntu \
  $(lsb_release -cs) stable" | \
  sudo tee /etc/apt/sources.list.d/docker.list > /dev/null

# Установка Docker
sudo apt-get update
sudo apt-get install -y docker-ce docker-ce-cli containerd.io docker-compose-plugin

# Добавление пользователя в группу docker
sudo usermod -aG docker $USER

# Применение изменений (или перелогиниться)
newgrp docker
```

**CentOS/RHEL:**
```bash
# Установка Docker
sudo yum install -y yum-utils
sudo yum-config-manager --add-repo https://download.docker.com/linux/centos/docker-ce.repo
sudo yum install -y docker-ce docker-ce-cli containerd.io docker-compose-plugin jq

# Запуск Docker
sudo systemctl start docker
sudo systemctl enable docker

# Добавление пользователя в группу docker
sudo usermod -aG docker $USER
newgrp docker
```

### Шаг 2: Проверка Docker
```bash
docker --version
docker compose version

# Тестовый запуск
docker run hello-world
```

### Шаг 3: Клонирование проекта
```bash
# Если у вас есть Git репозиторий:
git clone https://github.com/your-username/hbf-demo.git
cd hbf-demo

# Или просто скопируйте директорию проекта на сервер:
scp -r hbf-demo user@server:/home/user/
```

### Шаг 4: Настройка системы для eBPF

```bash
# Проверка и монтирование bpf filesystem
sudo mount -t bpf bpf /sys/fs/bpf 2>/dev/null || true

# Увеличение лимитов для BPF (опционально, но рекомендуется)
sudo sysctl -w kernel.unprivileged_bpf_disabled=0
sudo sysctl -w kernel.bpf_stats_enabled=1

# Для постоянного применения:
echo "kernel.unprivileged_bpf_disabled=0" | sudo tee -a /etc/sysctl.conf
echo "kernel.bpf_stats_enabled=1" | sudo tee -a /etc/sysctl.conf
```

### Шаг 5: Запуск системы
```bash
cd hbf-demo

# Сборка и запуск
docker compose up -d --build

# ИЛИ с использованием Makefile
make demo
```

### Шаг 6: Проверка статуса
```bash
# Проверка статуса контейнеров
docker compose ps

# Должны увидеть:
# hbf-control-plane   Up
# hbf-agent-1         Up
# hbf-agent-2         Up
# hbf-rabbitmq        Up

# Проверка логов
docker compose logs -f
```

### Шаг 7: Проверка работоспособности
```bash
# Автоматический тест
./scripts/quick-test.sh

# Или вручную:
curl http://localhost:8080/api/health
curl http://localhost:8080/api/stats
```

## 🌐 Настройка доступа из внешней сети

Если вы хотите получить доступ к UI с другого компьютера:

### Вариант 1: Открыть порты в firewall

**Ubuntu/Debian (ufw):**
```bash
sudo ufw allow 8080/tcp   # Control Plane UI
sudo ufw allow 15672/tcp  # RabbitMQ Management (опционально)
sudo ufw reload
```

**CentOS/RHEL (firewalld):**
```bash
sudo firewall-cmd --permanent --add-port=8080/tcp
sudo firewall-cmd --permanent --add-port=15672/tcp
sudo firewall-cmd --reload
```

**iptables:**
```bash
sudo iptables -A INPUT -p tcp --dport 8080 -j ACCEPT
sudo iptables -A INPUT -p tcp --dport 15672 -j ACCEPT
sudo iptables-save | sudo tee /etc/iptables/rules.v4
```

### Вариант 2: SSH туннель (безопаснее)

С локальной машины:
```bash
ssh -L 8080:localhost:8080 -L 15672:localhost:15672 user@server-ip
```

Теперь открывайте:
- http://localhost:8080 - Control Plane UI
- http://localhost:15672 - RabbitMQ Management

### Вариант 3: Nginx reverse proxy (для production)

```bash
# Установка Nginx
sudo apt-get install -y nginx

# Конфигурация
sudo tee /etc/nginx/sites-available/hbf-demo << 'EOF'
server {
    listen 80;
    server_name your-domain.com;

    location / {
        proxy_pass http://localhost:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    }
}
EOF

# Активация конфигурации
sudo ln -s /etc/nginx/sites-available/hbf-demo /etc/nginx/sites-enabled/
sudo nginx -t
sudo systemctl restart nginx
```

## 🔧 Настройка для production

### 1. Настройка автозапуска

Создайте systemd service:

```bash
sudo tee /etc/systemd/system/hbf-demo.service << 'EOF'
[Unit]
Description=HBF Demo - Host-Based Firewall
After=docker.service
Requires=docker.service

[Service]
Type=oneshot
RemainAfterExit=yes
WorkingDirectory=/home/user/hbf-demo
ExecStart=/usr/bin/docker compose up -d
ExecStop=/usr/bin/docker compose down
TimeoutStartSec=0

[Install]
WantedBy=multi-user.target
EOF

# Активация
sudo systemctl daemon-reload
sudo systemctl enable hbf-demo.service
sudo systemctl start hbf-demo.service

# Проверка статуса
sudo systemctl status hbf-demo.service
```

### 2. Настройка логирования

```bash
# Ротация логов Docker
sudo tee /etc/docker/daemon.json << 'EOF'
{
  "log-driver": "json-file",
  "log-opts": {
    "max-size": "10m",
    "max-file": "3"
  }
}
EOF

sudo systemctl restart docker
```

### 3. Мониторинг

```bash
# Установка мониторинга ресурсов
sudo apt-get install -y htop iotop nethogs

# Мониторинг Docker контейнеров
watch -n 2 'docker stats --no-stream'
```

## 🧪 Тестирование eBPF функциональности

### Проверка загрузки XDP программы:

```bash
# Войти в контейнер агента
docker exec -it hbf-agent-1 sh

# Проверить загруженные eBPF программы
# (Требуется установка bpftool)
apt-get update && apt-get install -y linux-tools-generic || \
    apk add --no-cache bpftool

bpftool prog list
bpftool map list

# Проверить XDP программы на интерфейсе
ip link show eth0
```

### Тест фильтрации пакетов:

```bash
# 1. Создайте правило для блокировки ICMP через UI или API:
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

# 2. Подождите 2-3 секунды для применения

# 3. Попробуйте пинговать из другого контейнера:
docker run -it --rm --network hbf-network alpine ping hbf-agent-1

# Пакеты должны дропаться (или иметь высокий packet loss)

# 4. Проверьте статистику в логах агента:
docker logs hbf-agent-1 | grep -i statistics
```

## 🐛 Troubleshooting

### Проблема: Агент не может загрузить eBPF программу

**Симптомы:**
```
Failed to attach XDP program: operation not permitted
```

**Решение:**
```bash
# 1. Убедитесь, что контейнер запущен в privileged режиме
docker inspect hbf-agent-1 | grep -i privileged
# Должно быть: "Privileged": true

# 2. Проверьте capabilities
docker inspect hbf-agent-1 | grep -A 20 CapAdd
# Должны быть: SYS_ADMIN, NET_ADMIN, SYS_RESOURCE

# 3. Проверьте kernel capabilities
cat /proc/sys/kernel/unprivileged_bpf_disabled
# Должно быть: 0

# 4. Перезапустите с правильными правами:
docker compose down
docker compose up -d
```

### Проблема: clang не найден в контейнере

**Симптомы:**
```
Compiling eBPF program...
clang: not found
```

**Решение:**
```bash
# Пересоберите образ агента
docker compose build --no-cache data-plane-1 data-plane-2
docker compose up -d
```

### Проблема: RabbitMQ не запускается

**Симптомы:**
```
hbf-rabbitmq keeps restarting
```

**Решение:**
```bash
# Проверьте логи
docker logs hbf-rabbitmq

# Очистите volumes и перезапустите
docker compose down -v
docker compose up -d

# Если проблема с портами:
sudo netstat -tulpn | grep -E '5672|15672'
# Если порты заняты, остановите другие сервисы или измените порты в docker-compose.yml
```

### Проблема: Агенты не получают события

**Симптомы:**
```
Rules created in UI but agents don't apply them
```

**Решение:**
```bash
# 1. Проверьте подключение к RabbitMQ
docker logs hbf-agent-1 | grep -i rabbit

# 2. Проверьте RabbitMQ Management UI
# http://localhost:15672 (guest/guest)
# Exchanges -> firewall_events -> должны быть подключенные очереди

# 3. Проверьте сеть
docker network inspect hbf-network

# 4. Перезапустите агенты
docker compose restart data-plane-1 data-plane-2
```

## 📊 Мониторинг и метрики

### Просмотр метрик в реальном времени:

```bash
# CPU, Memory, Network usage
docker stats

# Логи всех сервисов
docker compose logs -f

# Логи конкретного агента
docker logs -f hbf-agent-1

# Последние 100 строк с фильтром
docker logs --tail 100 hbf-agent-1 | grep -i error
```

### Статистика firewall:

```bash
# Через API
curl -s http://localhost:8080/api/stats | jq

# Через веб-интерфейс
firefox http://localhost:8080  # или ваш браузер
```

## 🔄 Обновление системы

```bash
# 1. Остановите систему
docker compose down

# 2. Обновите код (если есть изменения)
git pull origin main

# 3. Пересоберите и запустите
docker compose up -d --build

# 4. Проверьте статус
docker compose ps
./scripts/quick-test.sh
```

## 🧹 Очистка

```bash
# Полная очистка (удаление всех данных)
docker compose down -v --remove-orphans

# Очистка неиспользуемых Docker образов
docker system prune -a

# Очистка только volumes
docker compose down
docker volume prune
```

## 📝 Чек-лист для демонстрации на конференции

- [ ] Ядро Linux >= 5.4
- [ ] Docker и Docker Compose установлены
- [ ] `/sys/fs/bpf` существует и примонтирован
- [ ] Система запущена: `docker compose ps` показывает все сервисы UP
- [ ] UI доступен: http://localhost:8080
- [ ] RabbitMQ доступен: http://localhost:15672
- [ ] Тест пройден: `./scripts/quick-test.sh` успешно выполнен
- [ ] Логи чистые, без ошибок: `docker compose logs | grep -i error`
- [ ] Статистика обновляется в UI
- [ ] Создание правила работает и применяется на агентах
- [ ] Экран подготовлен: шрифты увеличены, терминал настроен

## 🎓 Дополнительные ресурсы

- **eBPF Tutorial**: https://ebpf.io/
- **XDP Hands-On**: https://github.com/xdp-project/xdp-tutorial
- **Cilium eBPF Library**: https://github.com/cilium/ebpf
- **Docker Compose Docs**: https://docs.docker.com/compose/

## 💬 Поддержка

Если возникли проблемы:

1. Проверьте логи: `docker compose logs`
2. Проверьте системные требования
3. Попробуйте перезапустить: `docker compose restart`
4. Полная перезагрузка: `docker compose down && docker compose up -d`

---

**Готово! Система развернута и готова к демонстрации. 🚀**