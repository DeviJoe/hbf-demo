package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"data-plane/applier"
	"data-plane/consumer"
	"data-plane/ebpf"
)

func main() {
	log.Println("Starting HBF Data Plane Agent...")

	// Получаем переменные окружения
	rabbitmqURL := os.Getenv("RABBITMQ_URL")
	if rabbitmqURL == "" {
		rabbitmqURL = "amqp://guest:guest@rabbitmq:5672/"
	}

	iface := os.Getenv("NETWORK_INTERFACE")
	if iface == "" {
		iface = "eth0" // Интерфейс по умолчанию
	}

	nodeID := os.Getenv("NODE_ID")
	if nodeID == "" {
		hostname, _ := os.Hostname()
		nodeID = hostname
	}

	log.Printf("Node ID: %s", nodeID)
	log.Printf("Network Interface: %s", iface)

	// Инициализируем eBPF менеджер
	log.Println("Initializing eBPF manager...")
	manager, err := ebpf.NewManager(iface)
	if err != nil {
		log.Fatalf("Failed to initialize eBPF manager: %v", err)
	}
	defer manager.Close()

	log.Println("eBPF manager initialized successfully")

	// Создаем applier для применения правил
	app := applier.New(manager)
	log.Println("Rule applier initialized")

	// Подключаемся к RabbitMQ
	log.Println("Connecting to RabbitMQ...")
	cons, err := consumer.New(rabbitmqURL, app)
	if err != nil {
		log.Fatalf("Failed to initialize consumer: %v", err)
	}
	defer cons.Close()

	log.Println("Connected to RabbitMQ")

	// Начинаем обработку событий
	if err := cons.Start(); err != nil {
		log.Fatalf("Failed to start consumer: %v", err)
	}

	log.Println("Data Plane Agent is running")
	log.Println("Listening for firewall rule events...")

	// Периодический вывод статистики
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()

		for range ticker.C {
			stats, err := app.GetStats()
			if err != nil {
				log.Printf("Failed to get stats: %v", err)
				continue
			}

			log.Printf("Statistics: Rules=%d, Packets Allowed=%d, Packets Blocked=%d, Bytes Allowed=%d, Bytes Blocked=%d",
				app.GetRuleCount(),
				stats.PacketsAllowed,
				stats.PacketsBlocked,
				stats.BytesAllowed,
				stats.BytesBlocked)
		}
	}()

	// Graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	log.Println("Shutting down Data Plane Agent...")
	fmt.Println("Agent stopped successfully")
}
