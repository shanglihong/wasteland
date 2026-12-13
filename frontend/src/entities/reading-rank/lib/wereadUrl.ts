const WEREAD_SEARCH_BASE = 'https://weread.qq.com/web/search/books?keyword=';

export function buildWeReadBookUrl(title: string): string {
  return `${WEREAD_SEARCH_BASE}${encodeURIComponent(title.trim())}`;
}
