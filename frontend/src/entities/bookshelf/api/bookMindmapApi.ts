import type { MindElixirData } from 'mind-elixir';
import {
  ApiError,
  apiClient,
  isRecord,
  readTrimmedString,
} from '@/shared/api';

const SHELF_BOOKS_ENDPOINT = '/api/reading/shelf/books';
const INVALID_RESPONSE_CODE = 'READING_BOOK_MINDMAP_INVALID_RESPONSE';

export interface BookMindmapSnapshot {
  bookId: string;
  version: number;
  nodeCount: number;
  data: MindElixirData | null;
  updatedAt: string;
}

export interface SaveBookMindmapParams {
  version: number;
  force?: boolean;
  data: MindElixirData;
  signal?: AbortSignal;
}

/** 仅保留 mind-elixir 白名单顶层键并深拷贝，剔除 theme 等前端运行态字段 */
export function sanitizeMindmapData(data: MindElixirData): MindElixirData {
  const cloned = JSON.parse(JSON.stringify(data)) as MindElixirData;
  const sanitized: MindElixirData = {
    nodeData: cloned.nodeData,
  };
  if (typeof cloned.direction === 'number') {
    sanitized.direction = cloned.direction;
  }
  if (Array.isArray(cloned.arrows)) {
    sanitized.arrows = cloned.arrows;
  }
  if (Array.isArray(cloned.summaries)) {
    sanitized.summaries = cloned.summaries;
  }
  return sanitized;
}

function parseBookMindmapPayload(
  raw: unknown,
  fallbackBookId: string,
): BookMindmapSnapshot {
  if (!isRecord(raw)) {
    throw new ApiError(
      '服务端返回的思维导图格式无效',
      502,
      INVALID_RESPONSE_CODE,
    );
  }

  const bookId = readTrimmedString(raw.bookId) || fallbackBookId;
  const version =
    typeof raw.version === 'number' && Number.isFinite(raw.version)
      ? Math.max(0, Math.floor(raw.version))
      : 0;
  const nodeCount =
    typeof raw.nodeCount === 'number' && Number.isFinite(raw.nodeCount)
      ? Math.max(0, Math.floor(raw.nodeCount))
      : 0;
  const updatedAt = readTrimmedString(raw.updatedAt);

  let data: MindElixirData | null = null;
  if (raw.data !== null && raw.data !== undefined) {
    if (!isRecord(raw.data) || !isRecord(raw.data.nodeData)) {
      throw new ApiError(
        '服务端返回的思维导图节点数据无效',
        502,
        INVALID_RESPONSE_CODE,
      );
    }
    data = sanitizeMindmapData(raw.data as unknown as MindElixirData);
  }

  return {
    bookId,
    version,
    nodeCount,
    data,
    updatedAt,
  };
}

export async function fetchBookMindmap(
  bookId: string,
  signal?: AbortSignal,
): Promise<BookMindmapSnapshot> {
  const data = await apiClient.get<unknown>(
    `${SHELF_BOOKS_ENDPOINT}/${encodeURIComponent(bookId)}/mindmap`,
    { signal },
  );
  return parseBookMindmapPayload(data, bookId);
}

export async function saveBookMindmap(
  bookId: string,
  params: SaveBookMindmapParams,
): Promise<BookMindmapSnapshot> {
  const data = await apiClient.put<unknown>(
    `${SHELF_BOOKS_ENDPOINT}/${encodeURIComponent(bookId)}/mindmap`,
    {
      version: params.version,
      force: Boolean(params.force),
      data: sanitizeMindmapData(params.data),
    },
    { signal: params.signal },
  );
  return parseBookMindmapPayload(data, bookId);
}
