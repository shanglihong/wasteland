import {
  ApiError,
  apiClient,
  isRecord,
  isSafeHttpUrl,
  isValidIsoTimestamp,
  readTrimmedString,
} from '@/shared/api';
import { deriveBookCoverTone } from '../lib/coverTone';
import { parseBookConceptPayload } from './bookConceptsApi';
import type {
  BookConcept,
  BookStatus,
  CreateShelfBookParams,
  FetchShelfBooksParams,
  ShelfBook,
  ShelfBooksListResult,
} from '../model/types';

const SHELF_BOOKS_ENDPOINT = '/api/reading/shelf/books';
const INVALID_RESPONSE_CODE = 'READING_SHELF_BOOK_INVALID_RESPONSE';

function parseShelfStatus(raw: unknown): BookStatus | null {
  if (raw === 'reading') {
    return 'reading';
  }
  if (raw === 'finished') {
    return 'completed';
  }
  return null;
}

function parseTagIds(raw: unknown): string[] {
  if (!Array.isArray(raw)) {
    return [];
  }
  const ids: string[] = [];
  const seen = new Set<string>();
  for (const item of raw) {
    if (!isRecord(item)) {
      continue;
    }
    const tagId = readTrimmedString(item.tagId);
    if (tagId && !seen.has(tagId)) {
      seen.add(tagId);
      ids.push(tagId);
    }
  }
  return ids;
}

function parseShelfBookPayload(raw: unknown): ShelfBook {
  if (!isRecord(raw)) {
    throw new ApiError(
      '服务端返回的书架书籍格式无效',
      502,
      INVALID_RESPONSE_CODE,
    );
  }

  const bookId = readTrimmedString(raw.bookId);
  const sourceBookId = readTrimmedString(raw.sourceBookId);
  const title = readTrimmedString(raw.title);
  const author = readTrimmedString(raw.author) || '佚名';
  const url = readTrimmedString(raw.url);
  const readingGoal = readTrimmedString(raw.readingGoal);
  const status = parseShelfStatus(raw.shelfStatus);
  const createdAt = readTrimmedString(raw.createdAt);
  const updatedAt = readTrimmedString(raw.updatedAt);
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
    !isSafeHttpUrl(url) ||
    !status ||
    progress === null ||
    !isValidIsoTimestamp(createdAt) ||
    !isValidIsoTimestamp(updatedAt)
  ) {
    throw new ApiError(
      '服务端返回的书架书籍字段不完整',
      502,
      INVALID_RESPONSE_CODE,
    );
  }

  const fragmentCount = parseNonNegativeInt(raw.fragmentCount) ?? 0;

  const book: ShelfBook = {
    id: bookId,
    wereadBookId: sourceBookId,
    title,
    author,
    coverTone: deriveBookCoverTone(sourceBookId),
    progress,
    wereadUrl: url,
    status,
    readingGoal,
    initialConcepts: [],
    folders: [],
    notes: [],
    tagIds: parseTagIds(raw.tags),
    fragmentCount,
    addedAt: createdAt,
    updatedAt,
  };

  const cover = readTrimmedString(raw.cover);
  if (cover && isSafeHttpUrl(cover)) {
    book.cover = cover;
  }

  const genre = readTrimmedString(raw.genre);
  if (genre) {
    book.genre = genre;
  }

  return book;
}

function parseNonNegativeInt(raw: unknown): number | null {
  if (typeof raw !== 'number' || !Number.isFinite(raw) || raw < 0) {
    return null;
  }
  return Math.floor(raw);
}

function buildShelfBooksUrl(params: FetchShelfBooksParams): string {
  const search = new URLSearchParams();
  if (params.status === 'reading') {
    search.set('status', 'reading');
  } else if (params.status === 'completed') {
    search.set('status', 'finished');
  }

  if (params.tagIds && params.tagIds.length > 0) {
    const cleaned = Array.from(
      new Set(params.tagIds.map((id) => id.trim()).filter(Boolean)),
    );
    if (cleaned.length > 0) {
      search.set('tagIds', cleaned.join(','));
    }
  }

  const trimmedKeyword = params.keyword?.trim();
  if (trimmedKeyword) {
    search.set('keyword', trimmedKeyword);
  }

  const query = search.toString();
  return query ? `${SHELF_BOOKS_ENDPOINT}?${query}` : SHELF_BOOKS_ENDPOINT;
}

export async function fetchShelfBooks(
  params: FetchShelfBooksParams = {},
): Promise<ShelfBooksListResult> {
  const url = buildShelfBooksUrl(params);
  const data = await apiClient.get<unknown>(url, { signal: params.signal });
  if (!isRecord(data) || !isRecord(data.counts) || !Array.isArray(data.items)) {
    throw new ApiError(
      '服务端返回的书架列表格式无效',
      502,
      INVALID_RESPONSE_CODE,
    );
  }

  const all = parseNonNegativeInt(data.counts.all);
  const reading = parseNonNegativeInt(data.counts.reading);
  const finished = parseNonNegativeInt(data.counts.finished);
  if (all === null || reading === null || finished === null) {
    throw new ApiError(
      '服务端返回的书架统计格式无效',
      502,
      INVALID_RESPONSE_CODE,
    );
  }

  const items: ShelfBook[] = [];
  const seenIds = new Set<string>();
  for (const candidate of data.items) {
    const parsed = parseShelfBookPayload(candidate);
    if (!seenIds.has(parsed.id)) {
      seenIds.add(parsed.id);
      items.push(parsed);
    }
  }

  return {
    counts: {
      all,
      reading,
      completed: finished,
    },
    items,
  };
}

export async function createShelfBook(
  params: CreateShelfBookParams,
): Promise<ShelfBook> {
  const data = await apiClient.post<unknown>(
    SHELF_BOOKS_ENDPOINT,
    {
      sourceBookId: params.sourceBookId,
      readingGoal: params.readingGoal.trim(),
    },
    { signal: params.signal },
  );
  return parseShelfBookPayload(data);
}

export async function updateShelfBookStatus(
  bookId: string,
  status: BookStatus,
  signal?: AbortSignal,
): Promise<ShelfBook> {
  const apiStatus = status === 'completed' ? 'finished' : 'reading';
  const data = await apiClient.patch<unknown>(
    `${SHELF_BOOKS_ENDPOINT}/${encodeURIComponent(bookId)}/status`,
    { status: apiStatus },
    { signal },
  );
  return parseShelfBookPayload(data);
}

export async function replaceShelfBookTags(
  bookId: string,
  tagIds: readonly string[],
  signal?: AbortSignal,
): Promise<ShelfBook> {
  const deduped = Array.from(
    new Set(tagIds.map((id) => id.trim()).filter(Boolean)),
  );
  const data = await apiClient.put<unknown>(
    `${SHELF_BOOKS_ENDPOINT}/${encodeURIComponent(bookId)}/tags`,
    { tagIds: deduped },
    { signal },
  );
  return parseShelfBookPayload(data);
}

export async function deleteShelfBook(
  bookId: string,
  signal?: AbortSignal,
): Promise<string> {
  const data = await apiClient.delete<unknown>(
    `${SHELF_BOOKS_ENDPOINT}/${encodeURIComponent(bookId)}`,
    { signal },
  );
  if (!isRecord(data)) {
    return bookId;
  }
  return readTrimmedString(data.bookId) || bookId;
}

export async function fetchShelfBookDetail(
  bookId: string,
  signal?: AbortSignal,
): Promise<ShelfBook> {
  const data = await apiClient.get<unknown>(
    `${SHELF_BOOKS_ENDPOINT}/${encodeURIComponent(bookId)}`,
    { signal },
  );
  const book = parseShelfBookPayload(data);
  if (isRecord(data) && Array.isArray(data.concepts)) {
    const concepts: BookConcept[] = [];
    const seen = new Set<string>();
    for (const candidate of data.concepts) {
      const parsed = parseBookConceptPayload(candidate);
      if (!seen.has(parsed.id)) {
        seen.add(parsed.id);
        concepts.push(parsed);
      }
    }
    book.initialConcepts = concepts;
  }
  return book;
}

export async function updateShelfBookGoal(
  bookId: string,
  readingGoal: string,
  signal?: AbortSignal,
): Promise<ShelfBook> {
  const data = await apiClient.patch<unknown>(
    `${SHELF_BOOKS_ENDPOINT}/${encodeURIComponent(bookId)}/goal`,
    { readingGoal: readingGoal.trim() },
    { signal },
  );
  return parseShelfBookPayload(data);
}
