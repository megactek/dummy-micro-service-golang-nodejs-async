package services

import (
	"auth-service/internal/models"
	"auth-service/pkg/logger"
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/IBM/sarama"
)

// KafkaService handles Kafka operations
type KafkaService struct {
	producer sarama.SyncProducer
	consumer sarama.ConsumerGroup
	logger   *logger.Logger
}

// NewKafkaService creates a new Kafka service
func NewKafkaService(broker string, logger *logger.Logger) (*KafkaService, error) {
	config := sarama.NewConfig()
	config.Producer.Return.Successes = true
	config.Producer.RequiredAcks = sarama.WaitForAll
	config.Producer.Retry.Max = 5
	config.Consumer.Group.Rebalance.Strategy = sarama.BalanceStrategyRoundRobin
	config.Consumer.Offsets.Initial = sarama.OffsetNewest

	// Create producer
	producer, err := sarama.NewSyncProducer([]string{broker}, config)
	if err != nil {
		return nil, fmt.Errorf("failed to create producer: %w", err)
	}

	// Create consumer group
	consumer, err := sarama.NewConsumerGroup([]string{broker}, "auth-service-group", config)
	if err != nil {
		return nil, fmt.Errorf("failed to create consumer group: %w", err)
	}

	return &KafkaService{
		producer: producer,
		consumer: consumer,
		logger:   logger,
	}, nil
}

// PublishUserEvent publishes user events to Kafka
func (k *KafkaService) PublishUserEvent(eventType string, userID string, data interface{}) error {
	event := models.UserEvent{
		EventType: eventType,
		UserID:    userID,
		Data:      data,
		Timestamp: time.Now(),
	}

	eventJSON, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("failed to marshal event: %w", err)
	}

	message := &sarama.ProducerMessage{
		Topic: "user-events",
		Key:   sarama.StringEncoder(userID),
		Value: sarama.StringEncoder(eventJSON),
	}

	partition, offset, err := k.producer.SendMessage(message)
	if err != nil {
		return fmt.Errorf("failed to send message: %w", err)
	}

	k.logger.Info("Event published successfully",
		"event_type", eventType,
		"user_id", userID,
		"partition", partition,
		"offset", offset)

	return nil
}

// StartConsuming starts consuming messages from Kafka
func (k *KafkaService) StartConsuming(ctx context.Context, handler KafkaEventHandler) error {
	consumerHandler := &kafkaConsumerHandler{
		handler: handler,
		logger:  k.logger,
	}

	for {
		select {
		case <-ctx.Done():
			k.logger.Info("Stopping Kafka consumer")
			return ctx.Err()
		default:
			err := k.consumer.Consume(ctx, []string{"user-events"}, consumerHandler)
			if err != nil {
				k.logger.Error("Error consuming messages", "error", err)
				time.Sleep(time.Second * 5) // Wait before retrying
			}
		}
	}
}

// Close closes the Kafka service
func (k *KafkaService) Close() error {
	if err := k.producer.Close(); err != nil {
		k.logger.Error("Error closing producer", "error", err)
	}
	if err := k.consumer.Close(); err != nil {
		k.logger.Error("Error closing consumer", "error", err)
	}
	return nil
}

// KafkaEventHandler interface for handling Kafka events
type KafkaEventHandler interface {
	HandleUserEvent(event *models.UserEvent) error
}

// kafkaConsumerHandler implements sarama.ConsumerGroupHandler
type kafkaConsumerHandler struct {
	handler KafkaEventHandler
	logger  *logger.Logger
}

// Setup is run at the beginning of a new session
func (h *kafkaConsumerHandler) Setup(sarama.ConsumerGroupSession) error {
	return nil
}

// Cleanup is run at the end of a session
func (h *kafkaConsumerHandler) Cleanup(sarama.ConsumerGroupSession) error {
	return nil
}

// ConsumeClaim must start a consumer loop of ConsumerGroupClaim's Messages()
func (h *kafkaConsumerHandler) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	for {
		select {
		case message := <-claim.Messages():
			if message == nil {
				return nil
			}

			var event models.UserEvent
			if err := json.Unmarshal(message.Value, &event); err != nil {
				h.logger.Error("Failed to unmarshal event", "error", err)
				session.MarkMessage(message, "")
				continue
			}

			if err := h.handler.HandleUserEvent(&event); err != nil {
				h.logger.Error("Failed to handle event", "error", err, "event_type", event.EventType)
			}

			session.MarkMessage(message, "")

		case <-session.Context().Done():
			return nil
		}
	}
}
