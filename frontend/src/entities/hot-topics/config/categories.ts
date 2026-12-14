import type {
  HotTopicCategoryConfig,
  HotTopicCategoryId,
  HotTopicSignalType,
} from '../model/types';

export const HOT_TOPIC_CATEGORIES: readonly HotTopicCategoryConfig[] = [
  { id: 'news', label: '新闻' },
  { id: 'tech', label: '科技' },
  { id: 'dev', label: '开发' },
] as const;

export const DEFAULT_HOT_TOPIC_CATEGORY_ID = HOT_TOPIC_CATEGORIES[0].id;

export function isHotTopicCategoryId(
  value: unknown,
): value is HotTopicCategoryId {
  return value === 'news' || value === 'tech' || value === 'dev';
}

export function isHotTopicSignalType(
  value: unknown,
): value is HotTopicSignalType {
  return value === 'hot' || value === 'rising' || value === 'new';
}
