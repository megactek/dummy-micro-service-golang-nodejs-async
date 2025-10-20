// Independent types for chat service
export interface ChatMessage {
  id: string;
  userId: string;
  content: string;
  timestamp: Date;
  roomId?: string;
}

export interface ServiceEvent {
  type: string;
  payload: any;
  timestamp: Date;
  service: string;
}

export interface ApiResponse<T = any> {
  success: boolean;
  data?: T;
  error?: string;
  message?: string;
}
