import { ApiError, apiClient } from '@/shared/api';
import {
  HOT_TOPIC_CATEGORIES,
  isHotTopicCategoryId,
  isHotTopicSignalType,
} from '../config/categories';
import type {
  HotTopicCategoryConfig,
  HotTopicItem,
  HotTopicSignal,
  HotTopicSnapshot,
} from '../model/types';

const HOT_TOPICS_ENDPOINT = '/api/hot-topics';
const INVALID_RESPONSE_CODE = 'HOT_TOPIC_INVALID_RESPONSE';

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value);
}

function readTrimmedString(value: unknown): string {
  return typeof value === 'string' ? value.trim() : '';
}

function isSafeHttpUrl(raw: string): boolean {
  try {
    const parsed = new URL(raw);
    return parsed.protocol === 'http:' || parsed.protocol === 'https:';
  } catch {
    return false;
  }
}

function parseCategories(raw: unknown): readonly HotTopicCategoryConfig[] {
  if (!Array.isArray(raw)) {
    return HOT_TOPIC_CATEGORIES;
  }

  const parsed: HotTopicCategoryConfig[] = [];
  const seen = new Set<string>();

  for (const entry of raw) {
    if (!isRecord(entry)) {
      continue;
    }
    const id = entry.id;
    const label = readTrimmedString(entry.label);
    if (!isHotTopicCategoryId(id) || !label || seen.has(id)) {
      continue;
    }
    seen.add(id);
    parsed.push({ id, label });
  }

  return parsed.length > 0 ? parsed : HOT_TOPIC_CATEGORIES;
}

function parseSignal(raw: unknown): HotTopicSignal | undefined {
  if (!isRecord(raw)) {
    return undefined;
  }
  const type = raw.type;
  const label = readTrimmedString(raw.label);
  if (!isHotTopicSignalType(type) || !label) {
    return undefined;
  }
  return { type, label };
}

function parseTopicItem(raw: unknown): HotTopicItem | null {
  if (!isRecord(raw)) {
    return null;
  }

  const id = readTrimmedString(raw.id);
  const categoryId = raw.categoryId;
  const rank =
    typeof raw.rank === 'number' && Number.isInteger(raw.rank) && raw.rank > 0
      ? raw.rank
      : 0;
  const title = readTrimmedString(raw.title);
  const source = readTrimmedString(raw.source);
  const url = readTrimmedString(raw.url);

  if (
    !id ||
    !isHotTopicCategoryId(categoryId) ||
    rank === 0 ||
    !title ||
    !source ||
    !isSafeHttpUrl(url)
  ) {
    return null;
  }

  const item: HotTopicItem = {
    id,
    categoryId,
    rank,
    title,
    source,
    url,
  };

  const heatLabel = readTrimmedString(raw.heatLabel);
  if (heatLabel) {
    item.heatLabel = heatLabel;
  }

  const publishedAt = readTrimmedString(raw.publishedAt);
  if (publishedAt) {
    item.publishedAt = publishedAt;
  }

  const summary = readTrimmedString(raw.summary);
  if (summary) {
    item.summary = summary;
  }

  const signal = parseSignal(raw.signal);
  if (signal) {
    item.signal = signal;
  }

  return item;
}

function parseSnapshotPayload(raw: unknown): HotTopicSnapshot {
  if (!isRecord(raw)) {
    throw new ApiError(
      '服务端返回的热点榜单格式无效',
      502,
      INVALID_RESPONSE_CODE,
    );
  }

  const updatedAt = readTrimmedString(raw.updatedAt);
  if (!updatedAt || !Array.isArray(raw.items)) {
    throw new ApiError(
      '服务端返回的热点榜单数据不完整',
      502,
      INVALID_RESPONSE_CODE,
    );
  }

  const categories = parseCategories(raw.categories);
  const items: HotTopicItem[] = [];
  for (const candidate of raw.items) {
    const parsed = parseTopicItem(candidate);
    if (parsed) {
      items.push(parsed);
    }
  }

  return {
    updatedAt,
    categories,
    items,
  };
}

export async function fetchHotTopics(
  signal?: AbortSignal,
): Promise<HotTopicSnapshot> {
  const data = await apiClient.get<unknown>(HOT_TOPICS_ENDPOINT, { signal });
  return parseSnapshotPayload(data);
}
