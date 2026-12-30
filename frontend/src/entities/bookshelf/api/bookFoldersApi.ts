import {
  ApiError,
  apiClient,
  isRecord,
  readTrimmedString,
} from '@/shared/api';
import type {
  BookFolder,
  BookNote,
  EmotionMood,
  FolderHeading,
  NoteSource,
  NoteType,
} from '../model/types';

const SHELF_BOOKS_ENDPOINT = '/api/reading/shelf/books';
const READING_NOTES_ENDPOINT = '/api/reading/notes';
const INVALID_RESPONSE_CODE = 'READING_BOOK_FOLDER_INVALID_RESPONSE';

const VALID_NOTE_TYPES = new Set<NoteType>([
  'quote',
  'story',
  'association',
  'question',
  'insight',
  'emotion',
  'action',
]);

const VALID_NOTE_SOURCES = new Set<NoteSource>(['manual', 'weread_sync']);

const VALID_EMOTION_MOODS = new Set<EmotionMood>([
  'joy',
  'anger',
  'sadness',
  'delight',
]);

export interface BookFolderContentPayload {
  folder: BookFolder;
  headings: FolderHeading[];
  notes: BookNote[];
}

function formatNoteCreatedAt(raw: string): string {
  const date = new Date(raw);
  if (Number.isNaN(date.getTime())) {
    return raw;
  }
  const year = date.getFullYear();
  const month = String(date.getMonth() + 1).padStart(2, '0');
  const day = String(date.getDate()).padStart(2, '0');
  const hours = String(date.getHours()).padStart(2, '0');
  const minutes = String(date.getMinutes()).padStart(2, '0');
  return `${year}-${month}-${day} ${hours}:${minutes}`;
}

function parseFolderHeadingPayload(raw: unknown): FolderHeading {
  if (!isRecord(raw)) {
    throw new ApiError(
      '服务端返回的目录标题格式无效',
      502,
      INVALID_RESPONSE_CODE,
    );
  }
  const headingId = readTrimmedString(raw.headingId);
  const title = readTrimmedString(raw.title);
  const level = raw.level === 2 ? 2 : 1;
  const parentId = readTrimmedString(raw.parentId) || null;
  if (!headingId || !title) {
    throw new ApiError(
      '服务端返回的目录标题字段不完整',
      502,
      INVALID_RESPONSE_CODE,
    );
  }
  return {
    id: headingId,
    level,
    parentId: level === 2 ? parentId : null,
    title,
  };
}

function parseBookNotePayload(raw: unknown): BookNote {
  if (!isRecord(raw)) {
    throw new ApiError(
      '服务端返回的碎片笔记格式无效',
      502,
      INVALID_RESPONSE_CODE,
    );
  }
  const noteId = readTrimmedString(raw.noteId);
  const folderId = readTrimmedString(raw.folderId);
  const rawType = readTrimmedString(raw.type) as NoteType;
  const content = typeof raw.content === 'string' ? raw.content : '';
  if (!noteId || !folderId || !content) {
    throw new ApiError(
      '服务端返回的碎片笔记字段不完整',
      502,
      INVALID_RESPONSE_CODE,
    );
  }
  const type: NoteType = VALID_NOTE_TYPES.has(rawType) ? rawType : 'insight';
  const rawSource = readTrimmedString(raw.source) as NoteSource;
  const source: NoteSource = VALID_NOTE_SOURCES.has(rawSource)
    ? rawSource
    : 'manual';
  const rawMood = readTrimmedString(raw.emotionMood) as EmotionMood;
  const emotionMood =
    type === 'emotion' && VALID_EMOTION_MOODS.has(rawMood)
      ? rawMood
      : undefined;
  const sourceQuote =
    typeof raw.sourceQuote === 'string' && raw.sourceQuote.trim().length > 0
      ? raw.sourceQuote
      : undefined;
  const sourceUrl = readTrimmedString(raw.sourceUrl) || undefined;
  const answer =
    typeof raw.answer === 'string' && raw.answer.trim().length > 0
      ? raw.answer
      : undefined;
  const mindmapNodeIds = Array.isArray(raw.mindmapNodeIds)
    ? raw.mindmapNodeIds.filter(
        (item): item is string => typeof item === 'string' && item.length > 0,
      )
    : [];

  return {
    id: noteId,
    folderId,
    headingId: readTrimmedString(raw.headingId),
    type,
    content,
    location: readTrimmedString(raw.location),
    source,
    sourceQuote,
    sourceUrl,
    conceptId: readTrimmedString(raw.conceptId),
    mindmapNodeIds,
    starred: Boolean(raw.starred),
    answer,
    resolved: Boolean(raw.resolved),
    done: Boolean(raw.done),
    emotionMood,
    synced: source === 'weread_sync',
    createdAt: formatNoteCreatedAt(readTrimmedString(raw.createdAt)),
  };
}

function readNonNegativeInt(value: unknown): number {
  if (typeof value !== 'number' || !Number.isFinite(value)) {
    return 0;
  }
  return Math.max(0, Math.floor(value));
}

function parseBookFolderPayload(raw: unknown): BookFolder {
  if (!isRecord(raw)) {
    throw new ApiError(
      '服务端返回的碎片目录格式无效',
      502,
      INVALID_RESPONSE_CODE,
    );
  }

  const folderId = readTrimmedString(raw.folderId);
  const name = readTrimmedString(raw.name);
  if (!folderId || !name) {
    throw new ApiError(
      '服务端返回的碎片目录字段不完整',
      502,
      INVALID_RESPONSE_CODE,
    );
  }

  return {
    id: folderId,
    name,
    headings: [],
    noteCount: readNonNegativeInt(raw.noteCount),
  };
}

export async function fetchBookFoldersApi(
  bookId: string,
  signal?: AbortSignal,
): Promise<BookFolder[]> {
  const data = await apiClient.get<unknown>(
    `${SHELF_BOOKS_ENDPOINT}/${encodeURIComponent(bookId)}/folders`,
    { signal },
  );
  if (!isRecord(data) || !Array.isArray(data.items)) {
    throw new ApiError(
      '服务端返回的碎片目录列表格式无效',
      502,
      INVALID_RESPONSE_CODE,
    );
  }
  return data.items.map(parseBookFolderPayload);
}

export async function fetchBookFolderContentApi(
  bookId: string,
  folderId: string,
  signal?: AbortSignal,
): Promise<BookFolderContentPayload> {
  const data = await apiClient.get<unknown>(
    `${SHELF_BOOKS_ENDPOINT}/${encodeURIComponent(bookId)}/folders/${encodeURIComponent(folderId)}`,
    { signal },
  );
  if (
    !isRecord(data) ||
    !Array.isArray(data.headings) ||
    !Array.isArray(data.notes)
  ) {
    throw new ApiError(
      '服务端返回的碎片目录主体内容格式无效',
      502,
      INVALID_RESPONSE_CODE,
    );
  }
  const folder = parseBookFolderPayload(data.folder);
  const headings = data.headings.map(parseFolderHeadingPayload);
  const notes = data.notes.map(parseBookNotePayload);
  return {
    folder: {
      ...folder,
      headings,
      noteCount: notes.length,
    },
    headings,
    notes,
  };
}

export async function createBookFolderApi(
  bookId: string,
  name: string,
  signal?: AbortSignal,
): Promise<BookFolder> {
  const data = await apiClient.post<unknown>(
    `${SHELF_BOOKS_ENDPOINT}/${encodeURIComponent(bookId)}/folders`,
    { name: name.trim() },
    { signal },
  );
  return parseBookFolderPayload(data);
}

export async function renameBookFolderApi(
  bookId: string,
  folderId: string,
  name: string,
  signal?: AbortSignal,
): Promise<BookFolder> {
  const data = await apiClient.patch<unknown>(
    `${SHELF_BOOKS_ENDPOINT}/${encodeURIComponent(bookId)}/folders/${encodeURIComponent(folderId)}`,
    { name: name.trim() },
    { signal },
  );
  return parseBookFolderPayload(data);
}

export async function deleteBookFolderApi(
  bookId: string,
  folderId: string,
  signal?: AbortSignal,
): Promise<void> {
  await apiClient.delete<unknown>(
    `${SHELF_BOOKS_ENDPOINT}/${encodeURIComponent(bookId)}/folders/${encodeURIComponent(folderId)}`,
    { signal },
  );
}

export interface CreateBookFolderHeadingPayload {
  level: 1 | 2;
  parentId?: string | null;
  title: string;
}

export async function createBookFolderHeadingApi(
  bookId: string,
  folderId: string,
  payload: CreateBookFolderHeadingPayload,
  signal?: AbortSignal,
): Promise<FolderHeading> {
  const data = await apiClient.post<unknown>(
    `${SHELF_BOOKS_ENDPOINT}/${encodeURIComponent(bookId)}/folders/${encodeURIComponent(folderId)}/headings`,
    {
      level: payload.level,
      parentId: payload.level === 2 ? (payload.parentId ?? '') : '',
      title: payload.title.trim(),
    },
    { signal },
  );
  return parseFolderHeadingPayload(data);
}

export async function renameBookFolderHeadingApi(
  bookId: string,
  folderId: string,
  headingId: string,
  title: string,
  signal?: AbortSignal,
): Promise<FolderHeading> {
  const data = await apiClient.patch<unknown>(
    `${SHELF_BOOKS_ENDPOINT}/${encodeURIComponent(bookId)}/folders/${encodeURIComponent(folderId)}/headings/${encodeURIComponent(headingId)}`,
    { title: title.trim() },
    { signal },
  );
  return parseFolderHeadingPayload(data);
}

export async function deleteBookFolderHeadingApi(
  bookId: string,
  folderId: string,
  headingId: string,
  signal?: AbortSignal,
): Promise<void> {
  await apiClient.delete<unknown>(
    `${SHELF_BOOKS_ENDPOINT}/${encodeURIComponent(bookId)}/folders/${encodeURIComponent(folderId)}/headings/${encodeURIComponent(headingId)}`,
    { signal },
  );
}

export interface CreateBookNotePayload {
  folderId: string;
  headingId?: string;
  conceptId?: string;
  type: NoteType;
  content: string;
  sourceQuote?: string;
  location?: string;
  answer?: string;
  emotionMood?: EmotionMood;
}

export interface UpdateBookNotePatchPayload {
  folderId?: string;
  headingId?: string;
  conceptId?: string;
  type?: NoteType;
  content?: string;
  sourceQuote?: string;
  location?: string;
  starred?: boolean;
  answer?: string;
  resolved?: boolean;
  done?: boolean;
  emotionMood?: EmotionMood | '';
}

export interface MoveBookNotePositionPayload {
  folderId?: string;
  headingId: string;
  targetNoteId?: string;
  position?: 'before' | 'after';
}

export async function createBookNoteApi(
  bookId: string,
  payload: CreateBookNotePayload,
  signal?: AbortSignal,
): Promise<BookNote> {
  const data = await apiClient.post<unknown>(
    `${SHELF_BOOKS_ENDPOINT}/${encodeURIComponent(bookId)}/notes`,
    {
      folderId: payload.folderId,
      headingId: payload.headingId ?? '',
      conceptId: payload.conceptId ?? '',
      type: payload.type,
      content: payload.content.trim(),
      sourceQuote: payload.sourceQuote?.trim() ?? '',
      location: payload.location?.trim() ?? '',
      answer: payload.answer?.trim() ?? '',
      emotionMood: payload.emotionMood ?? '',
    },
    { signal },
  );
  return parseBookNotePayload(data);
}

export async function updateBookNoteApi(
  bookId: string,
  noteId: string,
  patch: UpdateBookNotePatchPayload,
  signal?: AbortSignal,
): Promise<BookNote> {
  const data = await apiClient.patch<unknown>(
    `${SHELF_BOOKS_ENDPOINT}/${encodeURIComponent(bookId)}/notes/${encodeURIComponent(noteId)}`,
    patch,
    { signal },
  );
  return parseBookNotePayload(data);
}

export async function deleteBookNoteApi(
  bookId: string,
  noteId: string,
  signal?: AbortSignal,
): Promise<void> {
  await apiClient.delete<unknown>(
    `${SHELF_BOOKS_ENDPOINT}/${encodeURIComponent(bookId)}/notes/${encodeURIComponent(noteId)}`,
    { signal },
  );
}

export async function moveBookNotePositionApi(
  bookId: string,
  noteId: string,
  payload: MoveBookNotePositionPayload,
  signal?: AbortSignal,
): Promise<BookNote> {
  const data = await apiClient.patch<unknown>(
    `${SHELF_BOOKS_ENDPOINT}/${encodeURIComponent(bookId)}/notes/${encodeURIComponent(noteId)}/position`,
    {
      folderId: payload.folderId ?? '',
      headingId: payload.headingId,
      targetNoteId: payload.targetNoteId ?? '',
      position: payload.position ?? 'after',
    },
    { signal },
  );
  return parseBookNotePayload(data);
}

export interface FetchReadingNotesParams {
  bookId?: string;
  folderId?: string;
  types?: readonly NoteType[];
  keyword?: string;
  mindmapNodeId?: string;
  starred?: boolean;
  resolved?: boolean;
  done?: boolean;
  limit?: number;
  offset?: number;
}

export interface ReadingNotesListResult {
  total: number;
  items: BookNote[];
}

export async function fetchReadingNotesApi(
  params: FetchReadingNotesParams = {},
  signal?: AbortSignal,
): Promise<ReadingNotesListResult> {
  const search = new URLSearchParams();
  if (params.bookId) {
    search.set('bookId', params.bookId);
  }
  if (params.folderId) {
    search.set('folderId', params.folderId);
  }
  if (params.types && params.types.length > 0) {
    search.set('types', params.types.join(','));
  }
  if (params.keyword?.trim()) {
    search.set('keyword', params.keyword.trim());
  }
  if (params.mindmapNodeId) {
    search.set('mindmapNodeId', params.mindmapNodeId);
  }
  if (params.starred !== undefined) {
    search.set('starred', String(params.starred));
  }
  if (params.resolved !== undefined) {
    search.set('resolved', String(params.resolved));
  }
  if (params.done !== undefined) {
    search.set('done', String(params.done));
  }
  if (params.limit !== undefined) {
    search.set('limit', String(params.limit));
  }
  if (params.offset !== undefined) {
    search.set('offset', String(params.offset));
  }

  const query = search.toString();
  const data = await apiClient.get<unknown>(
    query ? `${READING_NOTES_ENDPOINT}?${query}` : READING_NOTES_ENDPOINT,
    { signal },
  );
  if (!isRecord(data) || !Array.isArray(data.items)) {
    throw new ApiError(
      '服务端返回的碎片笔记列表格式无效',
      502,
      INVALID_RESPONSE_CODE,
    );
  }
  return {
    total: readNonNegativeInt(data.total),
    items: data.items.map(parseBookNotePayload),
  };
}

export async function linkBookNoteMindmapNodeApi(
  bookId: string,
  noteId: string,
  nodeId: string,
  signal?: AbortSignal,
): Promise<BookNote> {
  const data = await apiClient.put<unknown>(
    `${SHELF_BOOKS_ENDPOINT}/${encodeURIComponent(bookId)}/notes/${encodeURIComponent(noteId)}/mindmap-links/${encodeURIComponent(nodeId)}`,
    undefined,
    { signal },
  );
  return parseBookNotePayload(data);
}

export async function unlinkBookNoteMindmapNodeApi(
  bookId: string,
  noteId: string,
  nodeId: string,
  signal?: AbortSignal,
): Promise<BookNote> {
  const data = await apiClient.delete<unknown>(
    `${SHELF_BOOKS_ENDPOINT}/${encodeURIComponent(bookId)}/notes/${encodeURIComponent(noteId)}/mindmap-links/${encodeURIComponent(nodeId)}`,
    { signal },
  );
  return parseBookNotePayload(data);
}
