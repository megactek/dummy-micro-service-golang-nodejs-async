"use strict";
Object.defineProperty(exports, "__esModule", { value: true });
exports.validateStringLength = exports.validateRequired = exports.validatePassword = exports.validateEmail = exports.ValidationError = void 0;
// Shared validation utilities
class ValidationError extends Error {
    constructor(message, field) {
        super(message);
        this.field = field;
        this.name = "ValidationError";
    }
}
exports.ValidationError = ValidationError;
const validateEmail = (email) => {
    const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
    return emailRegex.test(email);
};
exports.validateEmail = validateEmail;
const validatePassword = (password) => {
    const errors = [];
    if (password.length < 8) {
        errors.push("Password must be at least 8 characters long");
    }
    if (!/[A-Z]/.test(password)) {
        errors.push("Password must contain at least one uppercase letter");
    }
    if (!/[a-z]/.test(password)) {
        errors.push("Password must contain at least one lowercase letter");
    }
    if (!/\d/.test(password)) {
        errors.push("Password must contain at least one number");
    }
    return {
        isValid: errors.length === 0,
        errors,
    };
};
exports.validatePassword = validatePassword;
const validateRequired = (value, fieldName) => {
    if (value === null || value === undefined || value === "") {
        throw new ValidationError(`${fieldName} is required`, fieldName);
    }
};
exports.validateRequired = validateRequired;
const validateStringLength = (value, min, max, fieldName) => {
    if (value.length < min) {
        throw new ValidationError(`${fieldName} must be at least ${min} characters long`, fieldName);
    }
    if (value.length > max) {
        throw new ValidationError(`${fieldName} must be no more than ${max} characters long`, fieldName);
    }
};
exports.validateStringLength = validateStringLength;
//# sourceMappingURL=validation.js.map