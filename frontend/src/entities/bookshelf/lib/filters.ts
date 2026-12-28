import type { ShelfTag } from '../model/types';

export interface BookshelfStatusCounts {
  all: number;
  reading: number;
  completed: number;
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
