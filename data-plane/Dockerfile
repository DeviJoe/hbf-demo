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

WORKDIR /build

# Копируем go.mod и go.sum
COPY go.mod go.sum* ./

# Загружаем зависимости
RUN go mod download

# Копируем исходный код
COPY . .

# Собираем приложение
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o data-plane .

# Финальный образ
FROM alpine:latest

# Устанавливаем необходимые пакеты для работы с eBPF
RUN apk add --no-cache \
    clang \
    llvm \
    linux-headers \
    libbpf-dev \
    iproute2 \
    iptables \
    ca-certificates

WORKDIR /app

# Копируем бинарник из builder
COPY --from=builder /build/data-plane .

# Копируем eBPF исходники
COPY --from=builder /build/ebpf/ /app/ebpf/

# Копируем BPF headers из builder
COPY --from=builder /usr/include/bpf /usr/include/bpf

CMD ["./data-plane"]
