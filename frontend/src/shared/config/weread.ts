export const WEREAD_HOME_URL = 'https://weread.qq.com/';
export const WEREAD_SKILL_KEY_URL = 'https://weread.qq.com/r/weread-skills';

const WEREAD_SEARCH_BASE_URL = 'https://weread.qq.com/web/search/books?keyword=';

export function buildWeReadSearchUrl(keyword: string): string {
  return `${WEREAD_SEARCH_BASE_URL}${encodeURIComponent(keyword.trim())}`;
}
