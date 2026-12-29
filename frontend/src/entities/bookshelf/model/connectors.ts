import { useSyncExternalStore } from 'react';
import type { NoteType } from './types';

export interface WeReadImportConfig {
  /** 是否启用微信读书笔记导入 */
  enabled: boolean;
  /** 落位策略：按原书章节自动匹配/新建碎片目录 */
  folderStrategy: 'by_chapter';
  /** 缺失章节名时的兜底子目录名 */
  fallbackFolderName: string;
  /** 默认类型映射（预留后续按颜色/前缀扩展的口子） */
  highlightDefaultType: NoteType;
  thoughtDefaultType: NoteType;
}

export interface ReadingConnectorsConfig {
  wereadImport: WeReadImportConfig;
  updatedAt: string;
}

export const DEFAULT_WEREAD_FALLBACK_FOLDER = '微信读书摘录';

const DEFAULT_WEREAD_IMPORT_CONFIG: WeReadImportConfig = {
  enabled: false,
  folderStrategy: 'by_chapter',
  fallbackFolderName: DEFAULT_WEREAD_FALLBACK_FOLDER,
  highlightDefaultType: 'quote',
  thoughtDefaultType: 'insight',
};

const CONNECTORS_STORAGE_KEY = 'wasteland.reading.connectors.v1';

function createDefaultConfig(): ReadingConnectorsConfig {
  return {
    wereadImport: { ...DEFAULT_WEREAD_IMPORT_CONFIG },
    updatedAt: '',
  };
}

function sanitizeConnectorsConfig(raw: unknown): ReadingConnectorsConfig {
  if (!raw || typeof raw !== 'object') {
    return createDefaultConfig();
  }
  const obj = raw as Record<string, unknown>;
  const imp =
    obj.wereadImport && typeof obj.wereadImport === 'object'
      ? (obj.wereadImport as Record<string, unknown>)
      : {};

  return {
    wereadImport: {
      ...DEFAULT_WEREAD_IMPORT_CONFIG,
      enabled:
        typeof imp.enabled === 'boolean'
          ? imp.enabled
          : DEFAULT_WEREAD_IMPORT_CONFIG.enabled,
    },
    updatedAt: typeof obj.updatedAt === 'string' ? obj.updatedAt : '',
  };
}

function readConnectorsFromStorage(): ReadingConnectorsConfig {
  if (typeof window === 'undefined') {
    return createDefaultConfig();
  }
  try {
    const raw = window.localStorage.getItem(CONNECTORS_STORAGE_KEY);
    return raw ? sanitizeConnectorsConfig(JSON.parse(raw)) : createDefaultConfig();
  } catch {
    return createDefaultConfig();
  }
}

let cachedConfig: ReadingConnectorsConfig = readConnectorsFromStorage();
const listeners = new Set<() => void>();
let storageListenerBound = false;

function emitChange(): void {
  for (const listener of listeners) {
    listener();
  }
}

function ensureStorageListener(): void {
  if (storageListenerBound || typeof window === 'undefined') {
    return;
  }
  storageListenerBound = true;
  window.addEventListener('storage', (event: StorageEvent) => {
    if (event.key !== CONNECTORS_STORAGE_KEY) {
      return;
    }
    cachedConfig = readConnectorsFromStorage();
    emitChange();
  });
}

function subscribe(listener: () => void): () => void {
  ensureStorageListener();
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

function getSnapshot(): ReadingConnectorsConfig {
  return cachedConfig;
}

export function useReadingConnectors(): ReadingConnectorsConfig {
  return useSyncExternalStore(subscribe, getSnapshot, getSnapshot);
}

export function saveWeReadImportConfig(
  input: Pick<WeReadImportConfig, 'enabled'>,
): ReadingConnectorsConfig {
  const next = sanitizeConnectorsConfig({
    wereadImport: {
      ...cachedConfig.wereadImport,
      enabled: input.enabled,
    },
    updatedAt: new Date().toISOString(),
  });
  cachedConfig = next;
  if (typeof window !== 'undefined') {
    try {
      window.localStorage.setItem(CONNECTORS_STORAGE_KEY, JSON.stringify(next));
    } catch {
      // 忽略存储异常
    }
  }
  emitChange();
  return next;
}
