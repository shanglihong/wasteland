import React, { useEffect, useId, useMemo, useRef, useState } from 'react';
import { CheckIcon, CloseIcon, PlusIcon, SearchIcon, toast } from '@/shared/ui';
import {
  MAX_SHELF_TAGS,
  MAX_TAG_NAME_LENGTH,
  createShelfTagApi,
  syncShelfTags,
  type ShelfTag,
} from '@/entities/bookshelf';
import { useBookshelfErrorHandler } from '../model/useBookshelfErrorHandler';
import './TagMultiSelect.css';

export interface TagMultiSelectProps {
  tags: readonly ShelfTag[];
  selectedTagIds: readonly string[];
  onChange: (nextTagIds: string[]) => void;
  onTagCreated?: (tag: ShelfTag) => void;
  placeholder?: string;
  compact?: boolean;
  autoFocus?: boolean;
  ariaLabel?: string;
}

type OptionEntry =
  | { kind: 'tag'; tag: ShelfTag; selected: boolean }
  | { kind: 'create'; name: string };

export const TagMultiSelect: React.FC<TagMultiSelectProps> = ({
  tags,
  selectedTagIds,
  onChange,
  onTagCreated,
  placeholder = '搜索或新建标签...',
  compact = false,
  autoFocus = false,
  ariaLabel = '选择书架标签',
}) => {
  const listboxId = useId();
  const inputRef = useRef<HTMLInputElement>(null);
  const handleBookshelfError = useBookshelfErrorHandler();

  const [query, setQuery] = useState('');
  const [activeIndex, setActiveIndex] = useState(0);
  const [isCreating, setIsCreating] = useState(false);

  const isTagLimitReached = tags.length >= MAX_SHELF_TAGS;

  useEffect(() => {
    if (!autoFocus) {
      return;
    }
    const frameId = window.requestAnimationFrame(() => {
      inputRef.current?.focus();
    });
    return () => {
      window.cancelAnimationFrame(frameId);
    };
  }, [autoFocus]);

  const selectedSet = useMemo(
    () => new Set(selectedTagIds),
    [selectedTagIds],
  );

  const selectedTags = useMemo(() => {
    const map = new Map(tags.map((tag) => [tag.id, tag]));
    const resolved: ShelfTag[] = [];
    for (const id of selectedTagIds) {
      const tag = map.get(id);
      if (tag) {
        resolved.push(tag);
      }
    }
    return resolved;
  }, [tags, selectedTagIds]);

  const trimmedQuery = query.trim();
  const lowerQuery = trimmedQuery.toLowerCase();

  const options = useMemo<OptionEntry[]>(() => {
    const matchedTags = tags.filter((tag) =>
      lowerQuery ? tag.name.toLowerCase().includes(lowerQuery) : true,
    );

    const hasExactMatch =
      trimmedQuery.length > 0 &&
      tags.some((tag) => tag.name.toLowerCase() === lowerQuery);

    const entries: OptionEntry[] = matchedTags.map((tag) => ({
      kind: 'tag',
      tag,
      selected: selectedSet.has(tag.id),
    }));

    if (
      !isTagLimitReached &&
      trimmedQuery.length > 0 &&
      trimmedQuery.length <= MAX_TAG_NAME_LENGTH &&
      !hasExactMatch
    ) {
      entries.push({ kind: 'create', name: trimmedQuery });
    }

    return entries;
  }, [tags, lowerQuery, trimmedQuery, selectedSet, isTagLimitReached]);

  useEffect(() => {
    setActiveIndex(0);
  }, [trimmedQuery, options.length]);

  const toggleTagId = (tagId: string) => {
    if (selectedSet.has(tagId)) {
      onChange(selectedTagIds.filter((id) => id !== tagId));
    } else {
      onChange([...selectedTagIds, tagId]);
    }
  };

  const handleCreateAndSelect = async (name: string) => {
    if (isCreating || isTagLimitReached) {
      return;
    }
    setIsCreating(true);
    try {
      const created = await createShelfTagApi(name);
      syncShelfTags([...tags, created]);
      onTagCreated?.(created);
      if (!selectedSet.has(created.id)) {
        onChange([...selectedTagIds, created.id]);
      }
      setQuery('');
      toast.success(`已创建并添加标签「${created.name}」`);
      inputRef.current?.focus();
    } catch (err: unknown) {
      toast.error(
        handleBookshelfError(err, '创建标签失败，请稍后重试').message,
      );
    } finally {
      setIsCreating(false);
    }
  };

  const handleSelectOption = (entry: OptionEntry) => {
    if (entry.kind === 'tag') {
      toggleTagId(entry.tag.id);
      return;
    }
    void handleCreateAndSelect(entry.name);
  };

  const handleInputKeyDown = (event: React.KeyboardEvent<HTMLInputElement>) => {
    if (event.key === 'ArrowDown') {
      if (options.length === 0) {
        return;
      }
      event.preventDefault();
      setActiveIndex((prev) => (prev + 1) % options.length);
      return;
    }

    if (event.key === 'ArrowUp') {
      if (options.length === 0) {
        return;
      }
      event.preventDefault();
      setActiveIndex((prev) => (prev - 1 + options.length) % options.length);
      return;
    }

    if (event.key === 'Enter') {
      const target = options[activeIndex];
      if (!target) {
        return;
      }
      event.preventDefault();
      handleSelectOption(target);
      return;
    }

    if (
      event.key === 'Backspace' &&
      query.length === 0 &&
      selectedTags.length > 0
    ) {
      event.preventDefault();
      const last = selectedTags[selectedTags.length - 1];
      if (last) {
        toggleTagId(last.id);
      }
    }
  };

  return (
    <div className={`tag-multi-select${compact ? ' is-compact' : ''}`}>
      {selectedTags.length > 0 && (
        <div className="tag-multi-selected" aria-label="已选标签">
          {selectedTags.map((tag) => (
            <span
              key={tag.id}
              className={`tag-multi-chip shelf-tag-tone--${tag.tone}`}
            >
              <span className="tag-multi-chip-text" title={tag.name}>
                {tag.name}
              </span>
              <button
                type="button"
                className="tag-multi-chip-remove"
                onClick={() => toggleTagId(tag.id)}
                aria-label={`移除标签 ${tag.name}`}
                title="移除"
              >
                <CloseIcon size={10} strokeWidth={1.8} />
              </button>
            </span>
          ))}
        </div>
      )}

      <div className="tag-multi-search-box">
        <SearchIcon className="tag-multi-search-icon" />
        <input
          ref={inputRef}
          type="text"
          role="combobox"
          aria-expanded="true"
          aria-controls={listboxId}
          aria-autocomplete="list"
          aria-label={ariaLabel}
          className="tag-multi-search-input"
          value={query}
          onChange={(event) => setQuery(event.target.value)}
          onKeyDown={handleInputKeyDown}
          placeholder={placeholder}
        />
        {query && (
          <button
            type="button"
            className="tag-multi-search-clear"
            onClick={() => {
              setQuery('');
              inputRef.current?.focus();
            }}
            aria-label="清空搜索"
            title="清空"
          >
            <CloseIcon size={11} />
          </button>
        )}
      </div>

      <div
        id={listboxId}
        role="listbox"
        aria-multiselectable="true"
        aria-label={ariaLabel}
        className="tag-multi-options"
      >
        {options.length === 0 ? (
          <div className="tag-multi-empty">
            {trimmedQuery.length > MAX_TAG_NAME_LENGTH
              ? `标签名称请控制在 ${MAX_TAG_NAME_LENGTH} 个字以内`
              : isTagLimitReached && trimmedQuery.length > 0
                ? `标签已达 ${MAX_SHELF_TAGS} 个上限，无法继续新建`
                : '暂无标签，输入名称回车新建'}
          </div>
        ) : (
          options.map((entry, index) => {
            const isHighlighted = index === activeIndex;
            if (entry.kind === 'create') {
              return (
                <button
                  key={`create-${entry.name}`}
                  type="button"
                  role="option"
                  aria-selected={false}
                  disabled={isCreating}
                  className={`tag-multi-option tag-multi-option--create${isHighlighted ? ' is-highlighted' : ''}`}
                  onMouseEnter={() => setActiveIndex(index)}
                  onClick={() => {
                    void handleCreateAndSelect(entry.name);
                  }}
                >
                  <PlusIcon className="tag-multi-create-icon" />
                  <span className="tag-multi-option-text">
                    {isCreating ? `正在创建「${entry.name}」...` : `创建「${entry.name}」`}
                  </span>
                </button>
              );
            }

            return (
              <button
                key={entry.tag.id}
                type="button"
                role="option"
                aria-selected={entry.selected}
                className={`tag-multi-option shelf-tag-tone--${entry.tag.tone}${entry.selected ? ' is-selected' : ''}${isHighlighted ? ' is-highlighted' : ''}`}
                onMouseEnter={() => setActiveIndex(index)}
                onClick={() => toggleTagId(entry.tag.id)}
              >
                <span
                  className={`tag-multi-checkbox${entry.selected ? ' is-checked' : ''}`}
                  aria-hidden="true"
                >
                  {entry.selected && <CheckIcon size={11} strokeWidth={2} />}
                </span>
                <span className="tag-multi-option-pill" title={entry.tag.name}>
                  {entry.tag.name}
                </span>
              </button>
            );
          })
        )}
      </div>
    </div>
  );
};
