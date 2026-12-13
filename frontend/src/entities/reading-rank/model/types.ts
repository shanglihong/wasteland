export type ReadingRankCategoryId = 'rising' | 'hot-search' | 'new-books';

export type RankSignalType = 'new' | 'rising' | 'hot';

export interface ReadingRankCategoryConfig {
  id: ReadingRankCategoryId;
  label: string;
}

export interface ReadingRankItem {
  id: string;
  categoryId: ReadingRankCategoryId;
  rank: number;
  title: string;
  author: string;
  genre: string;
  ratingLabel: string;
  summary: string;
  signal?: {
    type: RankSignalType;
    label: string;
  };
  url: string;
}

export interface ReadingRankBatch {
  updatedAtLabel: string;
  items: readonly ReadingRankItem[];
}
