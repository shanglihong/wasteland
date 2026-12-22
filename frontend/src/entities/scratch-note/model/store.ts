import { useSyncExternalStore } from 'react';
import type { ScratchNote } from './types';

const STORAGE_KEY = 'wasteland.scratch_notes.v1';
const MAX_NOTES = 200;

let notesCache: readonly ScratchNote[] = readNotesFromStorage();
const listeners = new Set<() => void>();
let storageListenerAttached = false;

function isValidScratchNote(value: unknown): value is ScratchNote {
  if (!value || typeof value !== 'object') {
    return false;
  }
  const candidate = value as Record<string, unknown>;
  return (
    typeof candidate.id === 'string' &&
    candidate.id.length > 0 &&
    typeof candidate.content === 'string' &&
    candidate.content.trim().length > 0 &&
    typeof candidate.pinned === 'boolean' &&
    typeof candidate.createdAt === 'string'
  );
}

function readNotesFromStorage(): readonly ScratchNote[] {
  if (typeof window === 'undefined') {
    return [];
  }
  try {
    const raw = window.localStorage.getItem(STORAGE_KEY);
    if (!raw) {
      return [];
    }
    const parsed: unknown = JSON.parse(raw);
    if (!Array.isArray(parsed)) {
      return [];
    }
    return parsed.filter(isValidScratchNote).slice(0, MAX_NOTES);
  } catch {
    return [];
  }
}

function writeNotesToStorage(next: readonly ScratchNote[]): void {
  if (typeof window === 'undefined') {
    return;
  }
  try {
    window.localStorage.setItem(STORAGE_KEY, JSON.stringify(next));
  } catch {
    // 忽略配额或隐私模式下的存储异常
  }
}

function emitChange(): void {
  for (const listener of listeners) {
    listener();
  }
}

function ensureStorageListener(): void {
  if (storageListenerAttached || typeof window === 'undefined') {
    return;
  }
  storageListenerAttached = true;
  window.addEventListener('storage', (event: StorageEvent) => {
    if (event.key !== STORAGE_KEY) {
      return;
    }
    notesCache = readNotesFromStorage();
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

function getSnapshot(): readonly ScratchNote[] {
  return notesCache;
}

function createNoteId(): string {
  if (
    typeof crypto !== 'undefined' &&
    typeof crypto.randomUUID === 'function'
  ) {
    return crypto.randomUUID();
  }
  return `note-${Date.now()}-${Math.random().toString(36).slice(2, 8)}`;
}

export function addScratchNote(rawContent: string): ScratchNote | null {
  const content = rawContent.trim();
  if (!content) {
    return null;
  }

  const created: ScratchNote = {
    id: createNoteId(),
    content,
    pinned: false,
    createdAt: new Date().toISOString(),
  };

  notesCache = [created, ...notesCache].slice(0, MAX_NOTES);
  writeNotesToStorage(notesCache);
  emitChange();
  return created;
}

export function deleteScratchNote(id: string): void {
  const next = notesCache.filter((note) => note.id !== id);
  if (next.length === notesCache.length) {
    return;
  }
  notesCache = next;
  writeNotesToStorage(notesCache);
  emitChange();
}

export function togglePinScratchNote(id: string): void {
  let changed = false;
  const next = notesCache.map((note) => {
    if (note.id !== id) {
      return note;
    }
    changed = true;
    return {
      ...note,
      pinned: !note.pinned,
    };
  });

  if (!changed) {
    return;
  }
  notesCache = next;
  writeNotesToStorage(notesCache);
  emitChange();
}

export function useScratchNotes(): readonly ScratchNote[] {
  return useSyncExternalStore(subscribe, getSnapshot, getSnapshot);
}
