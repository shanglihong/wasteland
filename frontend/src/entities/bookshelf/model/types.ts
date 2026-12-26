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
  addedAt: string;
  updatedAt: string;
}

export interface WeReadCatalogBook {
  wereadBookId: string;
  title: string;
  author: string;
  cover?: string;
  coverTone: BookCoverTone;
  genre: string;
  progress: number;
  wereadUrl: string;
}

export interface BookshelfSnapshot {
  books: ShelfBook[];
  tags: ShelfTag[];
}

export interface AddShelfBookInput {
  catalogBook: WeReadCatalogBook;
  readingGoal: string;
  tagIds?: string[];
  initialConcepts?: BookConcept[];
}
