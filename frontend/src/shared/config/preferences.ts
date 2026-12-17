import { WEREAD_HOME_URL } from './weread';

export type BuiltinQuickLinkId = 'bilibili' | 'yhdm' | 'weread';
export type QuickLinkId = string;

export interface QuickLinkItem {
  id: QuickLinkId;
  name: string;
  url: string;
}

export const MAX_QUICK_LINKS = 24;
export const QUICK_LINK_ID_MAX_LENGTH = 64;
export const QUICK_LINK_NAME_MAX_LENGTH = 32;
export const QUICK_LINK_URL_MAX_LENGTH = 512;

export const DEFAULT_QUICK_LINKS: readonly QuickLinkItem[] = [
  {
    id: 'bilibili',
    name: 'Bilibili',
    url: 'https://www.bilibili.com',
  },
  {
    id: 'yhdm',
    name: '樱花动漫',
    url: 'https://www.yinhuadm.xyz/',
  },
  {
    id: 'weread',
    name: '微信读书',
    url: WEREAD_HOME_URL,
  },
];

export type BuiltinSearchEngineId =
  | 'baidu'
  | 'bing'
  | 'google'
  | 'github'
  | 'zhihu'
  | 'bilibili';

export type SearchEngineId = string;

export interface SearchEngine {
  id: SearchEngineId;
  name: string;
  placeholder: string;
  searchUrlTemplate: string;
}

export const DEFAULT_ENGINE_ID: BuiltinSearchEngineId = 'baidu';
export const SEARCH_ENGINE_STORAGE_KEY = 'wasteland:search-engine';
export const MIN_SEARCH_ENGINES = 1;
export const MAX_SEARCH_ENGINES = 20;
export const SEARCH_ENGINE_ID_MAX_LENGTH = 64;
export const SEARCH_ENGINE_NAME_MAX_LENGTH = 32;
export const SEARCH_ENGINE_PLACEHOLDER_MAX_LENGTH = 80;
export const SEARCH_ENGINE_URL_MAX_LENGTH = 512;
export const SEARCH_QUERY_PLACEHOLDER = '{query}';

export const DEFAULT_SEARCH_ENGINES: readonly SearchEngine[] = [
  {
    id: 'baidu',
    name: '百度',
    placeholder: '百度一下，你就知道',
    searchUrlTemplate: 'https://www.baidu.com/s?wd={query}',
  },
  {
    id: 'bing',
    name: 'Bing',
    placeholder: '使用 Bing 搜索...',
    searchUrlTemplate: 'https://www.bing.com/search?q={query}',
  },
  {
    id: 'google',
    name: 'Google',
    placeholder: '在 Google 上搜索...',
    searchUrlTemplate: 'https://www.google.com/search?q={query}',
  },
  {
    id: 'github',
    name: 'GitHub',
    placeholder: '搜索 GitHub 仓库与代码...',
    searchUrlTemplate: 'https://github.com/search?q={query}',
  },
  {
    id: 'zhihu',
    name: '知乎',
    placeholder: '搜索知乎问答与文章...',
    searchUrlTemplate: 'https://www.zhihu.com/search?type=content&q={query}',
  },
  {
    id: 'bilibili',
    name: 'Bilibili',
    placeholder: '搜索 Bilibili 视频与 UP 主...',
    searchUrlTemplate: 'https://search.bilibili.com/all?keyword={query}',
  },
];

export function replaceSearchQueryPlaceholder(
  template: string,
  replacement: string,
): string {
  return template.replace(/\{query\}/g, replacement);
}
