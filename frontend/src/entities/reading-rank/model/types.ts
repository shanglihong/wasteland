export type ReadingRankCategoryId = 'rising' | 'hot-search' | 'new-books';

export type RankSignalType = 'rising' | 'new' | 'hot';

export interface ReadingRankCategoryConfig {
  id: ReadingRankCategoryId;
  label: string;
}

export interface ReadingRankSignal {
  type: RankSignalType;
  label: string;
}

export interface ReadingRankItem {
  id: string;
  bookId: string;
  categoryId: ReadingRankCategoryId;
  rank: number;
  title: string;
  author: string;
  cover?: string;
  genre?: string;
  ratingLabel?: string;
  summary?: string;
  signal?: ReadingRankSignal;
  url: string;
}

export interface ReadingRankSnapshot {
  updatedAt: string;
  categories: readonly ReadingRankCategoryConfig[];
  items: readonly ReadingRankItem[];
}
