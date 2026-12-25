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

export interface BookFolder {
  id: string;
  name: string;
  fragmentCount: number;
  latestPreview?: string;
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
  mindmap?: MindElixirData;
  tagIds: string[];
  fragmentCount: number;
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
