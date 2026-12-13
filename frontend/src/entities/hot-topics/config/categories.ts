import type { HotTopicCategoryConfig } from '../model/types';

export const HOT_TOPIC_CATEGORIES: readonly HotTopicCategoryConfig[] = [
  { id: 'general', label: '综合' },
  { id: 'tech', label: '科技' },
  { id: 'dev', label: '开发' },
] as const;

export const DEFAULT_HOT_TOPIC_CATEGORY_ID = HOT_TOPIC_CATEGORIES[0].id;
