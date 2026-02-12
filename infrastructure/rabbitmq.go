package infrastructure

import (
	"context"
	"fmt"
	"log/slog"

	"video_streaming/config"
	"video_streaming/logger"

	amqp "github.com/rabbitmq/amqp091-go"
)

type RabbitMQClient struct {
	Conn    *amqp.Connection
	Channel *amqp.Channel
}

func NewRabbitMQClient(cfg config.RabbitMQConfig) (*RabbitMQClient, error) {
	conn, err := amqp.Dial(cfg.Url)
	logger.FailOnError(err, fmt.Sprintf("failed to connect to RabbitMQ: %v", err))

	ch, err := conn.Channel()
	logger.FailOnError(err, fmt.Sprintf("failed to open a channel: %v", err))

	// Declare exchanges/queues
	err = ch.ExchangeDeclare(
		"video_events", // name
		"topic",        // type
		true,           // durable
		false,          // auto-deleted
		false,          // internal
		false,          // no-wait
		nil,            // arguments
	)
	if err != nil {
		return nil, err
	}

	return &RabbitMQClient{
		Conn:    conn,
		Channel: ch,
	}, nil
}

func (r *RabbitMQClient) Publish(ctx context.Context, routingKey string, body []byte) error {
	return r.Channel.PublishWithContext(ctx,
		"video_events", // exchange
		routingKey,     // routing key
		false,          // mandatory
		false,          // immediate
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		})
}

func (r *RabbitMQClient) Close() {
	if r.Channel != nil {
		r.Channel.Close()
	}
	if r.Conn != nil {
		r.Conn.Close()
	}
}

func (r *RabbitMQClient) Consume(queueName, routingKey string) (<-chan amqp.Delivery, error) {
	q, err := r.Channel.QueueDeclare(
		queueName, // name
		true,      // durable
		false,     // delete when unused
		false,     // exclusive
		false,     // no-wait
		nil,       // arguments
	)
	if err != nil {
		return nil, err
	}

	err = r.Channel.QueueBind(
		q.Name,         // queue name
		routingKey,     // routing key
		"video_events", // exchange
		false,
		nil,
	)
	if err != nil {
		return nil, err
	}

	msgs, err := r.Channel.Consume(
		q.Name, // queue
		"",     // consumer
		false,  // auto-ack
		false,  // exclusive
		false,  // no-local
		false,  // no-wait
		nil,    // args
	)
	if err != nil {
		return nil, err
	}

	slog.Info("Consuming from queue", "queue", queueName, "routing_key", routingKey)

	return msgs, nil
}
