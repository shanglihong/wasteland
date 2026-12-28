import {
  ApiError,
  apiClient,
  isRecord,
  isValidIsoTimestamp,
  readTrimmedString,
} from '@/shared/api';
import { deriveShelfTagTone } from '../lib/coverTone';
import type { ShelfTag } from '../model/types';

const SHELF_TAGS_ENDPOINT = '/api/reading/shelf/tags';
const INVALID_RESPONSE_CODE = 'READING_SHELF_TAG_INVALID_RESPONSE';

function parseShelfTagPayload(raw: unknown): ShelfTag {
  if (!isRecord(raw)) {
    throw new ApiError(
      '服务端返回的书架标签格式无效',
      502,
      INVALID_RESPONSE_CODE,
    );
  }

  const tagId = readTrimmedString(raw.tagId);
  const name = readTrimmedString(raw.name);
  const createdAt = readTrimmedString(raw.createdAt);
  const bookCount =
    typeof raw.bookCount === 'number' &&
    Number.isFinite(raw.bookCount) &&
    raw.bookCount >= 0
      ? Math.floor(raw.bookCount)
      : 0;

  if (!tagId || !name || !isValidIsoTimestamp(createdAt)) {
    throw new ApiError(
      '服务端返回的书架标签字段不完整',
      502,
      INVALID_RESPONSE_CODE,
    );
  }

  return {
    id: tagId,
    name,
    tone: deriveShelfTagTone(tagId),
    bookCount,
    createdAt,
  };
}

export async function fetchShelfTags(signal?: AbortSignal): Promise<ShelfTag[]> {
  const data = await apiClient.get<unknown>(SHELF_TAGS_ENDPOINT, { signal });
  if (!isRecord(data) || !Array.isArray(data.items)) {
    throw new ApiError(
      '服务端返回的书架标签列表格式无效',
      502,
      INVALID_RESPONSE_CODE,
    );
  }

  const tags: ShelfTag[] = [];
  const seenIds = new Set<string>();
  for (const candidate of data.items) {
    const parsed = parseShelfTagPayload(candidate);
    if (!seenIds.has(parsed.id)) {
      seenIds.add(parsed.id);
      tags.push(parsed);
    }
  }
  return tags;
}

export async function createShelfTagApi(
  name: string,
  signal?: AbortSignal,
): Promise<ShelfTag> {
  const data = await apiClient.post<unknown>(
    SHELF_TAGS_ENDPOINT,
    { name: name.trim() },
    { signal },
  );
  return parseShelfTagPayload(data);
}

export async function renameShelfTagApi(
  tagId: string,
  name: string,
  signal?: AbortSignal,
): Promise<ShelfTag> {
  const data = await apiClient.patch<unknown>(
    `${SHELF_TAGS_ENDPOINT}/${encodeURIComponent(tagId)}`,
    { name: name.trim() },
    { signal },
  );
  return parseShelfTagPayload(data);
}

export async function deleteShelfTagApi(
  tagId: string,
  signal?: AbortSignal,
): Promise<string> {
  const data = await apiClient.delete<unknown>(
    `${SHELF_TAGS_ENDPOINT}/${encodeURIComponent(tagId)}`,
    { signal },
  );
  if (!isRecord(data)) {
    return tagId;
  }
  return readTrimmedString(data.tagId) || tagId;
}
