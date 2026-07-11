package kafka

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/segmentio/kafka-go"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"

	"user-management/internal/config"
)

var tracer = otel.Tracer("kafka")

// Event represents a domain event sent to Kafka.
type Event struct {
	Type      string      `json:"type"`
	Payload   interface{} `json:"payload"`
	Timestamp time.Time   `json:"timestamp"`
}

// Producer publishes messages to Kafka topics.
type Producer struct {
	writer      *kafka.Writer
	topicPrefix string
}

// NewProducer creates a Kafka producer.
func NewProducer(cfg config.KafkaConfig) *Producer {
	w := &kafka.Writer{
		Addr:         kafka.TCP(cfg.Brokers...),
		Balancer:     &kafka.LeastBytes{},
		BatchTimeout: 10 * time.Millisecond,
		RequiredAcks: kafka.RequireOne,
	}

	return &Producer{writer: w, topicPrefix: cfg.TopicPrefix}
}

// Publish sends an event to a Kafka topic.
func (p *Producer) Publish(ctx context.Context, topic string, key string, event Event) error {
	ctx, span := tracer.Start(ctx, "kafka.Publish")
	defer span.End()

	fullTopic := p.topicPrefix + "." + topic
	span.SetAttributes(
		attribute.String("kafka.topic", fullTopic),
		attribute.String("kafka.key", key),
		attribute.String("event.type", event.Type),
	)

	event.Timestamp = time.Now().UTC()
	data, err := json.Marshal(event)
	if err != nil {
		return err
	}

	msg := kafka.Message{
		Topic: fullTopic,
		Key:   []byte(key),
		Value: data,
	}

	return p.writer.WriteMessages(ctx, msg)
}

// Close shuts down the writer.
func (p *Producer) Close() error {
	return p.writer.Close()
}

// Consumer reads messages from a Kafka topic.
type Consumer struct {
	reader *kafka.Reader
}

// NewConsumer creates a Kafka consumer for a specific topic.
func NewConsumer(cfg config.KafkaConfig, topic string) *Consumer {
	fullTopic := cfg.TopicPrefix + "." + topic
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  cfg.Brokers,
		GroupID:  cfg.ConsumerGroup,
		Topic:    fullTopic,
		MinBytes: 1,
		MaxBytes: 10e6,
	})
	return &Consumer{reader: r}
}

// Listen starts consuming messages and dispatches to handler.
func (c *Consumer) Listen(ctx context.Context, handler func(ctx context.Context, msg kafka.Message) error) {
	for {
		select {
		case <-ctx.Done():
			return
		default:
			msg, err := c.reader.ReadMessage(ctx)
			if err != nil {
				if ctx.Err() != nil {
					return
				}
				log.Printf("kafka consumer read error: %v", err)
				continue
			}

			msgCtx, span := tracer.Start(ctx, "kafka.HandleMessage")
			span.SetAttributes(
				attribute.String("kafka.topic", msg.Topic),
				attribute.Int64("kafka.offset", msg.Offset),
			)

			if err := handler(msgCtx, msg); err != nil {
				log.Printf("kafka handler error (topic=%s offset=%d): %v", msg.Topic, msg.Offset, err)
			}
			span.End()
		}
	}
}

// Close shuts down the reader.
func (c *Consumer) Close() error {
	return c.reader.Close()
}
