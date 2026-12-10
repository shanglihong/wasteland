import type { FeedbackTone } from '@/shared/ui';

export interface AuthFeedbackNotice {
  id: number;
  message: string;
  tone: FeedbackTone;
}

export interface AuthFeedbackRouteState {
  authFeedback: AuthFeedbackNotice;
}

let nextFeedbackId = 1;

export function createAuthFeedbackNotice(
  message: string,
  tone: FeedbackTone = 'info',
): AuthFeedbackNotice {
  const id = nextFeedbackId++;
  return {
    id,
    message,
    tone,
  };
}

export function createAuthErrorRouteState(
  message: string,
): AuthFeedbackRouteState {
  return {
    authFeedback: createAuthFeedbackNotice(message, 'error'),
  };
}

export function readAuthFeedbackFromRouteState(
  state: unknown,
): AuthFeedbackNotice | null {
  if (
    typeof state !== 'object' ||
    state === null ||
    !('authFeedback' in state)
  ) {
    return null;
  }

  const candidate = (state as { authFeedback?: unknown }).authFeedback;
  if (typeof candidate !== 'object' || candidate === null) {
    return null;
  }

  const record = candidate as Record<string, unknown>;
  const id = record.id;
  const message =
    typeof record.message === 'string' ? record.message.trim() : '';
  const tone = record.tone;

  if (
    typeof id !== 'number' ||
    !message ||
    (tone !== 'info' && tone !== 'error')
  ) {
    return null;
  }

  return { id, message, tone };
}
