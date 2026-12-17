import {
  DEFAULT_SEARCH_ENGINES,
  replaceSearchQueryPlaceholder,
  type SearchEngine,
  type SearchEngineId,
} from '@/shared/config';

export function isSearchEngineId(
  value: string,
  engines: readonly SearchEngine[] = DEFAULT_SEARCH_ENGINES,
): value is SearchEngineId {
  return engines.some((engine) => engine.id === value);
}

export function getSearchEngineById(
  id: SearchEngineId,
  engines: readonly SearchEngine[] = DEFAULT_SEARCH_ENGINES,
): SearchEngine {
  return (
    engines.find((engine) => engine.id === id) ??
    engines[0] ??
    DEFAULT_SEARCH_ENGINES[0]
  );
}

export function getSearchEnginePlaceholder(
  engine: Pick<SearchEngine, 'name' | 'placeholder'>,
): string {
  const custom = engine.placeholder.trim();
  return custom || `使用 ${engine.name} 搜索...`;
}

export function buildSearchUrl(engine: SearchEngine, keyword: string): string {
  const trimmed = keyword.trim();
  return replaceSearchQueryPlaceholder(
    engine.searchUrlTemplate,
    encodeURIComponent(trimmed),
  );
}
