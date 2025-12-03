package publisher

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"control-plane/models"

	amqp "github.com/rabbitmq/amqp091-go"
)

const (
	exchangeName = "firewall_events"
	exchangeType = "fanout"
)

// Publisher отвечает за публикацию событий в RabbitMQ
type Publisher struct {
	conn    *amqp.Connection
	channel *amqp.Channel
	url     string
}

// New создает новый Publisher
func New(rabbitmqURL string) (*Publisher, error) {
	p := &Publisher{
		url: rabbitmqURL,
	}

	if err := p.connect(); err != nil {
		return nil, fmt.Errorf("failed to connect: %w", err)
	}

	return p, nil
}

// connect устанавливает соединение с RabbitMQ
func (p *Publisher) connect() error {
	var err error

	// Retry logic для подключения к RabbitMQ
	for i := 0; i < 10; i++ {
		p.conn, err = amqp.Dial(p.url)
		if err == nil {
			break
		}
		log.Printf("Failed to connect to RabbitMQ (attempt %d/10): %v", i+1, err)
		time.Sleep(3 * time.Second)
	}

	if err != nil {
		return fmt.Errorf("failed to dial: %w", err)
	}

	p.channel, err = p.conn.Channel()
	if err != nil {
		p.conn.Close()
		return fmt.Errorf("failed to open channel: %w", err)
	}

	// Объявляем exchange
	err = p.channel.ExchangeDeclare(
		exchangeName,
		exchangeType,
		true,  // durable
		false, // auto-deleted
		false, // internal
		false, // no-wait
		nil,   // arguments
	)
	if err != nil {
		p.channel.Close()
		p.conn.Close()
		return fmt.Errorf("failed to declare exchange: %w", err)
	}

	log.Printf("Publisher connected to RabbitMQ and exchange '%s' declared", exchangeName)
	return nil
}

// PublishRuleEvent публикует событие изменения правила
func (p *Publisher) PublishRuleEvent(event *models.RuleEvent) error {
	event.Timestamp = time.Now()

	body, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("failed to marshal event: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = p.channel.PublishWithContext(
		ctx,
		exchangeName, // exchange
		"",           // routing key (not used for fanout)
		false,        // mandatory
		false,        // immediate
		amqp.Publishing{
			ContentType:  "application/json",
			Body:         body,
			DeliveryMode: amqp.Persistent,
			Timestamp:    time.Now(),
		},
	)

	if err != nil {
		return fmt.Errorf("failed to publish event: %w", err)
	}

	log.Printf("Published event: type=%s, rule_id=%s", event.Type, event.RuleID)
	return nil
}

// Close закрывает соединение с RabbitMQ
func (p *Publisher) Close() error {
	if p.channel != nil {
		if err := p.channel.Close(); err != nil {
			return err
		}
	}
	if p.conn != nil {
		if err := p.conn.Close(); err != nil {
			return err
		}
	}
	return nil
}
