import type { WeReadBindingState } from '../model/types';

const STORAGE_KEY_PREFIX = 'wasteland:weread-binding:';

interface StoredWeReadBindingRecord {
  keyMask?: unknown;
  updatedAt?: unknown;
}

const UNBOUND_STATE: WeReadBindingState = {
  bound: false,
};

function getStorageKey(userId: string): string {
  return `${STORAGE_KEY_PREFIX}${userId}`;
}

/**
 * 前端交互阶段的本地状态持久化（按 userId 隔离，仅存储脱敏掩码与更新时间，绝不落盘明文密钥）。
 * 后续对接后端 API 时仅需替换此处读写实现。
 */
export function loadLocalWeReadBinding(userId: string): WeReadBindingState {
  const trimmedId = userId.trim();
  if (!trimmedId) {
    return UNBOUND_STATE;
  }

  try {
    const raw = window.localStorage.getItem(getStorageKey(trimmedId));
    if (!raw) {
      return UNBOUND_STATE;
    }

    const parsed = JSON.parse(raw) as StoredWeReadBindingRecord;
    const keyMask =
      typeof parsed.keyMask === 'string' ? parsed.keyMask.trim() : '';
    const rawUpdatedAt =
      typeof parsed.updatedAt === 'string' ? parsed.updatedAt.trim() : '';
    const updatedAt =
      rawUpdatedAt && Number.isFinite(Date.parse(rawUpdatedAt))
        ? rawUpdatedAt
        : undefined;

    if (!keyMask) {
      return UNBOUND_STATE;
    }

    return {
      bound: true,
      keyMask,
      updatedAt,
    };
  } catch {
    return UNBOUND_STATE;
  }
}

export function saveLocalWeReadBinding(
  userId: string,
  keyMask: string,
  updatedAt: string,
): WeReadBindingState {
  const nextState: WeReadBindingState = {
    bound: true,
    keyMask,
    updatedAt,
  };

  const trimmedId = userId.trim();
  if (!trimmedId) {
    return nextState;
  }

  try {
    window.localStorage.setItem(
      getStorageKey(trimmedId),
      JSON.stringify({ keyMask, updatedAt }),
    );
  } catch {
    // 隐私模式或存储受限时降级为当前会话内存态
  }

  return nextState;
}

export function clearLocalWeReadBinding(userId: string): void {
  const trimmedId = userId.trim();
  if (!trimmedId) {
    return;
  }

  try {
    window.localStorage.removeItem(getStorageKey(trimmedId));
  } catch {
    // 忽略受限存储异常
  }
}
