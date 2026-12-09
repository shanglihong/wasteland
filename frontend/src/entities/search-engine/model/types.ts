export type SearchEngineId =
  | 'baidu'
  | 'bing'
  | 'google'
  | 'github'
  | 'zhihu'
  | 'bilibili';

export interface SearchEngine {
  id: SearchEngineId;
  name: string;
  placeholder: string;
  searchUrlTemplate: string;
}
