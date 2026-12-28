import {
  ApiError,
  apiClient,
  isRecord,
  isSafeHttpUrl,
  isValidIsoTimestamp,
  readTrimmedString,
} from '@/shared/api';
import type {
  ReadingProgressItem,
  ReadingProgressSnapshot,
} from '../model/types';

const READING_PROGRESS_ENDPOINT = '/api/reading/progress';
const INVALID_RESPONSE_CODE = 'READING_PROGRESS_INVALID_RESPONSE';

function parseProgressItem(raw: unknown): ReadingProgressItem | null {
  if (!isRecord(raw)) {
    return null;
  }

  const bookId = readTrimmedString(raw.bookId);
  const sourceBookId = readTrimmedString(raw.sourceBookId);
  const title = readTrimmedString(raw.title);
  const lastReadAt = readTrimmedString(raw.lastReadAt);
  const url = readTrimmedString(raw.url);
  const progress =
    typeof raw.progress === 'number' &&
    Number.isFinite(raw.progress) &&
    raw.progress >= 0 &&
    raw.progress <= 100
      ? Math.round(raw.progress)
      : null;

  if (
    !bookId ||
    !sourceBookId ||
    !title ||
    progress === null ||
    !isSafeHttpUrl(url)
  ) {
    return null;
  }

  if (lastReadAt && !isValidIsoTimestamp(lastReadAt)) {
    return null;
  }

  const item: ReadingProgressItem = {
    bookId,
    sourceBookId,
    title,
    progress,
    url,
  };

  if (lastReadAt) {
    item.lastReadAt = lastReadAt;
  }

  const author = readTrimmedString(raw.author);
  if (author) {
    item.author = author;
  }

  return item;
}

function parseSnapshotPayload(raw: unknown): ReadingProgressSnapshot {
  if (!isRecord(raw) || !Array.isArray(raw.items)) {
    throw new ApiError(
      '服务端返回的阅读进度格式无效',
      502,
      INVALID_RESPONSE_CODE,
    );
  }

  const updatedAt = readTrimmedString(raw.updatedAt);
  if (updatedAt && !isValidIsoTimestamp(updatedAt)) {
    throw new ApiError(
      '服务端返回的阅读进度更新时间无效',
      502,
      INVALID_RESPONSE_CODE,
    );
  }

  const items: ReadingProgressItem[] = [];
  const seenBookIds = new Set<string>();
  for (const candidate of raw.items) {
    const parsed = parseProgressItem(candidate);
    if (parsed && !seenBookIds.has(parsed.bookId)) {
      seenBookIds.add(parsed.bookId);
      items.push(parsed);
    }
  }

  const snapshot: ReadingProgressSnapshot = { items };
  if (updatedAt) {
    snapshot.updatedAt = updatedAt;
  }
  return snapshot;
}

export async function fetchReadingProgress(
  signal?: AbortSignal,
): Promise<ReadingProgressSnapshot> {
  const data = await apiClient.get<unknown>(READING_PROGRESS_ENDPOINT, {
    signal,
  });
  return parseSnapshotPayload(data);
}
