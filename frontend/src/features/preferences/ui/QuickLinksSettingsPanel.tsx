import React, { useEffect, useId, useRef, useState } from 'react';
import {
  MAX_QUICK_LINKS,
  QUICK_LINK_NAME_MAX_LENGTH,
  QUICK_LINK_URL_MAX_LENGTH,
  SiteIcon,
  getQuickLinkHostname,
  type QuickLinkItem,
} from '@/entities/quick-link';
import {
  validateQuickLinkDraft,
  type QuickLinkDraft,
} from '../lib/validation';
import { useListDragSort } from '../model/useListDragSort';
import { useQuickLinksSettings } from '../model/useQuickLinksSettings';
import {
  ArrowDownIcon,
  ArrowUpIcon,
  EditIcon,
  GripIcon,
  PlusIcon,
  ResetIcon,
  TrashIcon,
} from './PreferenceIcons';
import './PreferencesPanel.css';

type AddMode = 'presets' | 'custom';

interface FormErrorState {
  field?: 'name' | 'url';
  message: string;
}

const EMPTY_DRAFT: QuickLinkDraft = {
  name: '',
  url: '',
};

interface QuickLinkFormProps {
  mode: 'add' | 'edit';
  initialDraft: QuickLinkDraft;
  onSubmit: (draft: QuickLinkDraft) => {
    ok: boolean;
    field?: 'name' | 'url';
    message?: string;
  };
  onCancel: () => void;
}

const QuickLinkForm: React.FC<QuickLinkFormProps> = ({
  mode,
  initialDraft,
  onSubmit,
  onCancel,
}) => {
  const [draft, setDraft] = useState<QuickLinkDraft>(initialDraft);
  const [error, setError] = useState<FormErrorState | null>(null);

  const idPrefix = useId();
  const nameInputRef = useRef<HTMLInputElement>(null);
  const urlInputRef = useRef<HTMLInputElement>(null);

  useEffect(() => {
    nameInputRef.current?.focus();
  }, []);

  const handleUrlBlur = () => {
    if (!draft.url.trim()) {
      return;
    }
    const check = validateQuickLinkDraft({
      name: draft.name.trim() || 'site',
      url: draft.url,
    });
    if (!check.valid && check.field === 'url') {
      setError({ field: 'url', message: check.message });
    }
  };

  const handleSubmit = (event: React.FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    const result = onSubmit(draft);
    if (!result.ok) {
      setError({
        field: result.field,
        message: result.message || '请检查输入内容',
      });
      if (result.field === 'url') {
        urlInputRef.current?.focus();
      } else {
        nameInputRef.current?.focus();
      }
      return;
    }
    setError(null);
  };

  const handleKeyDown = (event: React.KeyboardEvent<HTMLFormElement>) => {
    if (event.key === 'Escape') {
      event.preventDefault();
      onCancel();
    }
  };

  const nameId = `${idPrefix}-name`;
  const urlId = `${idPrefix}-url`;
  const errorId = `${idPrefix}-error`;

  return (
    <form
      className={`pref-form${mode === 'edit' ? ' pref-form--inline' : ''}`}
      onSubmit={handleSubmit}
      onKeyDown={handleKeyDown}
      noValidate
    >
      <div className="pref-form-grid">
        <div className="pref-field">
          <label htmlFor={nameId} className="pref-field-label">
            网站名称
          </label>
          <input
            ref={nameInputRef}
            id={nameId}
            type="text"
            className={`pref-input${error?.field === 'name' ? ' is-invalid' : ''}`}
            value={draft.name}
            maxLength={QUICK_LINK_NAME_MAX_LENGTH}
            placeholder="例如：GitHub"
            autoComplete="off"
            aria-invalid={error?.field === 'name'}
            aria-describedby={error?.field === 'name' ? errorId : undefined}
            onChange={(event) => {
              setDraft((prev) => ({ ...prev, name: event.target.value }));
              if (error) {
                setError(null);
              }
            }}
          />
        </div>

        <div className="pref-field">
          <label htmlFor={urlId} className="pref-field-label">
            网站链接
          </label>
          <input
            ref={urlInputRef}
            id={urlId}
            type="url"
            className={`pref-input pref-input--mono${error?.field === 'url' ? ' is-invalid' : ''}`}
            value={draft.url}
            maxLength={QUICK_LINK_URL_MAX_LENGTH}
            placeholder="https://github.com（未填协议自动补全）"
            autoComplete="off"
            spellCheck={false}
            aria-invalid={error?.field === 'url'}
            aria-describedby={error?.field === 'url' ? errorId : undefined}
            onBlur={handleUrlBlur}
            onChange={(event) => {
              setDraft((prev) => ({ ...prev, url: event.target.value }));
              if (error) {
                setError(null);
              }
            }}
          />
        </div>
      </div>

      {error && (
        <p id={errorId} role="alert" className="pref-field-error">
          {error.message}
        </p>
      )}

      <div className="pref-form-footer">
        <button
          type="button"
          className="pref-btn pref-btn--ghost"
          onClick={onCancel}
        >
          取消
        </button>
        <button type="submit" className="pref-btn pref-btn--primary">
          {mode === 'add' ? '确认添加' : '保存修改'}
        </button>
      </div>
    </form>
  );
};

export const QuickLinksSettingsPanel: React.FC = () => {
  const {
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
  } = useQuickLinksSettings();

  const [isAddOpen, setIsAddOpen] = useState(false);
  const [addMode, setAddMode] = useState<AddMode>('presets');
  const [editingId, setEditingId] = useState<string | null>(null);
  const [confirmReset, setConfirmReset] = useState(false);

  useEffect(() => {
    if (!canAddMore && isAddOpen) {
      setIsAddOpen(false);
    }
  }, [canAddMore, isAddOpen]);

  useEffect(() => {
    if (isAddOpen && addMode === 'presets' && availablePresets.length === 0) {
      setAddMode('custom');
    }
  }, [addMode, availablePresets.length, isAddOpen]);

  const dragSort = useListDragSort({
    disabled: editingId !== null,
    itemCount: items.length,
    onReorder: reorderQuickLinks,
  });

  const openAddDrawer = (preferredMode?: AddMode) => {
    setEditingId(null);
    setConfirmReset(false);
    const nextMode =
      preferredMode ?? (availablePresets.length > 0 ? 'presets' : 'custom');
    setAddMode(
      nextMode === 'presets' && availablePresets.length === 0
        ? 'custom'
        : nextMode,
    );
    setIsAddOpen(true);
  };

  const handleToggleAdd = () => {
    if (isAddOpen) {
      setIsAddOpen(false);
      return;
    }
    openAddDrawer();
  };

  const handleStartEdit = (item: QuickLinkItem) => {
    setIsAddOpen(false);
    setConfirmReset(false);
    setEditingId(item.id);
  };

  const handleAddSubmit = (draft: QuickLinkDraft) => {
    const result = addQuickLink(draft);
    if (result.ok) {
      setIsAddOpen(false);
    }
    return result;
  };

  const handleEditSubmit = (id: string, draft: QuickLinkDraft) => {
    const result = updateQuickLink(id, draft);
    if (result.ok) {
      setEditingId(null);
    }
    return result;
  };

  const handleConfirmReset = async () => {
    const ok = await resetToDefault();
    if (ok) {
      setConfirmReset(false);
      setIsAddOpen(false);
      setEditingId(null);
    }
  };

  return (
    <section className="pref-panel" aria-label="快捷入口偏好">
      <header className="pref-head">
        <div className="pref-head-copy">
          <div className="pref-head-title-row">
            <h3 className="pref-head-title">快捷入口</h3>
            <span className="pref-count-pill">
              {items.length} / {MAX_QUICK_LINKS}
            </span>
            {isSyncing && <span className="pref-sync-badge">正在同步...</span>}
          </div>
          <p className="pref-head-desc">
            展示在首页搜索栏下方，拖拽可调整展示顺序，清空后首页将保持留白。
          </p>
        </div>

        <div className="pref-head-actions">
          {hasCustom && !confirmReset && (
            <button
              type="button"
              className="pref-btn pref-btn--ghost"
              onClick={() => {
                setConfirmReset(true);
                setIsAddOpen(false);
                setEditingId(null);
              }}
              disabled={isSyncing}
            >
              <ResetIcon />
              <span>恢复默认</span>
            </button>
          )}
          <button
            type="button"
            className={`pref-btn ${isAddOpen ? 'pref-btn--secondary' : 'pref-btn--primary'}`}
            onClick={handleToggleAdd}
            disabled={!canAddMore && !isAddOpen}
            aria-expanded={isAddOpen}
            title={
              canAddMore
                ? '从预设选择或自定义添加常用网站'
                : `已达上限 ${MAX_QUICK_LINKS} 项`
            }
          >
            {!isAddOpen && <PlusIcon />}
            <span>{isAddOpen ? '收起' : '添加'}</span>
          </button>
        </div>
      </header>

      {confirmReset && (
        <div className="pref-confirm-bar" role="region" aria-label="恢复默认确认">
          <span className="pref-confirm-text">
            恢复默认将还原为系统内置快捷入口，确认继续？
          </span>
          <div className="pref-confirm-actions">
            <button
              type="button"
              className="pref-btn pref-btn--ghost"
              onClick={() => setConfirmReset(false)}
              disabled={isSyncing}
            >
              取消
            </button>
            <button
              type="button"
              className="pref-btn pref-btn--danger"
              onClick={() => {
                void handleConfirmReset();
              }}
              disabled={isSyncing}
            >
              确认恢复
            </button>
          </div>
        </div>
      )}

      {isAddOpen && (
        <div
          className="pref-add-drawer"
          onKeyDown={(event) => {
            if (event.key === 'Escape') {
              event.preventDefault();
              setIsAddOpen(false);
            }
          }}
        >
          <div className="pref-add-drawer-head">
            <div
              className="pref-segmented"
              role="group"
              aria-label="添加快捷入口方式"
            >
              {availablePresets.length > 0 && (
                <button
                  type="button"
                  aria-pressed={addMode === 'presets'}
                  className={`pref-segment-btn${addMode === 'presets' ? ' is-active' : ''}`}
                  onClick={() => setAddMode('presets')}
                >
                  <span>精选预设</span>
                  <span className="pref-segment-count">
                    {availablePresets.length}
                  </span>
                </button>
              )}
              <button
                type="button"
                aria-pressed={addMode === 'custom'}
                className={`pref-segment-btn${addMode === 'custom' ? ' is-active' : ''}`}
                onClick={() => setAddMode('custom')}
              >
                <span>自定义</span>
              </button>
            </div>
          </div>

          {addMode === 'presets' && availablePresets.length > 0 ? (
            <div className="pref-presets-body">
              <p className="pref-presets-hint">
                点击直接加入列表，可连续添加多个（剩余可添加{' '}
                {MAX_QUICK_LINKS - items.length} 个）
              </p>
              <div className="pref-presets-grid">
                {availablePresets.map((preset) => (
                  <button
                    key={preset.id}
                    type="button"
                    className="pref-preset-chip"
                    onClick={() => addPresetQuickLink(preset)}
                    title={preset.url}
                  >
                    <SiteIcon site={preset} size="var(--icon-sm)" />
                    <span>+ {preset.name}</span>
                  </button>
                ))}
              </div>
            </div>
          ) : (
            <QuickLinkForm
              mode="add"
              initialDraft={EMPTY_DRAFT}
              onSubmit={handleAddSubmit}
              onCancel={() => setIsAddOpen(false)}
            />
          )}
        </div>
      )}

      {items.length === 0 ? (
        <div className="pref-empty">
          <p className="pref-empty-title">当前未配置快捷入口</p>
          <p className="pref-empty-desc">
            首页搜索栏下方将保持留白。你可以从精选预设挑选常用站点，或自定义添加链接。
          </p>
          {!isAddOpen && (
            <div className="pref-empty-actions">
              {availablePresets.length > 0 && (
                <button
                  type="button"
                  className="pref-btn pref-btn--primary"
                  onClick={() => openAddDrawer('presets')}
                >
                  从预设选择
                </button>
              )}
              <button
                type="button"
                className="pref-btn pref-btn--secondary"
                onClick={() => openAddDrawer('custom')}
              >
                自定义添加
              </button>
            </div>
          )}
        </div>
      ) : (
        <ul className="pref-list" aria-label="快捷入口列表">
          {items.map((item, index) => {
            const isEditing = editingId === item.id;
            const dragProps = dragSort.getItemDragProps(index);
            const dragClass = dragSort.getItemDragClassName(index);

            return (
              <li
                key={item.id}
                className={`pref-item${isEditing ? ' is-editing' : ''}${dragClass}`}
                {...dragProps}
              >
                {isEditing ? (
                  <QuickLinkForm
                    mode="edit"
                    initialDraft={{ name: item.name, url: item.url }}
                    onSubmit={(draft) => handleEditSubmit(item.id, draft)}
                    onCancel={() => setEditingId(null)}
                  />
                ) : (
                  <div className="pref-item-row">
                    {items.length > 1 && (
                      <span
                        className="pref-drag-handle"
                        title="按住拖拽调整顺序"
                        aria-hidden="true"
                      >
                        <GripIcon />
                      </span>
                    )}

                    <span className="pref-item-icon">
                      <SiteIcon site={item} size="var(--icon-md)" />
                    </span>

                    <div className="pref-item-main">
                      <div className="pref-item-title-row">
                        <span className="pref-item-name">{item.name}</span>
                      </div>
                      <span className="pref-item-sub" title={item.url}>
                        {getQuickLinkHostname(item.url)}
                      </span>
                    </div>

                    <div className="pref-item-actions">
                      <button
                        type="button"
                        className="pref-icon-btn"
                        onClick={() => reorderQuickLinks(index, index - 1)}
                        disabled={index === 0}
                        aria-label={`上移 ${item.name}`}
                        title="上移"
                      >
                        <ArrowUpIcon />
                      </button>
                      <button
                        type="button"
                        className="pref-icon-btn"
                        onClick={() => reorderQuickLinks(index, index + 1)}
                        disabled={index === items.length - 1}
                        aria-label={`下移 ${item.name}`}
                        title="下移"
                      >
                        <ArrowDownIcon />
                      </button>
                      <button
                        type="button"
                        className="pref-icon-btn"
                        onClick={() => handleStartEdit(item)}
                        aria-label={`编辑 ${item.name}`}
                        title="编辑"
                      >
                        <EditIcon />
                      </button>
                      <button
                        type="button"
                        className="pref-icon-btn pref-icon-btn--danger"
                        onClick={() => removeQuickLink(item.id)}
                        aria-label={`删除 ${item.name}`}
                        title="删除"
                      >
                        <TrashIcon />
                      </button>
                    </div>
                  </div>
                )}
              </li>
            );
          })}
        </ul>
      )}
    </section>
  );
};
