import { useCallback, useMemo, useState } from 'react';
import { useSelector } from 'react-redux';
import { SEARCH_ENGINE_STORAGE_KEY } from '@/shared/config';
import {
  getSearchEngineById,
  isSearchEngineId,
  type SearchEngine,
  type SearchEngineId,
} from '@/entities/search-engine';
import { selectEffectiveSearchEngines } from '@/entities/user';

function readStoredEngineId(): SearchEngineId | null {
  try {
    const saved = window.localStorage.getItem(SEARCH_ENGINE_STORAGE_KEY);
    if (saved && saved.trim()) {
      return saved.trim();
    }
  } catch {
    // 忽略隐私模式或存储受限异常
  }
  return null;
}

export function useSearchEngine() {
  const engines = useSelector(selectEffectiveSearchEngines);
  const [selectedId, setSelectedId] = useState<SearchEngineId | null>(
    readStoredEngineId,
  );

  const selectEngine = useCallback((nextId: SearchEngineId) => {
    setSelectedId(nextId);
    try {
      window.localStorage.setItem(SEARCH_ENGINE_STORAGE_KEY, nextId);
    } catch {
      // 忽略存储写入受限异常
    }
  }, []);

  // 不在首帧清理 localStorage，避免 /api/users/me 返回前误清用户上次选中的自定义引擎
  const currentEngine: SearchEngine = useMemo(() => {
    if (selectedId && isSearchEngineId(selectedId, engines)) {
      return getSearchEngineById(selectedId, engines);
    }
    return engines[0];
  }, [engines, selectedId]);

  return {
    engines,
    currentEngine,
    selectEngine,
  };
}
