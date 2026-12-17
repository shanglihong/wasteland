import { useCallback, useMemo } from 'react';
import { useDispatch, useSelector } from 'react-redux';
import { SEARCH_ENGINE_STORAGE_KEY } from '@/shared/config';
import { toast } from '@/shared/ui';
import {
  DEFAULT_SEARCH_ENGINES,
  MAX_SEARCH_ENGINES,
  MIN_SEARCH_ENGINES,
  PRESET_SEARCH_ENGINES,
  type SearchEngine,
} from '@/entities/search-engine';
import {
  resetCurrentUserSearchEngines,
  selectEffectiveSearchEngines,
  selectHasCustomSearchEngines,
  selectUserSearchEngines,
  setCurrentUserSearchEngines,
  updateCurrentUserSearchEngines,
} from '@/entities/user';
import { generatePreferenceId, moveItem } from '../lib/reorder';
import {
  validateSearchEngineDraft,
  type SearchEngineDraft,
  type SearchEngineValidationResult,
} from '../lib/validation';
import { usePreferenceListSync } from './usePreferenceListSync';

export type SearchEngineMutationResult =
  | { ok: true }
  | {
      ok: false;
      field?: 'name' | 'searchUrlTemplate' | 'placeholder';
      message: string;
    };

const REORDER_DEBOUNCE_MS = 600;
const QUICK_MUTATION_DEBOUNCE_MS = 400;

function readStoredSearchEngineSelection(): string | null {
  try {
    return window.localStorage.getItem(SEARCH_ENGINE_STORAGE_KEY);
  } catch {
    return null;
  }
}

function clearStoredSearchEngineSelection(): void {
  try {
    window.localStorage.removeItem(SEARCH_ENGINE_STORAGE_KEY);
  } catch {
    // 忽略存储访问受限异常
  }
}

function isSearchEngineEqual(a: SearchEngine, b: SearchEngine): boolean {
  return (
    a.id === b.id &&
    a.name === b.name &&
    a.searchUrlTemplate === b.searchUrlTemplate &&
    a.placeholder === b.placeholder
  );
}

export function useSearchEnginesSettings() {
  const dispatch = useDispatch();
  const items = useSelector(selectEffectiveSearchEngines);
  const rawItems = useSelector(selectUserSearchEngines);
  const hasCustom = useSelector(selectHasCustomSearchEngines);

  const commitLocal = useCallback(
    (next: SearchEngine[] | undefined) => {
      dispatch(setCurrentUserSearchEngines(next));
    },
    [dispatch],
  );

  const handleSaveSuccess = useCallback(
    (saved: SearchEngine[], previous: SearchEngine[] | undefined) => {
      const previousFirstId =
        previous && previous.length > 0
          ? previous[0]?.id
          : DEFAULT_SEARCH_ENGINES[0]?.id;
      const nextFirstId = saved[0]?.id;
      const storedId = readStoredSearchEngineSelection();
      const storedRemoved =
        storedId !== null && !saved.some((engine) => engine.id === storedId);

      if (nextFirstId !== previousFirstId || storedRemoved) {
        clearStoredSearchEngineSelection();
      }
    },
    [],
  );

  const { isSyncing, saveList, resetList } =
    usePreferenceListSync<SearchEngine>({
      rawItems,
      commitLocal,
      persistRemote: updateCurrentUserSearchEngines,
      resetRemote: resetCurrentUserSearchEngines,
      isItemEqual: isSearchEngineEqual,
      onSaveSuccess: handleSaveSuccess,
      saveErrorFallback: '保存搜索引擎配置失败，已恢复原配置',
      resetErrorFallback: '恢复默认搜索引擎失败，请稍后重试',
    });

  const availablePresets = useMemo(() => {
    const existingIds = new Set(items.map((item) => item.id));
    const existingTemplates = new Set(
      items.map((item) => item.searchUrlTemplate.trim().toLowerCase()),
    );
    return PRESET_SEARCH_ENGINES.filter(
      (preset) =>
        !existingIds.has(preset.id) &&
        !existingTemplates.has(preset.searchUrlTemplate.trim().toLowerCase()),
    );
  }, [items]);

  const canAddMore = items.length < MAX_SEARCH_ENGINES;
  const canDelete = items.length > MIN_SEARCH_ENGINES;

  const addSearchEngine = useCallback(
    (draft: SearchEngineDraft): SearchEngineMutationResult => {
      if (items.length >= MAX_SEARCH_ENGINES) {
        return {
          ok: false,
          message: `最多支持配置 ${MAX_SEARCH_ENGINES} 个搜索引擎`,
        };
      }

      const validation: SearchEngineValidationResult =
        validateSearchEngineDraft(draft);
      if (!validation.valid) {
        return {
          ok: false,
          field: validation.field,
          message: validation.message,
        };
      }

      const existingIds = new Set(items.map((item) => item.id));
      const newEngine: SearchEngine = {
        id: generatePreferenceId('se', existingIds),
        name: validation.value.name,
        searchUrlTemplate: validation.value.searchUrlTemplate,
        placeholder: validation.value.placeholder,
      };

      const started = saveList(
        [...items, newEngine],
        `已添加「${newEngine.name}」`,
      );
      if (!started) {
        return { ok: false, message: '请先登录后再保存配置' };
      }
      return { ok: true };
    },
    [items, saveList],
  );

  const addPresetSearchEngine = useCallback(
    (preset: SearchEngine): boolean => {
      if (items.length >= MAX_SEARCH_ENGINES) {
        toast.error(`最多支持配置 ${MAX_SEARCH_ENGINES} 个搜索引擎`);
        return false;
      }
      if (items.some((item) => item.id === preset.id)) {
        return false;
      }
      return saveList([...items, preset], `已添加「${preset.name}」`, {
        debounceMs: QUICK_MUTATION_DEBOUNCE_MS,
      });
    },
    [items, saveList],
  );

  const updateSearchEngine = useCallback(
    (id: string, draft: SearchEngineDraft): SearchEngineMutationResult => {
      const validation = validateSearchEngineDraft(draft);
      if (!validation.valid) {
        return {
          ok: false,
          field: validation.field,
          message: validation.message,
        };
      }

      const index = items.findIndex((item) => item.id === id);
      if (index === -1) {
        return { ok: false, message: '未找到要编辑的搜索引擎' };
      }

      const current = items[index];
      if (
        current.name === validation.value.name &&
        current.searchUrlTemplate === validation.value.searchUrlTemplate &&
        current.placeholder === validation.value.placeholder
      ) {
        return { ok: true };
      }

      const next = items.map((item) =>
        item.id === id
          ? {
              ...item,
              name: validation.value.name,
              searchUrlTemplate: validation.value.searchUrlTemplate,
              placeholder: validation.value.placeholder,
            }
          : item,
      );

      const started = saveList(next, `已更新「${validation.value.name}」`);
      if (!started) {
        return { ok: false, message: '请先登录后再保存配置' };
      }
      return { ok: true };
    },
    [items, saveList],
  );

  const removeSearchEngine = useCallback(
    (id: string) => {
      if (items.length <= MIN_SEARCH_ENGINES) {
        toast.info('至少保留 1 个搜索引擎');
        return;
      }
      const target = items.find((item) => item.id === id);
      if (!target) {
        return;
      }
      const next = items.filter((item) => item.id !== id);
      saveList(next, `已删除「${target.name}」`, {
        debounceMs: QUICK_MUTATION_DEBOUNCE_MS,
      });
    },
    [items, saveList],
  );

  const reorderSearchEngines = useCallback(
    (fromIndex: number, toIndex: number) => {
      if (
        fromIndex === toIndex ||
        fromIndex < 0 ||
        toIndex < 0 ||
        fromIndex >= items.length ||
        toIndex >= items.length
      ) {
        return;
      }
      const next = moveItem(items, fromIndex, toIndex);
      saveList(next, undefined, { debounceMs: REORDER_DEBOUNCE_MS });
    },
    [items, saveList],
  );

  const resetToDefault = useCallback(async () => {
    const ok = await resetList('已恢复默认搜索引擎');
    if (ok) {
      clearStoredSearchEngineSelection();
    }
    return ok;
  }, [resetList]);

  return {
    items,
    hasCustom,
    canAddMore,
    canDelete,
    availablePresets,
    isSyncing,
    addSearchEngine,
    addPresetSearchEngine,
    updateSearchEngine,
    removeSearchEngine,
    reorderSearchEngines,
    resetToDefault,
  };
}
