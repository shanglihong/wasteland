export type HotTopicCategoryId = 'news' | 'tech' | 'dev';

export type HotTopicSignalType = 'hot' | 'rising' | 'new';

export interface HotTopicCategoryConfig {
  id: HotTopicCategoryId;
  label: string;
}

export interface HotTopicSignal {
  type: HotTopicSignalType;
  label: string;
}

export interface HotTopicItem {
  id: string;
  categoryId: HotTopicCategoryId;
  rank: number;
  title: string;
  source: string;
  heatLabel?: string;
  publishedAt?: string;
  summary?: string;
  signal?: HotTopicSignal;
  url: string;
}

export interface HotTopicSnapshot {
  updatedAt: string;
  categories: readonly HotTopicCategoryConfig[];
  items: readonly HotTopicItem[];
}
