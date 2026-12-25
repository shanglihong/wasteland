import type { BookStatusFilter, ShelfBook, ShelfTag } from '../model/types';

export interface BookshelfFilterCriteria {
  status: BookStatusFilter;
  selectedTagIds: readonly string[];
  query: string;
}

export interface BookshelfStatusCounts {
  all: number;
  reading: number;
  completed: number;
}

export function countBooksByStatus(
  books: readonly ShelfBook[],
): BookshelfStatusCounts {
  let reading = 0;
  let completed = 0;
  for (const book of books) {
    if (book.status === 'completed') {
      completed += 1;
    } else {
      reading += 1;
    }
  }
  return {
    all: books.length,
    reading,
    completed,
  };
}

export function countBooksByTag(
  books: readonly ShelfBook[],
): Record<string, number> {
  const counts: Record<string, number> = {};
  for (const book of books) {
    for (const tagId of book.tagIds) {
      counts[tagId] = (counts[tagId] ?? 0) + 1;
    }
  }
  return counts;
}

export function filterShelfBooks(
  books: readonly ShelfBook[],
  criteria: BookshelfFilterCriteria,
): ShelfBook[] {
  const keyword = criteria.query.trim().toLowerCase();

  return books.filter((book) => {
    if (criteria.status !== 'all' && book.status !== criteria.status) {
      return false;
    }

    if (criteria.selectedTagIds.length > 0) {
      for (const requiredTagId of criteria.selectedTagIds) {
        if (!book.tagIds.includes(requiredTagId)) {
          return false;
        }
      }
    }

    if (keyword) {
      const titleMatch = book.title.toLowerCase().includes(keyword);
      const authorMatch = book.author.toLowerCase().includes(keyword);
      const goalMatch = book.readingGoal.toLowerCase().includes(keyword);
      if (!titleMatch && !authorMatch && !goalMatch) {
        return false;
      }
    }

    return true;
  });
}

export function resolveBookTags(
  tagIds: readonly string[],
  tagsById: ReadonlyMap<string, ShelfTag>,
): ShelfTag[] {
  const resolved: ShelfTag[] = [];
  for (const tagId of tagIds) {
    const tag = tagsById.get(tagId);
    if (tag) {
      resolved.push(tag);
    }
  }
  return resolved;
}
