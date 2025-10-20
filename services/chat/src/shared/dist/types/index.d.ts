export interface User {
    id: string;
    email: string;
    username: string;
    createdAt: Date;
    updatedAt: Date;
}
export interface AuthToken {
    accessToken: string;
    refreshToken: string;
    expiresIn: number;
}
export interface ChatMessage {
    id: string;
    userId: string;
    content: string;
    timestamp: Date;
    roomId?: string;
}
export interface Transaction {
    id: string;
    userId: string;
    amount: number;
    type: "credit" | "debit";
    status: "pending" | "completed" | "failed";
    description: string;
    createdAt: Date;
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
export interface PaginationParams {
    page: number;
    limit: number;
}
export interface PaginatedResponse<T> {
    data: T[];
    total: number;
    page: number;
    limit: number;
    totalPages: number;
}
//# sourceMappingURL=index.d.ts.map