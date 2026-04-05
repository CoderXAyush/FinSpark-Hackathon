package kafka

import (
	"context"
	"log"

	"github.com/segmentio/kafka-go"
)

type Producer struct {
	w *kafka.Writer
}

func NewProducer(brokers []string, topic string) *Producer {
	return &Producer{
		w: &kafka.Writer{
			Addr:         kafka.TCP(brokers...),
			Topic:        topic,
			Async:        true,
			RequiredAcks: kafka.RequireOne,
			Balancer:     &kafka.Hash{},
		},
	}
}

// Publish is non-blocking relative to Kafka broker round-trip when Async is enabled on the writer.
func (p *Producer) Publish(ctx context.Context, tenantID string, payload []byte) error {
	msg := kafka.Message{
		Key:   []byte(tenantID),
		Value: payload,
	}
	return p.w.WriteMessages(ctx, msg)
}

func (p *Producer) Close() error {
	if p == nil || p.w == nil {
		return nil
	}
	if err := p.w.Close(); err != nil {
		log.Printf("kafka writer close: %v", err)
		return err
	}
	return nil
}
