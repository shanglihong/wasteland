import {
  ApiError,
  apiClient,
  isRecord,
  readTrimmedString,
} from '@/shared/api';
import type { BookConcept, BookConceptInput } from '../model/types';

const SHELF_BOOKS_ENDPOINT = '/api/reading/shelf/books';
const INVALID_RESPONSE_CODE = 'READING_BOOK_CONCEPT_INVALID_RESPONSE';

export function parseBookConceptPayload(raw: unknown): BookConcept {
  if (!isRecord(raw)) {
    throw new ApiError(
      '服务端返回的核心概念格式无效',
      502,
      INVALID_RESPONSE_CODE,
    );
  }

  const conceptId = readTrimmedString(raw.conceptId);
  const name = readTrimmedString(raw.name);
  const description =
    typeof raw.description === 'string' ? raw.description.trim() : '';

  if (!conceptId || !name) {
    throw new ApiError(
      '服务端返回的核心概念字段不完整',
      502,
      INVALID_RESPONSE_CODE,
    );
  }

  return {
    id: conceptId,
    name,
    description,
  };
}

export async function createBookConceptApi(
  bookId: string,
  input: BookConceptInput,
  signal?: AbortSignal,
): Promise<BookConcept> {
  const data = await apiClient.post<unknown>(
    `${SHELF_BOOKS_ENDPOINT}/${encodeURIComponent(bookId)}/concepts`,
    {
      name: input.name.trim(),
      description: input.description.trim(),
    },
    { signal },
  );
  return parseBookConceptPayload(data);
}

export async function updateBookConceptApi(
  bookId: string,
  conceptId: string,
  input: BookConceptInput,
  signal?: AbortSignal,
): Promise<BookConcept> {
  const data = await apiClient.patch<unknown>(
    `${SHELF_BOOKS_ENDPOINT}/${encodeURIComponent(bookId)}/concepts/${encodeURIComponent(conceptId)}`,
    {
      name: input.name.trim(),
      description: input.description.trim(),
    },
    { signal },
  );
  return parseBookConceptPayload(data);
}

export async function deleteBookConceptApi(
  bookId: string,
  conceptId: string,
  signal?: AbortSignal,
): Promise<string> {
  const data = await apiClient.delete<unknown>(
    `${SHELF_BOOKS_ENDPOINT}/${encodeURIComponent(bookId)}/concepts/${encodeURIComponent(conceptId)}`,
    { signal },
  );
  if (!isRecord(data)) {
    return conceptId;
  }
  return readTrimmedString(data.conceptId) || conceptId;
}
