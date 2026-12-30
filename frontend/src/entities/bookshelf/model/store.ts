import { useSyncExternalStore } from 'react';
import type { MindElixirData } from 'mind-elixir';
import type {
  BookConcept,
  BookFolder,
  BookNote,
  BookshelfSnapshot,
  EmotionMood,
  FolderHeading,
  NoteType,
  ShelfBook,
  ShelfTag,
} from './types';

export interface NoteTypeMeta {
  id: NoteType;
  label: string;
}

export const NOTE_TYPES: readonly NoteTypeMeta[] = [
  { id: 'quote', label: '金句收藏' },
  { id: 'story', label: '故事案例' },
  { id: 'association', label: '联想发散' },
  { id: 'question', label: '疑问' },
  { id: 'insight', label: '洞见时刻' },
  { id: 'emotion', label: '情绪感受' },
  { id: 'action', label: '行动灵感' },
];

export interface EmotionMoodMeta {
  id: EmotionMood;
  label: string;
}

export const EMOTION_MOODS: readonly EmotionMoodMeta[] = [
  { id: 'joy', label: '喜' },
  { id: 'anger', label: '怒' },
  { id: 'sadness', label: '哀' },
  { id: 'delight', label: '乐' },
];

export const NOTE_TYPE_LABELS: Readonly<Record<NoteType, string>> =
  NOTE_TYPES.reduce(
    (acc, item) => {
      acc[item.id] = item.label;
      return acc;
    },
    {} as Record<NoteType, string>,
  );

export const EMOTION_MOOD_LABELS: Readonly<Record<EmotionMood, string>> =
  EMOTION_MOODS.reduce(
    (acc, item) => {
      acc[item.id] = item.label;
      return acc;
    },
    {} as Record<EmotionMood, string>,
  );

function cloneMindmap(data?: MindElixirData): MindElixirData | undefined {
  if (!data) {
    return undefined;
  }
  const cloned = JSON.parse(JSON.stringify(data)) as MindElixirData;
  delete cloned.theme;
  return cloned;
}

let snapshotCache: BookshelfSnapshot = { books: [], tags: [] };
const listeners = new Set<() => void>();

function updateSnapshot(next: BookshelfSnapshot): void {
  snapshotCache = next;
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

function getSnapshot(): BookshelfSnapshot {
  return snapshotCache;
}

export function useBookshelf(): BookshelfSnapshot {
  return useSyncExternalStore(subscribe, getSnapshot, getSnapshot);
}

export interface UpsertShelfBookOptions {
  replaceConcepts?: boolean;
}

export function upsertShelfBook(
  book: ShelfBook,
  options?: UpsertShelfBookOptions,
): ShelfBook {
  const existingIndex = snapshotCache.books.findIndex(
    (item) =>
      item.id === book.id || item.wereadBookId === book.wereadBookId,
  );
  const existing = existingIndex >= 0 ? snapshotCache.books[existingIndex] : null;
  const merged: ShelfBook = existing
    ? {
        ...book,
        initialConcepts: options?.replaceConcepts
          ? [...book.initialConcepts]
          : existing.initialConcepts,
        folders: existing.folders,
        notes: existing.notes,
        mindmap: existing.mindmap,
      }
    : book;
  const nextBooks =
    existingIndex >= 0
      ? snapshotCache.books.map((item, index) =>
          index === existingIndex ? merged : item,
        )
      : [merged, ...snapshotCache.books];

  updateSnapshot({
    ...snapshotCache,
    books: nextBooks,
  });
  return merged;
}

export function syncBookConcepts(
  bookId: string,
  concepts: readonly BookConcept[],
): void {
  const exists = snapshotCache.books.some((book) => book.id === bookId);
  if (!exists) {
    return;
  }
  const validIds = new Set(concepts.map((concept) => concept.id));
  updateSnapshot({
    ...snapshotCache,
    books: snapshotCache.books.map((book) =>
      book.id === bookId
        ? {
            ...book,
            initialConcepts: [...concepts],
            notes: book.notes.map((note) =>
              note.conceptId && !validIds.has(note.conceptId)
                ? { ...note, conceptId: '' }
                : note,
            ),
          }
        : book,
    ),
  });
}

export function syncShelfBooks(books: readonly ShelfBook[]): void {
  const existingById = new Map(
    snapshotCache.books.map((item) => [item.id, item]),
  );
  const merged = books.map((incoming) => {
    const local = existingById.get(incoming.id);
    if (!local) {
      return incoming;
    }
    return {
      ...incoming,
      initialConcepts: local.initialConcepts,
      folders: local.folders,
      notes: local.notes,
      mindmap: local.mindmap,
    };
  });
  updateSnapshot({
    ...snapshotCache,
    books: merged,
  });
}

export function syncShelfTags(tags: readonly ShelfTag[]): void {
  updateSnapshot({
    ...snapshotCache,
    tags: [...tags],
  });
}

export function syncBookFolders(
  bookId: string,
  remoteFolders: readonly BookFolder[],
): void {
  const target = snapshotCache.books.find((book) => book.id === bookId);
  if (!target) {
    return;
  }
  const existingById = new Map(
    target.folders.map((folder) => [folder.id, folder]),
  );
  const mergedFolders: BookFolder[] = remoteFolders.map((remote) => {
    const existing = existingById.get(remote.id);
    return {
      ...remote,
      headings: existing ? existing.headings : remote.headings,
    };
  });
  updateSnapshot({
    ...snapshotCache,
    books: snapshotCache.books.map((book) =>
      book.id === bookId
        ? {
            ...book,
            folders: mergedFolders,
          }
        : book,
    ),
  });
}

export function upsertBookFolder(bookId: string, folder: BookFolder): void {
  const target = snapshotCache.books.find((book) => book.id === bookId);
  if (!target) {
    return;
  }
  const exists = target.folders.some((item) => item.id === folder.id);
  const now = new Date().toISOString();
  updateSnapshot({
    ...snapshotCache,
    books: snapshotCache.books.map((book) => {
      if (book.id !== bookId) {
        return book;
      }
      const nextFolders = exists
        ? book.folders.map((item) =>
            item.id === folder.id
              ? { ...item, name: folder.name, noteCount: folder.noteCount }
              : item,
          )
        : [...book.folders, folder];
      return {
        ...book,
        folders: nextFolders,
        updatedAt: now,
      };
    }),
  });
}

export function removeBookFolder(bookId: string, folderId: string): void {
  const now = new Date().toISOString();
  updateSnapshot({
    ...snapshotCache,
    books: snapshotCache.books.map((book) =>
      book.id === bookId
        ? {
            ...book,
            folders: book.folders.filter((item) => item.id !== folderId),
            updatedAt: now,
          }
        : book,
    ),
  });
}

export const MAX_FOLDER_NAME_LENGTH = 40;
export const MAX_HEADING_TITLE_LENGTH = 60;
export const MAX_NOTE_CONTENT_LENGTH = 2000;
export const MAX_NOTE_QUOTE_LENGTH = 2000;
export const MAX_NOTE_ANSWER_LENGTH = 1000;

function collectMindmapNodeIds(mindmap: MindElixirData): Set<string> {
  const ids = new Set<string>();
  const walk = (node?: MindElixirData['nodeData']) => {
    if (!node) {
      return;
    }
    if (typeof node.id === 'string' && node.id) {
      ids.add(node.id);
    }
    if (Array.isArray(node.children)) {
      for (const child of node.children) {
        walk(child);
      }
    }
  };
  walk(mindmap.nodeData);
  return ids;
}

export function updateBookMindmap(
  bookId: string,
  mindmap: MindElixirData,
): void {
  const target = snapshotCache.books.find((book) => book.id === bookId);
  if (!target) {
    return;
  }
  const validNodeIds = collectMindmapNodeIds(mindmap);
  const now = new Date().toISOString();
  updateSnapshot({
    ...snapshotCache,
    books: snapshotCache.books.map((book) =>
      book.id === bookId
        ? {
            ...book,
            mindmap: cloneMindmap(mindmap),
            notes: book.notes.map((note) => {
              const filtered = note.mindmapNodeIds.filter((id) =>
                validNodeIds.has(id),
              );
              return filtered.length === note.mindmapNodeIds.length
                ? note
                : { ...note, mindmapNodeIds: filtered };
            }),
            updatedAt: now,
          }
        : book,
    ),
  });
}

export interface MoveBookNoteOptions {
  targetNoteId?: string;
  position?: 'before' | 'after';
}

export function moveBookNoteToHeading(
  bookId: string,
  noteId: string,
  targetHeadingId: string,
  options?: MoveBookNoteOptions,
): boolean {
  const target = snapshotCache.books.find((book) => book.id === bookId);
  if (!target) {
    return false;
  }
  const fromIndex = target.notes.findIndex((item) => item.id === noteId);
  if (fromIndex === -1) {
    return false;
  }
  const existing = target.notes[fromIndex];
  const folder = target.folders.find((item) => item.id === existing.folderId);
  if (!folder) {
    return false;
  }
  if (
    targetHeadingId !== '' &&
    !folder.headings.some((heading) => heading.id === targetHeadingId)
  ) {
    return false;
  }
  const normalizedHeadingId = targetHeadingId;

  const remaining = target.notes.filter((item) => item.id !== noteId);
  const movedNote: BookNote =
    existing.headingId === normalizedHeadingId
      ? existing
      : { ...existing, headingId: normalizedHeadingId };

  let insertIndex = remaining.length;
  if (options?.targetNoteId && options.targetNoteId !== noteId) {
    const anchorIndex = remaining.findIndex(
      (item) => item.id === options.targetNoteId,
    );
    if (anchorIndex !== -1) {
      insertIndex =
        options.position === 'before' ? anchorIndex : anchorIndex + 1;
    }
  }

  const nextNotes = [
    ...remaining.slice(0, insertIndex),
    movedNote,
    ...remaining.slice(insertIndex),
  ];

  const isSameOrder =
    existing.headingId === normalizedHeadingId &&
    nextNotes.every((item, idx) => item.id === target.notes[idx]?.id);
  if (isSameOrder) {
    return false;
  }

  const now = new Date().toISOString();
  updateSnapshot({
    ...snapshotCache,
    books: snapshotCache.books.map((book) =>
      book.id === bookId
        ? {
            ...book,
            notes: nextNotes,
            updatedAt: now,
          }
        : book,
    ),
  });
  return true;
}

export function syncBookNotes(bookId: string, notes: BookNote[]): void {
  const target = snapshotCache.books.find((book) => book.id === bookId);
  if (!target) {
    return;
  }
  const nextNotes = notes.map((note) => ({
    ...note,
    mindmapNodeIds: [...note.mindmapNodeIds],
  }));
  updateSnapshot({
    ...snapshotCache,
    books: snapshotCache.books.map((book) =>
      book.id === bookId
        ? {
            ...book,
            notes: nextNotes,
          }
        : book,
    ),
  });
}

export function removeBookFromShelf(bookId: string): void {
  const exists = snapshotCache.books.some((book) => book.id === bookId);
  if (!exists) {
    return;
  }
  updateSnapshot({
    ...snapshotCache,
    books: snapshotCache.books.filter((book) => book.id !== bookId),
  });
}

export function syncBookFolderContent(
  bookId: string,
  folderId: string,
  payload: {
    folder: BookFolder;
    headings: FolderHeading[];
    notes: BookNote[];
  },
): void {
  const target = snapshotCache.books.find((book) => book.id === bookId);
  if (!target) {
    return;
  }

  const nextHeadings = payload.headings.map((heading) => ({ ...heading }));
  const nextFolderNotes = payload.notes.map((note) => ({
    ...note,
    mindmapNodeIds: [...note.mindmapNodeIds],
  }));

  const hasFolder = target.folders.some((item) => item.id === folderId);
  const nextFolders = hasFolder
    ? target.folders.map((item) =>
        item.id === folderId
          ? {
              ...item,
              name: payload.folder.name,
              noteCount: nextFolderNotes.length,
              headings: nextHeadings,
            }
          : item,
      )
    : [
        ...target.folders,
        {
          ...payload.folder,
          headings: nextHeadings,
          noteCount: nextFolderNotes.length,
        },
      ];

  const otherNotes = target.notes.filter((note) => note.folderId !== folderId);

  updateSnapshot({
    ...snapshotCache,
    books: snapshotCache.books.map((book) =>
      book.id === bookId
        ? {
            ...book,
            folders: nextFolders,
            notes: [...otherNotes, ...nextFolderNotes],
          }
        : book,
    ),
  });
}

export function upsertFolderHeading(
  bookId: string,
  folderId: string,
  heading: FolderHeading,
): void {
  const target = snapshotCache.books.find((book) => book.id === bookId);
  if (!target) {
    return;
  }
  updateSnapshot({
    ...snapshotCache,
    books: snapshotCache.books.map((book) =>
      book.id === bookId
        ? {
            ...book,
            folders: book.folders.map((folder) => {
              if (folder.id !== folderId) {
                return folder;
              }
              const exists = folder.headings.some((h) => h.id === heading.id);
              const nextHeadings = exists
                ? folder.headings.map((h) =>
                    h.id === heading.id ? { ...heading } : h,
                  )
                : [...folder.headings, { ...heading }];
              return { ...folder, headings: nextHeadings };
            }),
          }
        : book,
    ),
  });
}

export function removeFolderHeading(
  bookId: string,
  folderId: string,
  headingId: string,
): void {
  const target = snapshotCache.books.find((book) => book.id === bookId);
  const folder = target?.folders.find((item) => item.id === folderId);
  const heading = folder?.headings.find((item) => item.id === headingId);
  if (!target || !folder || !heading) {
    return;
  }
  const childH2Ids =
    heading.level === 1
      ? folder.headings
          .filter((item) => item.parentId === headingId)
          .map((item) => item.id)
      : [];
  const removeSet = new Set([headingId, ...childH2Ids]);
  const fallbackHeadingId = heading.level === 2 ? (heading.parentId ?? '') : '';

  updateSnapshot({
    ...snapshotCache,
    books: snapshotCache.books.map((book) =>
      book.id === bookId
        ? {
            ...book,
            folders: book.folders.map((item) =>
              item.id === folderId
                ? {
                    ...item,
                    headings: item.headings.filter(
                      (h) => !removeSet.has(h.id),
                    ),
                  }
                : item,
            ),
            notes: book.notes.map((note) =>
              note.folderId === folderId && removeSet.has(note.headingId)
                ? { ...note, headingId: fallbackHeadingId }
                : note,
            ),
          }
        : book,
    ),
  });
}

export function upsertBookNote(bookId: string, note: BookNote): void {
  const target = snapshotCache.books.find((book) => book.id === bookId);
  if (!target) {
    return;
  }
  const existing = target.notes.find((item) => item.id === note.id);
  const nextNote: BookNote = {
    ...note,
    mindmapNodeIds: [...note.mindmapNodeIds],
  };
  const groupChanged =
    Boolean(existing) &&
    (existing!.folderId !== note.folderId ||
      existing!.headingId !== note.headingId);
  const nextNotes = !existing
    ? [...target.notes, nextNote]
    : groupChanged
      ? [...target.notes.filter((item) => item.id !== note.id), nextNote]
      : target.notes.map((item) => (item.id === note.id ? nextNote : item));

  const nextFolders = target.folders.map((folder) => {
    if (!existing && folder.id === note.folderId) {
      return {
        ...folder,
        noteCount: (folder.noteCount ?? 0) + 1,
      };
    }
    if (existing && existing.folderId !== note.folderId) {
      if (folder.id === existing.folderId) {
        return {
          ...folder,
          noteCount: Math.max(0, (folder.noteCount ?? 1) - 1),
        };
      }
      if (folder.id === note.folderId) {
        return {
          ...folder,
          noteCount: (folder.noteCount ?? 0) + 1,
        };
      }
    }
    return folder;
  });

  updateSnapshot({
    ...snapshotCache,
    books: snapshotCache.books.map((book) =>
      book.id === bookId
        ? {
            ...book,
            folders: nextFolders,
            notes: nextNotes,
            fragmentCount:
              !existing && book.fragmentCount !== undefined
                ? book.fragmentCount + 1
                : book.fragmentCount,
          }
        : book,
    ),
  });
}

export function removeBookNote(bookId: string, noteId: string): void {
  const target = snapshotCache.books.find((book) => book.id === bookId);
  if (!target) {
    return;
  }
  const existing = target.notes.find((item) => item.id === noteId);
  if (!existing) {
    return;
  }
  updateSnapshot({
    ...snapshotCache,
    books: snapshotCache.books.map((book) =>
      book.id === bookId
        ? {
            ...book,
            folders: book.folders.map((folder) =>
              folder.id === existing.folderId
                ? {
                    ...folder,
                    noteCount: Math.max(0, (folder.noteCount ?? 1) - 1),
                  }
                : folder,
            ),
            notes: book.notes.filter((item) => item.id !== noteId),
            fragmentCount:
              book.fragmentCount !== undefined
                ? Math.max(0, book.fragmentCount - 1)
                : book.fragmentCount,
          }
        : book,
    ),
  });
}
