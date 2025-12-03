FROM golang:1.21-alpine AS builder

# Устанавливаем необходимые инструменты для сборки eBPF
RUN apk add --no-cache \
    clang \
    llvm \
    make \
    gcc \
    musl-dev \
    linux-headers \
    libbpf-dev \
    elfutils-dev

WORKDIR /app

# Копируем go.mod и go.sum
COPY go.mod go.sum* ./

# Загружаем зависимости
RUN go mod download

# Копируем исходный код
COPY . .

# Проверяем наличие eBPF файла
RUN ls -la ebpf/ && test -f ebpf/firewall.c || (echo "ERROR: firewall.c not found!" && exit 1)

# Собираем приложение
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o data-plane .

# Финальный образ - нужен privileged режим для eBPF
FROM alpine:latest

# Устанавливаем необходимые пакеты для работы с eBPF
RUN apk add --no-cache \
    clang \
    llvm \
    linux-headers \
    iproute2 \
    iptables \
    ca-certificates

WORKDIR /app

# Копируем бинарник из builder
COPY --from=builder /app/data-plane .

# Копируем eBPF исходники (нужны для компиляции на лету)
COPY --from=builder /app/ebpf ./ebpf

# Проверяем, что файлы скопировались
RUN ls -la . && ls -la ebpf/ && test -f ebpf/firewall.c || (echo "ERROR: firewall.c not copied!" && exit 1)

# Агент требует привилегированного режима для загрузки eBPF программ
# Это указывается в docker-compose.yml

CMD ["./data-plane"]
