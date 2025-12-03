package consumer

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

const (
	exchangeName = "firewall_events"
	exchangeType = "fanout"
	queueName    = "" // Auto-generated queue name
)

// RuleEvent представляет событие изменения правил
type RuleEvent struct {
	Type      string        `json:"type"` // "create", "update", "delete"
	Rule      *FirewallRule `json:"rule,omitempty"`
	RuleID    string        `json:"rule_id,omitempty"`
	Timestamp time.Time     `json:"timestamp"`
	NodeID    string        `json:"node_id"`
}

// FirewallRule представляет правило firewall
type FirewallRule struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Direction   string    `json:"direction"`
	Action      string    `json:"action"`
	Protocol    string    `json:"protocol"`
	SourceIP    string    `json:"source_ip"`
	DestIP      string    `json:"dest_ip"`
	SourcePort  uint16    `json:"source_port"`
	DestPort    uint16    `json:"dest_port"`
	Priority    int       `json:"priority"`
	Enabled     bool      `json:"enabled"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// EventHandler обрабатывает события из RabbitMQ
type EventHandler interface {
	HandleRuleCreate(rule *FirewallRule) error
	HandleRuleUpdate(rule *FirewallRule) error
	HandleRuleDelete(ruleID string) error
}

// Consumer получает события из RabbitMQ
type Consumer struct {
	conn     *amqp.Connection
	channel  *amqp.Channel
	url      string
	handler  EventHandler
	done     chan struct{}
}

// New создает новый Consumer
func New(rabbitmqURL string, handler EventHandler) (*Consumer, error) {
	c := &Consumer{
		url:     rabbitmqURL,
		handler: handler,
		done:    make(chan struct{}),
	}

	if err := c.connect(); err != nil {
		return nil, fmt.Errorf("failed to connect: %w", err)
	}

	return c, nil
}

// connect устанавливает соединение с RabbitMQ
func (c *Consumer) connect() error {
	var err error

	// Retry logic для подключения к RabbitMQ
	for i := 0; i < 10; i++ {
		c.conn, err = amqp.Dial(c.url)
		if err == nil {
			break
		}
		log.Printf("Failed to connect to RabbitMQ (attempt %d/10): %v", i+1, err)
		time.Sleep(3 * time.Second)
	}

	if err != nil {
		return fmt.Errorf("failed to dial: %w", err)
	}

	c.channel, err = c.conn.Channel()
	if err != nil {
		c.conn.Close()
		return fmt.Errorf("failed to open channel: %w", err)
	}

	// Объявляем exchange
	err = c.channel.ExchangeDeclare(
		exchangeName,
		exchangeType,
		true,  // durable
		false, // auto-deleted
		false, // internal
		false, // no-wait
		nil,   // arguments
	)
	if err != nil {
		c.channel.Close()
		c.conn.Close()
		return fmt.Errorf("failed to declare exchange: %w", err)
	}

	// Создаем временную очередь
	queue, err := c.channel.QueueDeclare(
		queueName, // name (empty = auto-generated)
		false,     // durable
		true,      // delete when unused
		true,      // exclusive
		false,     // no-wait
		nil,       // arguments
	)
	if err != nil {
		c.channel.Close()
		c.conn.Close()
		return fmt.Errorf("failed to declare queue: %w", err)
	}

	// Привязываем очередь к exchange
	err = c.channel.QueueBind(
		queue.Name,   // queue name
		"",           // routing key (not used for fanout)
		exchangeName, // exchange
		false,
		nil,
	)
	if err != nil {
		c.channel.Close()
		c.conn.Close()
		return fmt.Errorf("failed to bind queue: %w", err)
	}

	log.Printf("Consumer connected to RabbitMQ, queue: %s", queue.Name)
	return nil
}

// Start начинает обработку событий
func (c *Consumer) Start() error {
	// Получаем имя очереди
	queue, err := c.channel.QueueDeclare(
		queueName,
		false,
		true,
		true,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("failed to declare queue: %w", err)
	}

	// Привязываем очередь к exchange (на случай если не было сделано в connect)
	err = c.channel.QueueBind(
		queue.Name,
		"",
		exchangeName,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("failed to bind queue: %w", err)
	}

	// Начинаем получать сообщения
	msgs, err := c.channel.Consume(
		queue.Name,
		"",    // consumer tag
		true,  // auto-ack
		false, // exclusive
		false, // no-local
		false, // no-wait
		nil,   // args
	)
	if err != nil {
		return fmt.Errorf("failed to register consumer: %w", err)
	}

	log.Println("Consumer started, waiting for events...")

	// Обрабатываем сообщения
	go func() {
		for {
			select {
			case msg, ok := <-msgs:
				if !ok {
					log.Println("Message channel closed")
					return
				}
				c.handleMessage(msg)
			case <-c.done:
				log.Println("Consumer stopped")
				return
			}
		}
	}()

	return nil
}

// handleMessage обрабатывает полученное сообщение
func (c *Consumer) handleMessage(msg amqp.Delivery) {
	var event RuleEvent

	if err := json.Unmarshal(msg.Body, &event); err != nil {
		log.Printf("Failed to unmarshal event: %v", err)
		return
	}

	log.Printf("Received event: type=%s, rule_id=%s", event.Type, event.RuleID)

	// Обрабатываем событие в зависимости от типа
	switch event.Type {
	case "create":
		if event.Rule != nil {
			if err := c.handler.HandleRuleCreate(event.Rule); err != nil {
				log.Printf("Failed to handle rule create: %v", err)
			} else {
				log.Printf("Rule created: %s (%s)", event.Rule.Name, event.Rule.ID)
			}
		}
	case "update":
		if event.Rule != nil {
			if err := c.handler.HandleRuleUpdate(event.Rule); err != nil {
				log.Printf("Failed to handle rule update: %v", err)
			} else {
				log.Printf("Rule updated: %s (%s)", event.Rule.Name, event.Rule.ID)
			}
		}
	case "delete":
		if err := c.handler.HandleRuleDelete(event.RuleID); err != nil {
			log.Printf("Failed to handle rule delete: %v", err)
		} else {
			log.Printf("Rule deleted: %s", event.RuleID)
		}
	default:
		log.Printf("Unknown event type: %s", event.Type)
	}
}

// Close закрывает соединение с RabbitMQ
func (c *Consumer) Close() error {
	close(c.done)

	if c.channel != nil {
		if err := c.channel.Close(); err != nil {
			return err
		}
	}
	if c.conn != nil {
		if err := c.conn.Close(); err != nil {
			return err
		}
	}
	return nil
}
