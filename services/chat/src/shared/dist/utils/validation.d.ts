export declare class ValidationError extends Error {
    field?: string | undefined;
    constructor(message: string, field?: string | undefined);
}
export declare const validateEmail: (email: string) => boolean;
export declare const validatePassword: (password: string) => {
    isValid: boolean;
    errors: string[];
};
export declare const validateRequired: (value: any, fieldName: string) => void;
export declare const validateStringLength: (value: string, min: number, max: number, fieldName: string) => void;
//# sourceMappingURL=validation.d.ts.map