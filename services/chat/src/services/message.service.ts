import { Kafka } from "kafkajs";
import { Logger } from "../utils/logger";
import { ServiceEvent } from "../types";

export class MessageService {
  private logger: Logger;
  private kafka: Kafka;
  private kafkaProducer: any = null;
  private kafkaConsumer: any = null;

  constructor() {
    this.logger = new Logger("message-service");

    this.kafka = new Kafka({
      clientId: "chat-service",
      brokers: [process.env.KAFKA_BROKER || "localhost:9092"],
    });
  }

  async initialize(): Promise<void> {
    try {
      await this.initializeKafka();
      await this.startKafkaConsumer();
      this.logger.info("Message service initialized successfully");
    } catch (error: any) {
      this.logger.error("Failed to initialize message service", {
        error: error.message,
      });
      throw error;
    }
  }

  private async initializeKafka(): Promise<void> {
    try {
      this.kafkaProducer = this.kafka.producer();
      await this.kafkaProducer.connect();
      this.logger.info("Kafka producer connected");
    } catch (error: any) {
      this.logger.error("Failed to connect to Kafka", { error: error.message });
      throw error;
    }
  }

  private async startKafkaConsumer(): Promise<void> {
    try {
      this.kafkaConsumer = this.kafka.consumer({
        groupId: "chat-service-group",
      });
      await this.kafkaConsumer.connect();

      // Subscribe to topics
      await this.kafkaConsumer.subscribe({ topic: "user-events" });
      await this.kafkaConsumer.subscribe({ topic: "transaction-events" });

      // Start consuming messages
      await this.kafkaConsumer.run({
        eachMessage: async ({
          topic,
          partition,
          message,
        }: {
          topic: string;
          partition: number;
          message: any;
        }) => {
          try {
            const event = JSON.parse(message.value.toString());
            this.logger.info(`Received event from ${topic}`, { event });

            // Handle different event types
            switch (topic) {
              case "user-events":
                this.handleUserEvent(event);
                break;
              case "transaction-events":
                this.handleTransactionEvent(event);
                break;
            }
          } catch (error: any) {
            this.logger.error("Error processing message", {
              error: error.message,
            });
          }
        },
      });

      this.logger.info("Kafka consumer started");
    } catch (error: any) {
      this.logger.error("Failed to start Kafka consumer", {
        error: error.message,
      });
      throw error;
    }
  }

  private handleUserEvent(event: any) {
    this.logger.info("Handling user event", { event });

    switch (event.type) {
      case "user.created":
        this.logger.info("New user created", {
          userId: event.data.id,
          email: event.data.email,
          username: event.data.username,
        });
        // Could create user's chat profile or send welcome message
        break;

      case "user.login":
        this.logger.info("User logged in", {
          userId: event.data.id,
          email: event.data.email,
          loginTime: event.data.loginTime,
        });
        // Could update user's online status or notify chat rooms
        break;

      default:
        this.logger.info("Unknown user event type", { eventType: event.type });
    }
  }

  private handleTransactionEvent(event: any) {
    this.logger.info("Handling transaction event", { event });

    switch (event.type) {
      case "transaction.created":
        this.logger.info("New transaction created", {
          transactionId: event.data.id,
          amount: event.data.amount,
          userId: event.data.userId,
        });
        // Could notify user in chat about new transaction
        break;

      case "transaction.updated":
        this.logger.info("Transaction updated", {
          transactionId: event.data.id,
          status: event.data.status,
          userId: event.data.userId,
        });
        // Could notify user about transaction status change in chat
        break;

      default:
        this.logger.info("Unknown transaction event type", {
          eventType: event.type,
        });
    }
  }

  async publishMessageEvent(eventType: string, payload: any): Promise<void> {
    const event: ServiceEvent = {
      type: eventType,
      payload,
      timestamp: new Date(),
      service: "chat-service",
    };

    try {
      await this.kafkaProducer.send({
        topic: "chat-events",
        messages: [
          {
            key: eventType,
            value: JSON.stringify(event),
          },
        ],
      });

      this.logger.info("Message event published", {
        eventType,
        service: "chat-service",
      });
    } catch (error: any) {
      this.logger.error("Failed to publish message event", {
        error: error.message,
        eventType,
      });
      throw error;
    }
  }

  async publishUserEvent(eventType: string, payload: any): Promise<void> {
    const event: ServiceEvent = {
      type: eventType,
      payload,
      timestamp: new Date(),
      service: "chat-service",
    };

    try {
      await this.kafkaProducer.send({
        topic: "user-events",
        messages: [
          {
            key: eventType,
            value: JSON.stringify(event),
          },
        ],
      });

      this.logger.info("User event published", {
        eventType,
        service: "chat-service",
      });
    } catch (error: any) {
      this.logger.error("Failed to publish user event", {
        error: error.message,
        eventType,
      });
      throw error;
    }
  }

  async close(): Promise<void> {
    try {
      if (this.kafkaProducer) {
        await this.kafkaProducer.disconnect();
        this.logger.info("Kafka producer disconnected");
      }

      if (this.kafkaConsumer) {
        await this.kafkaConsumer.disconnect();
        this.logger.info("Kafka consumer disconnected");
      }
    } catch (error: any) {
      this.logger.error("Error closing message service connections", {
        error: error.message,
      });
    }
  }
}
