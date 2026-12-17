import React, { useEffect, useId, useMemo, useRef, useState } from 'react';
import { replaceSearchQueryPlaceholder } from '@/shared/config';
import {
  EngineIcon,
  MAX_SEARCH_ENGINES,
  SEARCH_ENGINE_NAME_MAX_LENGTH,
  SEARCH_ENGINE_PLACEHOLDER_MAX_LENGTH,
  SEARCH_ENGINE_URL_MAX_LENGTH,
  SEARCH_QUERY_PLACEHOLDER,
  type SearchEngine,
} from '@/entities/search-engine';
import {
  normalizeHttpUrlInput,
  type SearchEngineDraft,
} from '../lib/validation';
import { useListDragSort } from '../model/useListDragSort';
import { useSearchEnginesSettings } from '../model/useSearchEnginesSettings';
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

interface FormErrorState {
  field?: 'name' | 'searchUrlTemplate' | 'placeholder';
  message: string;
}

const EMPTY_DRAFT: SearchEngineDraft = {
  name: '',
  searchUrlTemplate: '',
  placeholder: '',
};

interface SearchEngineFormProps {
  mode: 'add' | 'edit';
  initialDraft: SearchEngineDraft;
  onSubmit: (draft: SearchEngineDraft) => {
    ok: boolean;
    field?: 'name' | 'searchUrlTemplate' | 'placeholder';
    message?: string;
  };
  onCancel: () => void;
}

const SearchEngineForm: React.FC<SearchEngineFormProps> = ({
  mode,
  initialDraft,
  onSubmit,
  onCancel,
}) => {
  const [draft, setDraft] = useState<SearchEngineDraft>(initialDraft);
  const [error, setError] = useState<FormErrorState | null>(null);

  const idPrefix = useId();
  const nameInputRef = useRef<HTMLInputElement>(null);
  const templateInputRef = useRef<HTMLInputElement>(null);
  const placeholderInputRef = useRef<HTMLInputElement>(null);

  useEffect(() => {
    nameInputRef.current?.focus();
  }, []);

  const previewUrl = useMemo(() => {
    const normalized = normalizeHttpUrlInput(draft.searchUrlTemplate);
    if (!normalized || !normalized.includes(SEARCH_QUERY_PLACEHOLDER)) {
      return null;
    }
    const sample = replaceSearchQueryPlaceholder(normalized, 'wasteland');
    try {
      const parsed = new URL(sample);
      if (parsed.protocol === 'http:' || parsed.protocol === 'https:') {
        return sample;
      }
    } catch {
      return null;
    }
    return null;
  }, [draft.searchUrlTemplate]);

  const handleInsertQueryToken = () => {
    const input = templateInputRef.current;
    const current = draft.searchUrlTemplate;
    if (current.includes(SEARCH_QUERY_PLACEHOLDER)) {
      input?.focus();
      return;
    }

    const start = input?.selectionStart ?? current.length;
    const end = input?.selectionEnd ?? current.length;
    const nextValue =
      current.slice(0, start) + SEARCH_QUERY_PLACEHOLDER + current.slice(end);
    setDraft((prev) => ({ ...prev, searchUrlTemplate: nextValue }));
    if (error) {
      setError(null);
    }

    window.requestAnimationFrame(() => {
      if (!input) {
        return;
      }
      input.focus();
      const cursor = start + SEARCH_QUERY_PLACEHOLDER.length;
      input.setSelectionRange(cursor, cursor);
    });
  };

  const handleSubmit = (event: React.FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    const result = onSubmit(draft);
    if (!result.ok) {
      setError({
        field: result.field,
        message: result.message || '请检查输入内容',
      });
      if (result.field === 'searchUrlTemplate') {
        templateInputRef.current?.focus();
      } else if (result.field === 'placeholder') {
        placeholderInputRef.current?.focus();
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
  const placeholderId = `${idPrefix}-placeholder`;
  const templateId = `${idPrefix}-template`;
  const errorId = `${idPrefix}-error`;

  return (
    <form
      className={`pref-form-card${mode === 'edit' ? ' pref-form-card--inline' : ''}`}
      onSubmit={handleSubmit}
      onKeyDown={handleKeyDown}
      noValidate
    >
      {mode === 'add' && (
        <div className="pref-form-head">
          <h3 className="pref-form-title">添加搜索引擎</h3>
        </div>
      )}

      <div className="pref-form-grid pref-form-grid--equal">
        <div className="pref-field">
          <label htmlFor={nameId} className="pref-field-label">
            引擎名称
          </label>
          <input
            ref={nameInputRef}
            id={nameId}
            type="text"
            className={`pref-input${error?.field === 'name' ? ' is-invalid' : ''}`}
            value={draft.name}
            maxLength={SEARCH_ENGINE_NAME_MAX_LENGTH}
            placeholder="例如：MDN"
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
          <label htmlFor={placeholderId} className="pref-field-label">
            搜索提示语（选填）
          </label>
          <input
            ref={placeholderInputRef}
            id={placeholderId}
            type="text"
            className={`pref-input${error?.field === 'placeholder' ? ' is-invalid' : ''}`}
            value={draft.placeholder}
            maxLength={SEARCH_ENGINE_PLACEHOLDER_MAX_LENGTH}
            placeholder="留空则默认「使用 名称 搜索...」"
            autoComplete="off"
            aria-invalid={error?.field === 'placeholder'}
            aria-describedby={
              error?.field === 'placeholder' ? errorId : undefined
            }
            onChange={(event) => {
              setDraft((prev) => ({
                ...prev,
                placeholder: event.target.value,
              }));
              if (error) {
                setError(null);
              }
            }}
          />
        </div>

        <div className="pref-field pref-field--full">
          <div className="pref-field-label-row">
            <label htmlFor={templateId} className="pref-field-label">
              搜索链接模板
            </label>
            <button
              type="button"
              className="pref-inline-chip-btn"
              onClick={handleInsertQueryToken}
              title={`在搜索链接中插入关键词占位符 ${SEARCH_QUERY_PLACEHOLDER}`}
            >
              插入 {SEARCH_QUERY_PLACEHOLDER}
            </button>
          </div>
          <input
            ref={templateInputRef}
            id={templateId}
            type="url"
            className={`pref-input pref-input--mono${error?.field === 'searchUrlTemplate' ? ' is-invalid' : ''}`}
            value={draft.searchUrlTemplate}
            maxLength={SEARCH_ENGINE_URL_MAX_LENGTH}
            placeholder="https://developer.mozilla.org/zh-CN/search?q={query}"
            autoComplete="off"
            spellCheck={false}
            aria-invalid={error?.field === 'searchUrlTemplate'}
            aria-describedby={
              error?.field === 'searchUrlTemplate' ? errorId : undefined
            }
            onChange={(event) => {
              setDraft((prev) => ({
                ...prev,
                searchUrlTemplate: event.target.value,
              }));
              if (error) {
                setError(null);
              }
            }}
          />
          {previewUrl ? (
            <p className="pref-field-hint" title={previewUrl}>
              示例：{previewUrl}
            </p>
          ) : (
            <p className="pref-field-hint">
              使用 {SEARCH_QUERY_PLACEHOLDER} 代表搜索关键词所在位置
            </p>
          )}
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

export const SearchEnginesSettingsPanel: React.FC = () => {
  const {
    items,
    hasCustom,
    canAddMore,
    canDelete,
    missingPresets,
    isSyncing,
    notice,
    addSearchEngine,
    addPresetSearchEngine,
    updateSearchEngine,
    removeSearchEngine,
    reorderSearchEngines,
    resetToDefault,
  } = useSearchEnginesSettings();

  const [isAdding, setIsAdding] = useState(false);
  const [editingId, setEditingId] = useState<string | null>(null);
  const [confirmReset, setConfirmReset] = useState(false);

  const dragSort = useListDragSort({
    disabled: editingId !== null,
    itemCount: items.length,
    onReorder: reorderSearchEngines,
  });

  const handleOpenAdd = () => {
    setEditingId(null);
    setConfirmReset(false);
    setIsAdding(true);
  };

  const handleStartEdit = (engine: SearchEngine) => {
    setIsAdding(false);
    setConfirmReset(false);
    setEditingId(engine.id);
  };

  const handleAddSubmit = (draft: SearchEngineDraft) => {
    const result = addSearchEngine(draft);
    if (result.ok) {
      setIsAdding(false);
    }
    return result;
  };

  const handleEditSubmit = (id: string, draft: SearchEngineDraft) => {
    const result = updateSearchEngine(id, draft);
    if (result.ok) {
      setEditingId(null);
    }
    return result;
  };

  const handleConfirmReset = async () => {
    const ok = await resetToDefault();
    if (ok) {
      setConfirmReset(false);
      setIsAdding(false);
      setEditingId(null);
    }
  };

  return (
    <div className="pref-panel">
      <div className="pref-toolbar">
        <div className="pref-toolbar-meta">
          <span>
            共 {items.length} / {MAX_SEARCH_ENGINES} 个引擎，拖动至首位即为默认引擎
          </span>
          {isSyncing && <span className="pref-sync-badge">正在同步...</span>}
        </div>

        <div className="pref-toolbar-actions">
          {hasCustom && !confirmReset && (
            <button
              type="button"
              className="pref-btn pref-btn--ghost"
              onClick={() => {
                setConfirmReset(true);
                setIsAdding(false);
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
            className="pref-btn pref-btn--primary"
            onClick={handleOpenAdd}
            disabled={!canAddMore || isAdding}
            title={
              canAddMore
                ? '添加自定义搜索引擎'
                : `已达上限 ${MAX_SEARCH_ENGINES} 个`
            }
          >
            <PlusIcon />
            <span>添加引擎</span>
          </button>
        </div>
      </div>

      {confirmReset && (
        <div className="pref-confirm-bar" role="region" aria-label="恢复默认确认">
          <span className="pref-confirm-text">
            恢复默认将清空当前自定义搜索引擎并还原为系统预设，确认继续？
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

      {isAdding && (
        <SearchEngineForm
          mode="add"
          initialDraft={EMPTY_DRAFT}
          onSubmit={handleAddSubmit}
          onCancel={() => setIsAdding(false)}
        />
      )}

      <ul className="pref-list" aria-label="搜索引擎列表">
        {items.map((engine, index) => {
          const isEditing = editingId === engine.id;
          const dragProps = dragSort.getItemDragProps(index);
          const dragClass = dragSort.getItemDragClassName(index);

          return (
            <li
              key={engine.id}
              className={`pref-item${isEditing ? ' is-editing' : ''}${dragClass}`}
              {...dragProps}
            >
              {isEditing ? (
                <SearchEngineForm
                  mode="edit"
                  initialDraft={{
                    name: engine.name,
                    searchUrlTemplate: engine.searchUrlTemplate,
                    placeholder: engine.placeholder,
                  }}
                  onSubmit={(draft) => handleEditSubmit(engine.id, draft)}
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
                    <EngineIcon engine={engine} size={20} />
                  </span>

                  <div className="pref-item-main">
                    <div className="pref-item-title-row">
                      <span className="pref-item-name">{engine.name}</span>
                      {index === 0 && (
                        <span className="pref-default-tag">默认</span>
                      )}
                    </div>
                    <span
                      className="pref-item-sub"
                      title={engine.searchUrlTemplate}
                    >
                      {engine.searchUrlTemplate}
                    </span>
                  </div>

                  <div className="pref-item-actions">
                    <button
                      type="button"
                      className="pref-icon-btn"
                      onClick={() => reorderSearchEngines(index, index - 1)}
                      disabled={index === 0}
                      aria-label={`上移 ${engine.name}`}
                      title="上移"
                    >
                      <ArrowUpIcon />
                    </button>
                    <button
                      type="button"
                      className="pref-icon-btn"
                      onClick={() => reorderSearchEngines(index, index + 1)}
                      disabled={index === items.length - 1}
                      aria-label={`下移 ${engine.name}`}
                      title="下移"
                    >
                      <ArrowDownIcon />
                    </button>
                    <button
                      type="button"
                      className="pref-icon-btn"
                      onClick={() => handleStartEdit(engine)}
                      aria-label={`编辑 ${engine.name}`}
                      title="编辑"
                    >
                      <EditIcon />
                    </button>
                    <button
                      type="button"
                      className="pref-icon-btn pref-icon-btn--danger"
                      onClick={() => removeSearchEngine(engine.id)}
                      disabled={!canDelete}
                      aria-label={`删除 ${engine.name}`}
                      title={canDelete ? '删除' : '至少保留 1 个搜索引擎'}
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

      {missingPresets.length > 0 && canAddMore && (
        <div className="pref-presets">
          <span className="pref-presets-label">快速添加内置搜索引擎</span>
          <div className="pref-presets-list">
            {missingPresets.map((preset) => (
              <button
                key={preset.id}
                type="button"
                className="pref-preset-chip"
                onClick={() => addPresetSearchEngine(preset)}
              >
                <EngineIcon engine={preset} size={14} />
                <span>+ {preset.name}</span>
              </button>
            ))}
          </div>
        </div>
      )}

      {notice && (
        <div
          role={notice.tone === 'error' ? 'alert' : 'status'}
          aria-live={notice.tone === 'error' ? 'assertive' : 'polite'}
          className={`pref-notice pref-notice--${notice.tone}`}
        >
          {notice.message}
        </div>
      )}
    </div>
  );
};
