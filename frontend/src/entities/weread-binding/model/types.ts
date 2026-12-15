export interface WeReadBindingState {
  bound: boolean;
  keyMask?: string;
  updatedAt?: string;
}

export type WeReadKeyValidationResult =
  | {
      valid: true;
      normalizedKey: string;
    }
  | {
      valid: false;
      message: string;
    };
