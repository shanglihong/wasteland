import React, { useEffect, useId, useRef, useState } from 'react';
import { isEditableElement, useDismissableLayer } from '@/shared/lib';
import { CloseIcon } from '@/shared/ui';
import {
  EngineIcon,
  buildSearchUrl,
  getSearchEnginePlaceholder,
  type SearchEngineId,
} from '@/entities/search-engine';
import { useSearchEngine } from '../model/useSearchEngine';
import './SearchBar.css';

export const SearchBar: React.FC = () => {
  const { engines, currentEngine, selectEngine } = useSearchEngine();
  const [query, setQuery] = useState('');
  const [menuOpen, setMenuOpen] = useState(false);
  const [focused, setFocused] = useState(false);

  const menuId = useId();
  const containerRef = useRef<HTMLDivElement>(null);
  const inputRef = useRef<HTMLInputElement>(null);
  const isComposingRef = useRef(false);

  // 页面加载默认聚焦搜索框
  useEffect(() => {
    inputRef.current?.focus();
  }, []);

  // 全局 / 快捷键快速聚焦搜索框（仅挂载一次）
  useEffect(() => {
    const handleShortcutKeyDown = (event: KeyboardEvent) => {
      if (
        event.key === '/' &&
        !event.metaKey &&
        !event.ctrlKey &&
        !event.altKey &&
        !isEditableElement(document.activeElement)
      ) {
        event.preventDefault();
        inputRef.current?.focus();
      }
    };

    document.addEventListener('keydown', handleShortcutKeyDown);
    return () => {
      document.removeEventListener('keydown', handleShortcutKeyDown);
    };
  }, []);

  useDismissableLayer({
    isOpen: menuOpen,
    containerRef,
    onDismiss: (restoreFocus) => {
      setMenuOpen(false);
      if (restoreFocus) {
        inputRef.current?.focus();
      }
    },
  });

  const handleSubmit = (event: React.FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (isComposingRef.current) {
      return;
    }
    const trimmed = query.trim();
    if (!trimmed) {
      inputRef.current?.focus();
      return;
    }
    const targetUrl = buildSearchUrl(currentEngine, trimmed);
    window.open(targetUrl, '_blank', 'noopener,noreferrer');
  };

  const handleSelectEngine = (engineId: SearchEngineId) => {
    selectEngine(engineId);
    setMenuOpen(false);
    inputRef.current?.focus();
  };

  const handleClear = () => {
    setQuery('');
    inputRef.current?.focus();
  };

  return (
    <div ref={containerRef} className="search-bar-wrapper">
      <form
        className={`search-bar${focused || menuOpen ? ' is-active' : ''}`}
        onSubmit={handleSubmit}
        role="search"
        aria-label="网页搜索"
      >
        <button
          type="button"
          className={`search-engine-trigger${menuOpen ? ' is-open' : ''}`}
          onClick={() => setMenuOpen((prev) => !prev)}
          aria-haspopup="listbox"
          aria-expanded={menuOpen}
          aria-controls={menuId}
          aria-label={`当前搜索引擎：${currentEngine.name}，点击切换`}
          title={`切换搜索引擎（当前：${currentEngine.name}）`}
        >
          <span className="search-engine-icon">
            <EngineIcon engine={currentEngine} size={22} />
          </span>
          <svg
            className="search-engine-chevron"
            width="10"
            height="10"
            viewBox="0 0 12 12"
            fill="none"
            aria-hidden="true"
          >
            <path
              d="M3 4.5L6 7.5L9 4.5"
              stroke="currentColor"
              strokeWidth="1.5"
              strokeLinecap="round"
              strokeLinejoin="round"
            />
          </svg>
        </button>

        <span className="search-divider" aria-hidden="true" />

        <input
          ref={inputRef}
          type="text"
          className="search-input"
          value={query}
          onChange={(event) => setQuery(event.target.value)}
          onFocus={() => setFocused(true)}
          onBlur={() => setFocused(false)}
          onCompositionStart={() => {
            isComposingRef.current = true;
          }}
          onCompositionEnd={() => {
            isComposingRef.current = false;
          }}
          placeholder={getSearchEnginePlaceholder(currentEngine)}
          aria-label="搜索关键词"
          autoComplete="off"
          spellCheck={false}
        />

        {query.length > 0 && (
          <button
            type="button"
            className="search-clear-btn"
            onClick={handleClear}
            aria-label="清空输入"
            title="清空"
          >
            <CloseIcon strokeWidth={1.5} />
          </button>
        )}

        <button
          type="submit"
          className="search-submit-btn"
          aria-label={`使用 ${currentEngine.name} 搜索`}
          title={`使用 ${currentEngine.name} 搜索`}
        >
          <svg
            width="18"
            height="18"
            viewBox="0 0 24 24"
            fill="none"
            aria-hidden="true"
          >
            <circle
              cx="11"
              cy="11"
              r="6.8"
              stroke="currentColor"
              strokeWidth="1.65"
            />
            <path
              d="M16.2 16.2L20 20"
              stroke="currentColor"
              strokeWidth="1.65"
              strokeLinecap="round"
            />
          </svg>
        </button>
      </form>

      {menuOpen && (
        <ul
          id={menuId}
          className="search-engine-menu"
          role="listbox"
          aria-label="选择搜索引擎"
        >
          {engines.map((engine) => {
            const isSelected = engine.id === currentEngine.id;
            return (
              <li key={engine.id} role="presentation">
                <button
                  type="button"
                  role="option"
                  aria-selected={isSelected}
                  className={`search-engine-option${isSelected ? ' is-selected' : ''}`}
                  onClick={() => handleSelectEngine(engine.id)}
                >
                  <span className="search-engine-option-main">
                    <EngineIcon engine={engine} size={20} />
                    <span className="search-engine-option-name">
                      {engine.name}
                    </span>
                  </span>
                  {isSelected && (
                    <svg
                      className="search-engine-check"
                      width="14"
                      height="14"
                      viewBox="0 0 16 16"
                      fill="none"
                      aria-hidden="true"
                    >
                      <path
                        d="M3.5 8.5L6.5 11.5L12.5 4.5"
                        stroke="currentColor"
                        strokeWidth="1.6"
                        strokeLinecap="round"
                        strokeLinejoin="round"
                      />
                    </svg>
                  )}
                </button>
              </li>
            );
          })}
        </ul>
      )}
    </div>
  );
};
