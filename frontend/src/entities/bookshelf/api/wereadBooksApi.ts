import {
  ApiError,
  apiClient,
  isRecord,
  isSafeHttpUrl,
  isValidIsoTimestamp,
  readTrimmedString,
} from '@/shared/api';
import type {
  FetchWeReadBooksParams,
  WeReadCatalogBook,
} from '../model/types';
import { deriveBookCoverTone } from '../lib/coverTone';

const WEREAD_BOOKS_ENDPOINT = '/api/reading/weread/books';
const INVALID_RESPONSE_CODE = 'READING_WEREAD_BOOKS_INVALID_RESPONSE';

function parseWeReadBookItem(raw: unknown): WeReadCatalogBook | null {
  if (!isRecord(raw)) {
    return null;
  }

  const sourceBookId = readTrimmedString(raw.sourceBookId);
  const title = readTrimmedString(raw.title);
  const author = readTrimmedString(raw.author) || '佚名';
  const url = readTrimmedString(raw.url);
  const progress =
    typeof raw.progress === 'number' &&
    Number.isFinite(raw.progress) &&
    raw.progress >= 0 &&
    raw.progress <= 100
      ? Math.round(raw.progress)
      : null;

  if (!sourceBookId || !title || progress === null || !isSafeHttpUrl(url)) {
    return null;
  }

  const lastReadAt = readTrimmedString(raw.lastReadAt);
  if (lastReadAt && !isValidIsoTimestamp(lastReadAt)) {
    return null;
  }

  const item: WeReadCatalogBook = {
    wereadBookId: sourceBookId,
    title,
    author,
    coverTone: deriveBookCoverTone(sourceBookId),
    progress,
    finishReading: raw.finishReading === true,
    wereadUrl: url,
    inShelf: raw.inShelf === true,
  };

  const cover = readTrimmedString(raw.cover);
  if (cover && isSafeHttpUrl(cover)) {
    item.cover = cover;
  }

  const genre = readTrimmedString(raw.genre);
  if (genre) {
    item.genre = genre;
  }

  if (lastReadAt) {
    item.lastReadAt = lastReadAt;
  }

  return item;
}

function parseWeReadBooksPayload(raw: unknown): WeReadCatalogBook[] {
  if (!isRecord(raw) || !Array.isArray(raw.items)) {
    throw new ApiError(
      '服务端返回的微信读书书架格式无效',
      502,
      INVALID_RESPONSE_CODE,
    );
  }

  const items: WeReadCatalogBook[] = [];
  const seenIds = new Set<string>();
  for (const candidate of raw.items) {
    const parsed = parseWeReadBookItem(candidate);
    if (parsed && !seenIds.has(parsed.wereadBookId)) {
      seenIds.add(parsed.wereadBookId);
      items.push(parsed);
    }
  }
  return items;
}

function buildWeReadBooksUrl(keyword?: string, refresh?: boolean): string {
  const params = new URLSearchParams();
  const trimmedKeyword = keyword?.trim();
  if (trimmedKeyword) {
    params.set('keyword', trimmedKeyword);
  }
  if (refresh) {
    params.set('refresh', 'true');
  }
  const query = params.toString();
  return query ? `${WEREAD_BOOKS_ENDPOINT}?${query}` : WEREAD_BOOKS_ENDPOINT;
}

export async function fetchWeReadBooks(
  params: FetchWeReadBooksParams = {},
): Promise<WeReadCatalogBook[]> {
  const url = buildWeReadBooksUrl(params.keyword, params.refresh);
  const data = await apiClient.get<unknown>(url, { signal: params.signal });
  return parseWeReadBooksPayload(data);
}
