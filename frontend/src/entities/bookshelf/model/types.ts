import type { MindElixirData } from 'mind-elixir';

export type BookStatus = 'reading' | 'completed';

export type BookStatusFilter = 'all' | BookStatus;

export type BookCoverTone = 'ocean' | 'slate' | 'indigo' | 'amber' | 'teal';

export type ShelfTagTone =
  | 'ocean'
  | 'emerald'
  | 'amber'
  | 'rose'
  | 'cyan'
  | 'indigo';

export interface ShelfTag {
  id: string;
  name: string;
  tone: ShelfTagTone;
  bookCount?: number;
  createdAt: string;
}

export interface BookConcept {
  id: string;
  name: string;
  description: string;
}

export interface BookConceptInput {
  name: string;
  description: string;
}

export type NoteType =
  | 'quote'
  | 'story'
  | 'association'
  | 'question'
  | 'insight'
  | 'emotion'
  | 'action';

export type EmotionMood = 'joy' | 'anger' | 'sadness' | 'delight';

export type NoteSource = 'manual' | 'weread_sync';

export interface FolderHeading {
  id: string;
  level: 1 | 2;
  parentId: string | null;
  title: string;
}

export interface BookFolder {
  id: string;
  name: string;
  headings: FolderHeading[];
}

export interface BookNote {
  id: string;
  folderId: string;
  headingId: string;
  type: NoteType;
  content: string;
  location: string;
  source: NoteSource;
  sourceQuote?: string;
  sourceUrl?: string;
  conceptId: string;
  mindmapNodeIds: string[];
  starred?: boolean;
  answer?: string;
  resolved?: boolean;
  done?: boolean;
  emotionMood?: EmotionMood;
  synced: boolean;
  createdAt: string;
}

export interface CreateBookNoteInput {
  folderId: string;
  headingId?: string;
  type: NoteType;
  content: string;
  sourceQuote?: string;
  answer?: string;
  emotionMood?: EmotionMood;
  location?: string;
  conceptId?: string;
  mindmapNodeIds?: string[];
}

export interface UpdateBookNoteInput {
  folderId: string;
  headingId: string;
  type: NoteType;
  content: string;
  sourceQuote?: string;
  answer?: string;
  emotionMood?: EmotionMood;
  location: string;
  conceptId: string;
  mindmapNodeIds: string[];
}

export interface ShelfBook {
  id: string;
  wereadBookId: string;
  title: string;
  author: string;
  cover?: string;
  coverTone: BookCoverTone;
  genre?: string;
  progress: number;
  wereadUrl: string;
  status: BookStatus;
  readingGoal: string;
  initialConcepts: BookConcept[];
  folders: BookFolder[];
  notes: BookNote[];
  mindmap?: MindElixirData;
  tagIds: string[];
  fragmentCount?: number;
  addedAt: string;
  updatedAt: string;
}

export interface WeReadCatalogBook {
  wereadBookId: string;
  title: string;
  author: string;
  cover?: string;
  coverTone: BookCoverTone;
  genre?: string;
  progress: number;
  finishReading?: boolean;
  lastReadAt?: string;
  wereadUrl: string;
  inShelf?: boolean;
}

export interface FetchWeReadBooksParams {
  keyword?: string;
  refresh?: boolean;
  signal?: AbortSignal;
}

export interface CreateShelfBookParams {
  sourceBookId: string;
  readingGoal: string;
  signal?: AbortSignal;
}

export interface FetchShelfBooksParams {
  status?: BookStatusFilter;
  tagIds?: readonly string[];
  keyword?: string;
  signal?: AbortSignal;
}

export interface ShelfBooksListResult {
  counts: {
    all: number;
    reading: number;
    completed: number;
  };
  items: ShelfBook[];
}

export const MAX_READING_GOAL_LENGTH = 500;
export const MAX_READING_BOOKS = 3;
export const MAX_SHELF_TAGS = 7;
export const MAX_TAG_NAME_LENGTH = 24;
export const MAX_BOOK_CONCEPTS = 50;
export const MAX_CONCEPT_NAME_LENGTH = 30;
export const MAX_CONCEPT_DESCRIPTION_LENGTH = 300;

export const BOOKSHELF_ERROR_CODES = {
  WEREAD_UNBOUND: 'READING_WEREAD_UNBOUND',
  WEREAD_KEY_INVALID: 'READING_WEREAD_KEY_INVALID',
  BOOK_NOT_FOUND: 'READING_BOOK_NOT_FOUND',
  CONCEPT_NOT_FOUND: 'READING_CONCEPT_NOT_FOUND',
  CONCEPT_ALREADY_EXISTS: 'READING_CONCEPT_ALREADY_EXISTS',
  CONCEPTS_LIMIT_EXCEEDED: 'READING_CONCEPTS_LIMIT_EXCEEDED',
  MINDMAP_VERSION_CONFLICT: 'READING_MINDMAP_VERSION_CONFLICT',
  NOTES_SYNC_IN_PROGRESS: 'READING_NOTES_SYNC_IN_PROGRESS',
} as const;

export interface BookshelfSnapshot {
  books: ShelfBook[];
  tags: ShelfTag[];
}
