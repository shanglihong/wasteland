import { ApiError, apiClient } from '@/shared/api';
import {
  READING_RANK_CATEGORIES,
  isReadingRankCategoryId,
  isReadingRankSignalType,
} from '../config/categories';
import type {
  ReadingRankCategoryConfig,
  ReadingRankItem,
  ReadingRankSignal,
  ReadingRankSnapshot,
} from '../model/types';

const READING_RANKS_ENDPOINT = '/api/reading/ranks';
const INVALID_RESPONSE_CODE = 'READING_RANK_INVALID_RESPONSE';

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

function parseCategories(raw: unknown): readonly ReadingRankCategoryConfig[] {
  if (!Array.isArray(raw)) {
    return READING_RANK_CATEGORIES;
  }

  const parsed: ReadingRankCategoryConfig[] = [];
  const seen = new Set<string>();

  for (const entry of raw) {
    if (!isRecord(entry)) {
      continue;
    }
    const id = entry.id;
    const label = readTrimmedString(entry.label);
    if (!isReadingRankCategoryId(id) || !label || seen.has(id)) {
      continue;
    }
    seen.add(id);
    parsed.push({ id, label });
  }

  return parsed.length > 0 ? parsed : READING_RANK_CATEGORIES;
}

function parseSignal(raw: unknown): ReadingRankSignal | undefined {
  if (!isRecord(raw)) {
    return undefined;
  }
  const type = raw.type;
  const label = readTrimmedString(raw.label);
  if (!isReadingRankSignalType(type) || !label) {
    return undefined;
  }
  return { type, label };
}

function parseRankItem(raw: unknown): ReadingRankItem | null {
  if (!isRecord(raw)) {
    return null;
  }

  const id = readTrimmedString(raw.id);
  const bookId = readTrimmedString(raw.bookId);
  const categoryId = raw.categoryId;
  const rank =
    typeof raw.rank === 'number' && Number.isInteger(raw.rank) && raw.rank > 0
      ? raw.rank
      : 0;
  const title = readTrimmedString(raw.title);
  const author = readTrimmedString(raw.author);
  const url = readTrimmedString(raw.url);

  if (
    !id ||
    !bookId ||
    !isReadingRankCategoryId(categoryId) ||
    rank === 0 ||
    !title ||
    !author ||
    !isSafeHttpUrl(url)
  ) {
    return null;
  }

  const item: ReadingRankItem = {
    id,
    bookId,
    categoryId,
    rank,
    title,
    author,
    url,
  };

  const cover = readTrimmedString(raw.cover);
  if (cover && isSafeHttpUrl(cover)) {
    item.cover = cover;
  }

  const genre = readTrimmedString(raw.genre);
  if (genre) {
    item.genre = genre;
  }

  const ratingLabel = readTrimmedString(raw.ratingLabel);
  if (ratingLabel) {
    item.ratingLabel = ratingLabel;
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

function parseSnapshotPayload(raw: unknown): ReadingRankSnapshot {
  if (!isRecord(raw)) {
    throw new ApiError(
      '服务端返回的阅读榜单格式无效',
      502,
      INVALID_RESPONSE_CODE,
    );
  }

  const updatedAt = readTrimmedString(raw.updatedAt);
  if (!updatedAt || !Array.isArray(raw.items)) {
    throw new ApiError(
      '服务端返回的阅读榜单数据不完整',
      502,
      INVALID_RESPONSE_CODE,
    );
  }

  const categories = parseCategories(raw.categories);
  const items: ReadingRankItem[] = [];
  for (const candidate of raw.items) {
    const parsed = parseRankItem(candidate);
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

export async function fetchReadingRanks(
  signal?: AbortSignal,
): Promise<ReadingRankSnapshot> {
  const data = await apiClient.get<unknown>(READING_RANKS_ENDPOINT, { signal });
  return parseSnapshotPayload(data);
}
