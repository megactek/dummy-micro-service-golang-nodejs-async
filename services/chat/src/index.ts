import express from "express";
import http from "http";
import { Server as SocketIOServer, Socket } from "socket.io";
import cors from "cors";
import jwt from "jsonwebtoken";
import { v4 as uuidv4 } from "uuid";
import dotenv from "dotenv";

import { Logger } from "./utils/logger";
import { ChatMessage } from "./types";
import { MessageService } from "./services/message.service";

// Extend Socket interface to include custom properties
interface CustomSocket extends Socket {
  userId?: string;
  userEmail?: string;
  username?: string;
  currentRoom?: string;
}

dotenv.config();

const app: express.Application = express();
const server = http.createServer(app);
const io = new SocketIOServer(server, {
  cors: {
    origin: process.env.ALLOWED_ORIGINS?.split(",") || [
      "http://localhost:3000",
    ],
    methods: ["GET", "POST"],
    credentials: true,
  },
});

const logger = new Logger("chat-service");
const messageService = new MessageService();

// In-memory message storage (replaces Redis)
const messageStorage = new Map<string, ChatMessage[]>();

// Middleware
app.use(cors());
app.use(express.json());

// Store active connections
const activeConnections = new Map<string, CustomSocket>();

// Socket.IO authentication middleware
io.use(async (socket: CustomSocket, next) => {
  try {
    const token = socket.handshake.auth.token;
    if (!token) {
      return next(new Error("Authentication error"));
    }

    const decoded = jwt.verify(
      token,
      process.env.JWT_SECRET || "your-secret-key"
    ) as any;
    socket.userId = decoded.sub;
    socket.userEmail = decoded.email;
    socket.username = decoded.username;
    next();
  } catch (err) {
    next(new Error("Authentication error"));
  }
});

// Socket.IO connection handling
io.on("connection", (socket: CustomSocket) => {
  logger.info(`User connected: ${socket.username} (${socket.userId})`);

  // Store connection
  if (socket.userId) {
    activeConnections.set(socket.userId, socket);
  }

  // Join user to their personal room
  if (socket.userId) {
    socket.join(`user:${socket.userId}`);
  }

  // Handle joining chat rooms
  socket.on("join-room", (roomId: string) => {
    socket.join(`room:${roomId}`);
    socket.currentRoom = roomId;
    logger.info(`User ${socket.username} joined room: ${roomId}`);

    // Notify others in the room
    socket.to(`room:${roomId}`).emit("user-joined", {
      userId: socket.userId,
      username: socket.username,
      timestamp: new Date(),
    });
  });

  // Handle leaving chat rooms
  socket.on("leave-room", (roomId: string) => {
    socket.leave(`room:${roomId}`);
    socket.currentRoom = undefined;
    logger.info(`User ${socket.username} left room: ${roomId}`);

    // Notify others in the room
    socket.to(`room:${roomId}`).emit("user-left", {
      userId: socket.userId,
      username: socket.username,
      timestamp: new Date(),
    });
  });

  // Handle sending messages
  socket.on(
    "send-message",
    async (data: {
      content: string;
      roomId?: string;
      targetUserId?: string;
    }) => {
      try {
        const message: ChatMessage = {
          id: uuidv4(),
          userId: socket.userId!,
          content: data.content,
          timestamp: new Date(),
          roomId: data.roomId || socket.currentRoom,
        };

        // Store message in memory
        const storageKey = message.roomId || `user:${message.userId}`;
        if (!messageStorage.has(storageKey)) {
          messageStorage.set(storageKey, []);
        }
        messageStorage.get(storageKey)!.push(message);

        // Keep only last 100 messages per room/user
        const messages = messageStorage.get(storageKey)!;
        if (messages.length > 100) {
          messages.splice(0, messages.length - 100);
        }

        // Emit to room or direct message
        if (message.roomId) {
          io.to(`room:${message.roomId}`).emit("new-message", message);
        } else {
          // Direct message - emit to specific user
          if (data.targetUserId) {
            const targetSocket = activeConnections.get(data.targetUserId);
            if (targetSocket) {
              targetSocket.emit("new-message", message);
            }
          }
          socket.emit("new-message", message);
        }

        // Publish message event
        await messageService.publishMessageEvent("message.sent", message);

        logger.info(
          `Message sent by ${socket.username}: ${message.content.substring(
            0,
            50
          )}...`
        );
      } catch (error: any) {
        logger.error("Error sending message", { error: error.message });
        socket.emit("error", { message: "Failed to send message" });
      }
    }
  );

  // Handle typing indicators
  socket.on("typing-start", (data: { roomId: string }) => {
    if (data.roomId) {
      socket.to(`room:${data.roomId}`).emit("user-typing", {
        userId: socket.userId,
        username: socket.username,
        isTyping: true,
      });
    }
  });

  socket.on("typing-stop", (data: { roomId: string }) => {
    if (data.roomId) {
      socket.to(`room:${data.roomId}`).emit("user-typing", {
        userId: socket.userId,
        username: socket.username,
        isTyping: false,
      });
    }
  });

  // Handle disconnection
  socket.on("disconnect", () => {
    logger.info(`User disconnected: ${socket.username} (${socket.userId})`);
    if (socket.userId) {
      activeConnections.delete(socket.userId);
    }

    // Notify current room if any
    if (socket.currentRoom) {
      socket.to(`room:${socket.currentRoom}`).emit("user-left", {
        userId: socket.userId,
        username: socket.username,
        timestamp: new Date(),
      });
    }
  });
});

// REST API endpoints
app.get("/health", (req, res) => {
  res.json({ status: "ok", service: "chat-service" });
});

app.get("/rooms/:roomId/messages", async (req, res) => {
  try {
    const { roomId } = req.params;
    const { limit = 50, offset = 0 } = req.query;

    const storageKey = `room:${roomId}`;
    const allMessages = messageStorage.get(storageKey) || [];
    const startIndex = parseInt(offset as string);
    const endIndex = startIndex + parseInt(limit as string);
    const messages = allMessages.slice(startIndex, endIndex);
    res.json({ messages });
  } catch (error: any) {
    logger.error("Error fetching messages", { error: error.message });
    res.status(500).json({ error: "Failed to fetch messages" });
  }
});

app.get("/users/online", (req, res) => {
  const onlineUsers = Array.from(activeConnections.values()).map((socket) => ({
    userId: socket.userId,
    username: socket.username,
    email: socket.userEmail,
  }));

  res.json({ onlineUsers });
});

// Initialize services
async function initializeServices() {
  try {
    await messageService.initialize();
    logger.info("All services initialized successfully");
  } catch (error: any) {
    logger.error("Failed to initialize services", { error: error.message });
    process.exit(1);
  }
}

const PORT = process.env.PORT || 3002;
server.listen(PORT, async () => {
  await initializeServices();
  logger.info(`Chat service running on port ${PORT}`);
});

// Graceful shutdown
process.on("SIGTERM", async () => {
  logger.info("SIGTERM received, shutting down gracefully");
  await messageService.close();
  server.close(() => {
    process.exit(0);
  });
});

export { app, server, io };
