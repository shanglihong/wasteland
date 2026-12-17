import { useCallback, useMemo } from 'react';
import { useDispatch, useSelector } from 'react-redux';
import { toast } from '@/shared/ui';
import {
  MAX_QUICK_LINKS,
  PRESET_QUICK_LINKS,
  type QuickLinkItem,
} from '@/entities/quick-link';
import {
  resetCurrentUserQuickLinks,
  selectEffectiveQuickLinks,
  selectHasCustomQuickLinks,
  selectUserQuickLinks,
  setCurrentUserQuickLinks,
  updateCurrentUserQuickLinks,
} from '@/entities/user';
import { generatePreferenceId, moveItem } from '../lib/reorder';
import {
  validateQuickLinkDraft,
  type QuickLinkDraft,
  type QuickLinkValidationResult,
} from '../lib/validation';
import { usePreferenceListSync } from './usePreferenceListSync';

export type QuickLinkMutationResult =
  | { ok: true }
  | { ok: false; field?: 'name' | 'url'; message: string };

const REORDER_DEBOUNCE_MS = 600;
const QUICK_MUTATION_DEBOUNCE_MS = 400;

function normalizeCompareUrl(rawUrl: string): string {
  return rawUrl.trim().replace(/\/+$/, '').toLowerCase();
}

function isQuickLinkEqual(a: QuickLinkItem, b: QuickLinkItem): boolean {
  return a.id === b.id && a.name === b.name && a.url === b.url;
}

export function useQuickLinksSettings() {
  const dispatch = useDispatch();
  const items = useSelector(selectEffectiveQuickLinks);
  const rawItems = useSelector(selectUserQuickLinks);
  const hasCustom = useSelector(selectHasCustomQuickLinks);

  const commitLocal = useCallback(
    (next: QuickLinkItem[] | undefined) => {
      dispatch(setCurrentUserQuickLinks(next));
    },
    [dispatch],
  );

  const { isSyncing, saveList, resetList } =
    usePreferenceListSync<QuickLinkItem>({
      rawItems,
      commitLocal,
      persistRemote: updateCurrentUserQuickLinks,
      resetRemote: resetCurrentUserQuickLinks,
      isItemEqual: isQuickLinkEqual,
      saveErrorFallback: '保存快捷入口失败，已恢复原配置',
      resetErrorFallback: '恢复默认快捷入口失败，请稍后重试',
    });

  const availablePresets = useMemo(() => {
    const existingIds = new Set(items.map((item) => item.id));
    const existingUrls = new Set(
      items.map((item) => normalizeCompareUrl(item.url)),
    );
    return PRESET_QUICK_LINKS.filter(
      (preset) =>
        !existingIds.has(preset.id) &&
        !existingUrls.has(normalizeCompareUrl(preset.url)),
    );
  }, [items]);

  const canAddMore = items.length < MAX_QUICK_LINKS;

  const addQuickLink = useCallback(
    (draft: QuickLinkDraft): QuickLinkMutationResult => {
      if (items.length >= MAX_QUICK_LINKS) {
        return {
          ok: false,
          message: `最多支持配置 ${MAX_QUICK_LINKS} 个快捷入口`,
        };
      }

      const validation: QuickLinkValidationResult =
        validateQuickLinkDraft(draft);
      if (!validation.valid) {
        return {
          ok: false,
          field: validation.field,
          message: validation.message,
        };
      }

      const existingIds = new Set(items.map((item) => item.id));
      const newItem: QuickLinkItem = {
        id: generatePreferenceId('ql', existingIds),
        name: validation.value.name,
        url: validation.value.url,
      };

      const started = saveList([...items, newItem], `已添加「${newItem.name}」`);
      if (!started) {
        return { ok: false, message: '请先登录后再保存配置' };
      }
      return { ok: true };
    },
    [items, saveList],
  );

  const addPresetQuickLink = useCallback(
    (preset: QuickLinkItem): boolean => {
      if (items.length >= MAX_QUICK_LINKS) {
        toast.error(`最多支持配置 ${MAX_QUICK_LINKS} 个快捷入口`);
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

  const updateQuickLink = useCallback(
    (id: string, draft: QuickLinkDraft): QuickLinkMutationResult => {
      const validation = validateQuickLinkDraft(draft);
      if (!validation.valid) {
        return {
          ok: false,
          field: validation.field,
          message: validation.message,
        };
      }

      const index = items.findIndex((item) => item.id === id);
      if (index === -1) {
        return { ok: false, message: '未找到要编辑的快捷入口' };
      }

      const current = items[index];
      if (
        current.name === validation.value.name &&
        current.url === validation.value.url
      ) {
        return { ok: true };
      }

      const next = items.map((item) =>
        item.id === id
          ? {
              ...item,
              name: validation.value.name,
              url: validation.value.url,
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

  const removeQuickLink = useCallback(
    (id: string) => {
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

  const reorderQuickLinks = useCallback(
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

  const resetToDefault = useCallback(() => {
    return resetList('已恢复默认快捷入口');
  }, [resetList]);

  return {
    items,
    hasCustom,
    canAddMore,
    availablePresets,
    isSyncing,
    addQuickLink,
    addPresetQuickLink,
    updateQuickLink,
    removeQuickLink,
    reorderQuickLinks,
    resetToDefault,
  };
}
