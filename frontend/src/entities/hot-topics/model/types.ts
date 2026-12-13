export type HotTopicCategoryId = 'general' | 'tech' | 'dev';

export type HotTopicSignalType = 'hot' | 'rising' | 'new';

export interface HotTopicCategoryConfig {
  id: HotTopicCategoryId;
  label: string;
}

export interface HotTopicItem {
  id: string;
  categoryId: HotTopicCategoryId;
  rank: number;
  title: string;
  source: string;
  heatLabel: string;
  timeLabel: string;
  summary: string;
  signal?: {
    type: HotTopicSignalType;
    label: string;
  };
  url: string;
}

export interface HotTopicBatch {
  updatedAtLabel: string;
  items: readonly HotTopicItem[];
}
