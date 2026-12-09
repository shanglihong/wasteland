import { useCallback, useState } from 'react';
import {
  DEFAULT_ENGINE_ID,
  getSearchEngineById,
  isSearchEngineId,
  type SearchEngine,
  type SearchEngineId,
} from '@/entities/search-engine';

const STORAGE_KEY = 'wasteland:search-engine';

function readStoredEngineId(): SearchEngineId {
  try {
    const saved = window.localStorage.getItem(STORAGE_KEY);
    if (saved && isSearchEngineId(saved)) {
      return saved;
    }
  } catch {
    // 忽略隐私模式或存储受限异常
  }
  return DEFAULT_ENGINE_ID;
}

export function useSearchEngine() {
  const [engineId, setEngineId] = useState<SearchEngineId>(readStoredEngineId);

  const selectEngine = useCallback((nextId: SearchEngineId) => {
    setEngineId(nextId);
    try {
      window.localStorage.setItem(STORAGE_KEY, nextId);
    } catch {
      // 忽略存储写入受限异常
    }
  }, []);

  const currentEngine: SearchEngine = getSearchEngineById(engineId);

  return {
    currentEngine,
    selectEngine,
  };
}
