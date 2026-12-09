import type { SearchEngine, SearchEngineId } from './types';

export const DEFAULT_ENGINE_ID: SearchEngineId = 'baidu';

export const SEARCH_ENGINES: readonly SearchEngine[] = [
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

export function isSearchEngineId(value: string): value is SearchEngineId {
  return SEARCH_ENGINES.some((engine) => engine.id === value);
}

export function getSearchEngineById(id: SearchEngineId): SearchEngine {
  return (
    SEARCH_ENGINES.find((engine) => engine.id === id) ?? SEARCH_ENGINES[0]
  );
}

export function buildSearchUrl(engine: SearchEngine, keyword: string): string {
  const trimmed = keyword.trim();
  return engine.searchUrlTemplate.replace(
    '{query}',
    encodeURIComponent(trimmed),
  );
}
