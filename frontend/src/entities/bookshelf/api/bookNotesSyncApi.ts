import {
  ApiError,
  apiClient,
  isRecord,
  readTrimmedString,
} from '@/shared/api';

const SHELF_BOOKS_ENDPOINT = '/api/reading/shelf/books';
const INVALID_RESPONSE_CODE = 'READING_BOOK_NOTES_SYNC_INVALID_RESPONSE';

export interface BookNotesSyncResult {
  bookId: string;
  source: string;
  createdCount: number;
  skippedCount: number;
  folderCreatedCount: number;
  syncedAt: string;
}

export interface SyncBookNotesParams {
  source?: string;
  signal?: AbortSignal;
}

function readNonNegativeInt(value: unknown): number {
  if (typeof value !== 'number' || !Number.isFinite(value)) {
    return 0;
  }
  return Math.max(0, Math.floor(value));
}

function parseBookNotesSyncPayload(
  raw: unknown,
  fallbackBookId: string,
): BookNotesSyncResult {
  if (!isRecord(raw)) {
    throw new ApiError(
      '服务端返回的笔记同步结果格式无效',
      502,
      INVALID_RESPONSE_CODE,
    );
  }

  return {
    bookId: readTrimmedString(raw.bookId) || fallbackBookId,
    source: readTrimmedString(raw.source) || 'weread',
    createdCount: readNonNegativeInt(raw.createdCount),
    skippedCount: readNonNegativeInt(raw.skippedCount),
    folderCreatedCount: readNonNegativeInt(raw.folderCreatedCount),
    syncedAt: readTrimmedString(raw.syncedAt),
  };
}

export async function syncBookNotesApi(
  bookId: string,
  params?: SyncBookNotesParams,
): Promise<BookNotesSyncResult> {
  const source = params?.source?.trim();
  const data = await apiClient.post<unknown>(
    `${SHELF_BOOKS_ENDPOINT}/${encodeURIComponent(bookId)}/notes/sync`,
    source ? { source } : undefined,
    { signal: params?.signal },
  );
  return parseBookNotesSyncPayload(data, bookId);
}
