export function getUserInitials(name: string): string {
  const trimmed = name.trim();
  if (!trimmed) {
    return '?';
  }
  const [firstChar] = Array.from(trimmed);
  return firstChar ? firstChar.toUpperCase() : '?';
}
