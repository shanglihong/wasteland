export const WEREAD_HOME_URL = 'https://weread.qq.com/';

const WEREAD_SEARCH_BASE_URL = 'https://weread.qq.com/web/search/books?keyword=';

export function buildWeReadSearchUrl(keyword: string): string {
  return `${WEREAD_SEARCH_BASE_URL}${encodeURIComponent(keyword.trim())}`;
}
