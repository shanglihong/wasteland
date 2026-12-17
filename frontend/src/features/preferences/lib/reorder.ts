export function moveItem<T>(
  items: readonly T[],
  fromIndex: number,
  toIndex: number,
): T[] {
  if (
    fromIndex === toIndex ||
    fromIndex < 0 ||
    toIndex < 0 ||
    fromIndex >= items.length ||
    toIndex >= items.length
  ) {
    return [...items];
  }

  const next = [...items];
  const [moved] = next.splice(fromIndex, 1);
  next.splice(toIndex, 0, moved);
  return next;
}

export function generatePreferenceId(
  prefix: 'ql' | 'se',
  existingIds: ReadonlySet<string>,
): string {
  for (let attempt = 0; attempt < 8; attempt += 1) {
    const randomPart =
      typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function'
        ? crypto.randomUUID().replace(/-/g, '').slice(0, 10)
        : `${Date.now().toString(36)}${Math.random().toString(36).slice(2, 7)}`;
    const candidate = `${prefix}-${randomPart}`;
    if (!existingIds.has(candidate)) {
      return candidate;
    }
  }
  return `${prefix}-${Date.now().toString(36)}`;
}
