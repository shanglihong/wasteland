import { WEREAD_HOME_URL } from './weread';

export type QuickLinkId = string;

export interface QuickLinkItem {
  id: QuickLinkId;
  name: string;
  url: string;
}

export const MAX_QUICK_LINKS = 12;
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

export const PRESET_QUICK_LINKS: readonly QuickLinkItem[] = [
  ...DEFAULT_QUICK_LINKS,
  {
    id: 'github',
    name: 'GitHub',
    url: 'https://github.com',
  },
  {
    id: 'chatgpt',
    name: 'ChatGPT',
    url: 'https://chatgpt.com',
  },
  {
    id: 'gemini',
    name: 'Gemini',
    url: 'https://gemini.google.com',
  },
  {
    id: 'juejin',
    name: '掘金',
    url: 'https://juejin.cn',
  },
  {
    id: 'zhihu',
    name: '知乎',
    url: 'https://www.zhihu.com',
  },
  {
    id: 'douban',
    name: '豆瓣',
    url: 'https://www.douban.com',
  },
  {
    id: 'v2ex',
    name: 'V2EX',
    url: 'https://www.v2ex.com',
  },
  {
    id: 'sspai',
    name: '少数派',
    url: 'https://sspai.com',
  },
  {
    id: 'youtube',
    name: 'YouTube',
    url: 'https://www.youtube.com',
  },
  {
    id: 'tencent-video',
    name: '腾讯视频',
    url: 'https://v.qq.com',
  },
  {
    id: 'notion',
    name: 'Notion',
    url: 'https://www.notion.so',
  },
];

export type SearchEngineId = string;

export interface SearchEngine {
  id: SearchEngineId;
  name: string;
  placeholder: string;
  searchUrlTemplate: string;
}

export const SEARCH_ENGINE_STORAGE_KEY = 'wasteland:search-engine';
export const PREFERENCES_CACHE_STORAGE_KEY = 'wasteland:user-preferences:v1';
export const MIN_SEARCH_ENGINES = 1;
export const MAX_SEARCH_ENGINES = 8;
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

export const PRESET_SEARCH_ENGINES: readonly SearchEngine[] = [
  ...DEFAULT_SEARCH_ENGINES,
  {
    id: 'duckduckgo',
    name: 'DuckDuckGo',
    placeholder: '使用 DuckDuckGo 搜索...',
    searchUrlTemplate: 'https://duckduckgo.com/?q={query}',
  },
  {
    id: 'xiaohongshu',
    name: '小红书',
    placeholder: '搜索小红书笔记与攻略...',
    searchUrlTemplate:
      'https://www.xiaohongshu.com/search_result?keyword={query}',
  },
  {
    id: 'douban',
    name: '豆瓣',
    placeholder: '搜索豆瓣书籍、电影与评价...',
    searchUrlTemplate: 'https://www.douban.com/search?q={query}',
  },
  {
    id: 'juejin',
    name: '掘金',
    placeholder: '搜索掘金技术文章...',
    searchUrlTemplate: 'https://juejin.cn/search?query={query}',
  },
  {
    id: 'mdn',
    name: 'MDN',
    placeholder: '搜索 MDN Web 文档...',
    searchUrlTemplate: 'https://developer.mozilla.org/zh-CN/search?q={query}',
  },
  {
    id: 'stackoverflow',
    name: 'Stack Overflow',
    placeholder: '搜索 Stack Overflow 问答...',
    searchUrlTemplate: 'https://stackoverflow.com/search?q={query}',
  },
  {
    id: 'youtube',
    name: 'YouTube',
    placeholder: '搜索 YouTube 视频...',
    searchUrlTemplate: 'https://www.youtube.com/results?search_query={query}',
  },
  {
    id: 'wikipedia',
    name: '维基百科',
    placeholder: '搜索中文维基百科...',
    searchUrlTemplate: 'https://zh.wikipedia.org/w/index.php?search={query}',
  },
  {
    id: 'npm',
    name: 'npm',
    placeholder: '搜索 npm 软件包...',
    searchUrlTemplate: 'https://www.npmjs.com/search?q={query}',
  },
  {
    id: 'weread',
    name: '微信读书',
    placeholder: '搜索微信读书书库...',
    searchUrlTemplate: 'https://weread.qq.com/web/search/books?keyword={query}',
  },
];

export function replaceSearchQueryPlaceholder(
  template: string,
  replacement: string,
): string {
  return template.replace(/\{query\}/g, () => replacement);
}
