const UNAUTHORIZED_STATUS = 401;
const UNAUTHORIZED_CODE = 'AUTH_UNAUTHORIZED';

export class ApiError extends Error {
  readonly status: number;
  readonly code: string;

  constructor(message: string, status: number, code: string) {
    super(message);
    this.name = 'ApiError';
    this.status = status;
    this.code = code;
    Object.setPrototypeOf(this, new.target.prototype);
  }

  isUnauthorized(): boolean {
    return (
      this.status === UNAUTHORIZED_STATUS || this.code === UNAUTHORIZED_CODE
    );
  }
}

export function isApiError(error: unknown): error is ApiError {
  return error instanceof ApiError;
}
