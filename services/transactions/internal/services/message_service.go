package services

import (
	"context"
	"encoding/json"
	"log"
	"transaction-service/internal/config"

	"github.com/segmentio/kafka-go"
)

type MessageService struct {
	config      *config.Config
	kafkaWriter *kafka.Writer
	kafkaReader *kafka.Reader
}

func NewMessageService(cfg *config.Config) *MessageService {
	return &MessageService{
		config: cfg,
	}
}

func (s *MessageService) InitializeKafka() error {
	// Initialize Kafka writer
	s.kafkaWriter = &kafka.Writer{
		Addr:     kafka.TCP(s.config.KafkaBroker),
		Topic:    "transaction-events",
		Balancer: &kafka.LeastBytes{},
	}

	// Initialize Kafka reader
	s.kafkaReader = kafka.NewReader(kafka.ReaderConfig{
		Brokers: []string{s.config.KafkaBroker},
		Topic:   "user-events",
		GroupID: "transaction-service-group",
	})

	log.Println("Kafka initialized for transaction service")
	return nil
}

func (s *MessageService) StartKafkaConsumer() {
	go func() {
		for {
			msg, err := s.kafkaReader.ReadMessage(context.Background())
			if err != nil {
				log.Printf("Error reading message: %v", err)
				continue
			}

			var event map[string]interface{}
			if err := json.Unmarshal(msg.Value, &event); err != nil {
				log.Printf("Error unmarshaling message: %v", err)
				continue
			}

			log.Printf("Received user event: %+v", event)
			s.handleUserEvent(event)
		}
	}()
}

func (s *MessageService) handleUserEvent(event map[string]interface{}) {
	log.Printf("Handling user event: %+v", event)

	eventType, ok := event["type"].(string)
	if !ok {
		log.Printf("Invalid event type")
		return
	}

	switch eventType {
	case "user.created":
		log.Printf("New user created: %+v", event["data"])
		// Could create user's transaction account or initialize balance

	case "user.login":
		log.Printf("User logged in: %+v", event["data"])
		// Could update user's last login time or activity

	default:
		log.Printf("Unknown user event type: %s", eventType)
	}
}

func (s *MessageService) PublishTransactionEvent(eventType string, data interface{}) error {
	event := map[string]interface{}{
		"type":      eventType,
		"data":      data,
		"timestamp": "2024-01-01T00:00:00Z", // Simplified for demo
		"service":   "transaction-service",
	}

	// Publish to Kafka only
	if err := s.publishToKafka(event); err != nil {
		log.Printf("Failed to publish to Kafka: %v", err)
		return err
	}

	log.Printf("Transaction event published: %s", eventType)
	return nil
}

func (s *MessageService) publishToKafka(event map[string]interface{}) error {
	eventJSON, _ := json.Marshal(event)
	return s.kafkaWriter.WriteMessages(context.Background(), kafka.Message{
		Key:   []byte("transaction"),
		Value: eventJSON,
	})
}

func (s *MessageService) Close() error {
	if s.kafkaWriter != nil {
		if err := s.kafkaWriter.Close(); err != nil {
			log.Printf("Error closing Kafka writer: %v", err)
		}
	}
	if s.kafkaReader != nil {
		if err := s.kafkaReader.Close(); err != nil {
			log.Printf("Error closing Kafka reader: %v", err)
		}
	}
	return nil
}
