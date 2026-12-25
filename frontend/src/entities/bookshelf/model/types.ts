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
  initialConcepts: string[];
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
  initialConcepts?: string[];
}
