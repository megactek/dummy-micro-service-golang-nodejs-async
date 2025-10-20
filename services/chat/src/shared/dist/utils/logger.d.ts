export declare enum LogLevel {
    ERROR = "error",
    WARN = "warn",
    INFO = "info",
    DEBUG = "debug"
}
export interface LogEntry {
    level: LogLevel;
    message: string;
    service: string;
    timestamp: Date;
    metadata?: Record<string, any>;
}
export declare class Logger {
    private service;
    constructor(service: string);
    private log;
    error(message: string, metadata?: Record<string, any>): void;
    warn(message: string, metadata?: Record<string, any>): void;
    info(message: string, metadata?: Record<string, any>): void;
    debug(message: string, metadata?: Record<string, any>): void;
}
//# sourceMappingURL=logger.d.ts.map