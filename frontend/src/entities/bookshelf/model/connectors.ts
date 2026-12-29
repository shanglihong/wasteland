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

export function createDefaultReadingConnectors(): ReadingConnectorsConfig {
  return {
    wereadImport: { ...DEFAULT_WEREAD_IMPORT_CONFIG },
    updatedAt: '',
  };
}

let cachedConfig: ReadingConnectorsConfig = createDefaultReadingConnectors();
const listeners = new Set<() => void>();

function emitChange(): void {
  for (const listener of listeners) {
    listener();
  }
}

function subscribe(listener: () => void): () => void {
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

export function syncReadingConnectors(config: ReadingConnectorsConfig): void {
  cachedConfig = {
    wereadImport: { ...config.wereadImport },
    updatedAt: config.updatedAt,
  };
  emitChange();
}

export function resetReadingConnectors(): void {
  cachedConfig = createDefaultReadingConnectors();
  emitChange();
}
