import React, { useEffect, useId, useLayoutEffect, useRef, useState } from 'react';
import { isSafeHttpUrl } from '@/shared/api';
import { isEditableElement, useDismissableLayer } from '@/shared/lib';
import { CloseIcon } from '@/shared/ui';
import {
  EngineIcon,
  buildSearchUrl,
  getSearchEnginePlaceholder,
  type SearchEngineId,
} from '@/entities/search-engine';
import {
  filterSearchCommands,
  isSlashTriggered,
  matchQuickInputCommand,
  type SearchCommand,
  type SearchInputCommand,
} from '../config/commands';
import { useSearchEngine } from '../model/useSearchEngine';
import './SearchBar.css';

export interface SearchBarProps {
  commands?: readonly SearchCommand[];
}

const EMPTY_COMMANDS: readonly SearchCommand[] = [];
const MAX_MULTILINE_INPUT_HEIGHT = 128;

export const SearchBar: React.FC<SearchBarProps> = ({
  commands = EMPTY_COMMANDS,
}) => {
  const { engines, currentEngine, selectEngine } = useSearchEngine();
  const [activeCommandId, setActiveCommandId] = useState<string | null>(null);
  const [query, setQuery] = useState('');
  const [menuOpen, setMenuOpen] = useState(false);
  const [slashMenuOpen, setSlashMenuOpen] = useState(false);
  const [slashSelectedIndex, setSlashSelectedIndex] = useState(0);
  const [focused, setFocused] = useState(false);
  const [isMultiline, setIsMultiline] = useState(false);

  const menuId = useId();
  const slashMenuId = useId();
  const containerRef = useRef<HTMLDivElement>(null);
  const triggerRef = useRef<HTMLButtonElement>(null);
  const inputRef = useRef<HTMLTextAreaElement>(null);
  const optionRefs = useRef<Array<HTMLButtonElement | null>>([]);
  const isComposingRef = useRef(false);
  const enginesRef = useRef(engines);
  enginesRef.current = engines;
  const currentEngineIdRef = useRef(currentEngine.id);
  currentEngineIdRef.current = currentEngine.id;

  const activeCommand: SearchInputCommand | null = activeCommandId
    ? (commands.find(
        (item): item is SearchInputCommand =>
          item.kind === 'input' && item.id === activeCommandId,
      ) ?? null)
    : null;

  const isCommandMode = activeCommand !== null;
  const allowMultiline = Boolean(activeCommand?.multiline);

  const matchedCommands =
    !isCommandMode && slashMenuOpen
      ? filterSearchCommands(query, commands)
      : EMPTY_COMMANDS;

  // 页面加载默认聚焦搜索框
  useEffect(() => {
    inputRef.current?.focus();
  }, []);

  // 全局 / 或中文 、 快捷键快速聚焦搜索框（存在模态对话框时不穿透）
  useEffect(() => {
    const handleShortcutKeyDown = (event: KeyboardEvent) => {
      if (
        (event.key === '/' || event.key === '、') &&
        !event.metaKey &&
        !event.ctrlKey &&
        !event.altKey &&
        !isEditableElement(document.activeElement) &&
        !document.querySelector('[role="dialog"][aria-modal="true"]')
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
    isOpen: menuOpen || slashMenuOpen,
    containerRef,
    onDismiss: (restoreFocus) => {
      const wasEngineMenu = menuOpen;
      setMenuOpen(false);
      setSlashMenuOpen(false);
      if (restoreFocus && wasEngineMenu) {
        triggerRef.current?.focus();
      }
    },
  });

  // 引擎下拉菜单展开时聚焦当前选中项（或首项）
  useEffect(() => {
    if (!menuOpen) {
      return;
    }
    const selectedIndex = enginesRef.current.findIndex(
      (engine) => engine.id === currentEngineIdRef.current,
    );
    const targetIndex = selectedIndex >= 0 ? selectedIndex : 0;
    optionRefs.current[targetIndex]?.focus();
  }, [menuOpen]);

  // 同步文本域高度：默认单行，支持多行的指令模式平滑增高
  useLayoutEffect(() => {
    const textarea = inputRef.current;
    if (!textarea) {
      return;
    }

    textarea.style.height = 'auto';
    if (!allowMultiline) {
      setIsMultiline(false);
      return;
    }

    const nextHeight = Math.min(
      textarea.scrollHeight,
      MAX_MULTILINE_INPUT_HEIGHT,
    );
    textarea.style.height = `${nextHeight}px`;
    setIsMultiline(nextHeight > 44);
  }, [query, allowMultiline]);

  const activateCommand = (command: SearchCommand, initialValue = '') => {
    setMenuOpen(false);
    setSlashMenuOpen(false);
    setSlashSelectedIndex(0);

    if (command.kind === 'action') {
      setActiveCommandId(null);
      setQuery('');
      setIsMultiline(false);
      command.onExecute();
      return;
    }

    setActiveCommandId(command.id);
    setQuery(initialValue);
    window.requestAnimationFrame(() => {
      inputRef.current?.focus();
    });
  };

  const exitCommandMode = () => {
    setActiveCommandId(null);
    setQuery('');
    setSlashMenuOpen(false);
    setSlashSelectedIndex(0);
    setIsMultiline(false);
    window.requestAnimationFrame(() => {
      inputRef.current?.focus();
    });
  };

  const handleMenuKeyDown = (event: React.KeyboardEvent<HTMLUListElement>) => {
    if (
      event.key !== 'ArrowDown' &&
      event.key !== 'ArrowUp' &&
      event.key !== 'Home' &&
      event.key !== 'End'
    ) {
      return;
    }

    const total = engines.length;
    if (total === 0) {
      return;
    }

    event.preventDefault();
    if (event.key === 'Home') {
      optionRefs.current[0]?.focus();
      return;
    }
    if (event.key === 'End') {
      optionRefs.current[total - 1]?.focus();
      return;
    }

    const currentIndex = optionRefs.current.findIndex(
      (option) => option === document.activeElement,
    );
    if (currentIndex === -1) {
      const targetIndex = event.key === 'ArrowDown' ? 0 : total - 1;
      optionRefs.current[targetIndex]?.focus();
      return;
    }

    const nextIndex =
      event.key === 'ArrowDown'
        ? (currentIndex + 1) % total
        : (currentIndex - 1 + total) % total;
    optionRefs.current[nextIndex]?.focus();
  };

  const handleInputChange = (event: React.ChangeEvent<HTMLTextAreaElement>) => {
    const rawValue = event.target.value;

    if (!isCommandMode) {
      const singleLineValue = rawValue.replace(/\r?\n/g, ' ');
      if (commands.length > 0) {
        const quickMatch = matchQuickInputCommand(singleLineValue, commands);
        if (quickMatch) {
          activateCommand(quickMatch.command, quickMatch.remainder);
          return;
        }
      }

      setQuery(singleLineValue);
      if (
        commands.length > 0 &&
        isSlashTriggered(singleLineValue) &&
        !singleLineValue.includes(' ')
      ) {
        const candidates = filterSearchCommands(singleLineValue, commands);
        setSlashMenuOpen(candidates.length > 0);
        setSlashSelectedIndex(0);
      } else {
        setSlashMenuOpen(false);
      }
      return;
    }

    setQuery(allowMultiline ? rawValue : rawValue.replace(/\r?\n/g, ' '));
  };

  const submitCurrentAction = () => {
    if (isComposingRef.current) {
      return;
    }

    const trimmed = query.trim();

    if (activeCommand) {
      if (!trimmed) {
        if (activeCommand.onEmptySubmit) {
          exitCommandMode();
          activeCommand.onEmptySubmit();
        } else {
          inputRef.current?.focus();
        }
        return;
      }

      activeCommand.onSubmit(trimmed);
      if (activeCommand.stayInMode) {
        setQuery('');
        window.requestAnimationFrame(() => {
          inputRef.current?.focus();
        });
      } else {
        exitCommandMode();
      }
      return;
    }

    if (!trimmed) {
      inputRef.current?.focus();
      return;
    }
    const targetUrl = buildSearchUrl(currentEngine, trimmed);
    if (!isSafeHttpUrl(targetUrl)) {
      return;
    }
    window.open(targetUrl, '_blank', 'noopener,noreferrer');
  };

  const handleSubmit = (event: React.FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    submitCurrentAction();
  };

  const handleInputKeyDown = (
    event: React.KeyboardEvent<HTMLTextAreaElement>,
  ) => {
    if (slashMenuOpen && matchedCommands.length > 0) {
      if (event.key === 'ArrowDown') {
        event.preventDefault();
        setSlashSelectedIndex((prev) => (prev + 1) % matchedCommands.length);
        return;
      }
      if (event.key === 'ArrowUp') {
        event.preventDefault();
        setSlashSelectedIndex(
          (prev) =>
            (prev - 1 + matchedCommands.length) % matchedCommands.length,
        );
        return;
      }
      if (
        (event.key === 'Enter' || event.key === 'Tab') &&
        !isComposingRef.current
      ) {
        event.preventDefault();
        const chosen =
          matchedCommands[slashSelectedIndex] ?? matchedCommands[0];
        if (chosen) {
          activateCommand(chosen, '');
        }
        return;
      }
      if (event.key === 'Escape') {
        event.preventDefault();
        setSlashMenuOpen(false);
        return;
      }
    }

    if (isCommandMode) {
      if (event.key === 'Escape') {
        event.preventDefault();
        exitCommandMode();
        return;
      }
      if (event.key === 'Backspace' && query.length === 0) {
        event.preventDefault();
        exitCommandMode();
        return;
      }
    }

    if (event.key === 'Enter' && !isComposingRef.current) {
      if (allowMultiline && event.shiftKey) {
        return;
      }
      event.preventDefault();
      submitCurrentAction();
    }
  };

  const handleSelectEngine = (engineId: SearchEngineId) => {
    selectEngine(engineId);
    setMenuOpen(false);
    inputRef.current?.focus();
  };

  const handleClear = () => {
    setQuery('');
    setSlashMenuOpen(false);
    inputRef.current?.focus();
  };

  const placeholder = activeCommand
    ? activeCommand.placeholder
    : getSearchEnginePlaceholder(currentEngine);

  return (
    <div ref={containerRef} className="search-bar-wrapper">
      <form
        className={`search-bar${focused || menuOpen || slashMenuOpen ? ' is-active' : ''}${isCommandMode ? ' is-command-mode' : ''}${isMultiline ? ' is-multiline' : ''}`}
        onSubmit={handleSubmit}
        role="search"
        aria-label={activeCommand?.ariaLabel ?? '网页搜索'}
      >
        {activeCommand ? (
          <button
            type="button"
            className="search-mode-pill"
            onClick={exitCommandMode}
            aria-label={`退出${activeCommand.label}模式`}
            title={`${activeCommand.label}（点击返回搜索）`}
          >
            <span className="search-mode-pill-icon" aria-hidden="true">
              {activeCommand.icon}
            </span>
          </button>
        ) : (
          <button
            ref={triggerRef}
            type="button"
            className={`search-engine-trigger${menuOpen ? ' is-open' : ''}`}
            onClick={() => {
              setSlashMenuOpen(false);
              setMenuOpen((prev) => !prev);
            }}
            aria-haspopup="listbox"
            aria-expanded={menuOpen}
            aria-controls={menuOpen ? menuId : undefined}
            aria-label={`当前搜索引擎：${currentEngine.name}，点击切换`}
            title={`切换搜索引擎（当前：${currentEngine.name}）`}
          >
            <span className="search-engine-icon">
              <EngineIcon engine={currentEngine} size="100%" />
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
        )}

        <span className="search-divider" aria-hidden="true" />

        <textarea
          ref={inputRef}
          rows={1}
          className={`search-input${allowMultiline ? ' is-command-input' : ''}`}
          value={query}
          onChange={handleInputChange}
          onKeyDown={handleInputKeyDown}
          onFocus={() => setFocused(true)}
          onBlur={() => setFocused(false)}
          onCompositionStart={() => {
            isComposingRef.current = true;
          }}
          onCompositionEnd={() => {
            isComposingRef.current = false;
          }}
          placeholder={placeholder}
          aria-label={activeCommand ? activeCommand.label : '搜索关键词'}
          aria-expanded={slashMenuOpen ? true : undefined}
          aria-controls={slashMenuOpen ? slashMenuId : undefined}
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
          className={`search-submit-btn${isCommandMode ? ' is-command-submit' : ''}`}
          aria-label={
            activeCommand?.submitLabel ?? `使用 ${currentEngine.name} 搜索`
          }
          title={
            activeCommand?.submitLabel ?? `使用 ${currentEngine.name} 搜索`
          }
        >
          {isCommandMode ? (
            <svg
              width="18"
              height="18"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              strokeWidth="1.75"
              strokeLinecap="round"
              strokeLinejoin="round"
              aria-hidden="true"
            >
              <polyline points="9 10 4 15 9 20" />
              <path d="M20 4v7a4 4 0 0 1-4 4H4" />
            </svg>
          ) : (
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
          )}
        </button>
      </form>

      {menuOpen && (
        <ul
          id={menuId}
          className="search-engine-menu"
          role="listbox"
          aria-label="选择搜索引擎"
          onKeyDown={handleMenuKeyDown}
        >
          {engines.map((engine, index) => {
            const isSelected = engine.id === currentEngine.id;
            return (
              <li key={engine.id} role="presentation">
                <button
                  ref={(node) => {
                    optionRefs.current[index] = node;
                  }}
                  type="button"
                  role="option"
                  aria-selected={isSelected}
                  className={`search-engine-option${isSelected ? ' is-selected' : ''}`}
                  onClick={() => handleSelectEngine(engine.id)}
                >
                  <span className="search-engine-option-main">
                    <EngineIcon engine={engine} size="var(--icon-md)" />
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

      {slashMenuOpen && matchedCommands.length > 0 && (
        <div
          id={slashMenuId}
          className="search-slash-menu"
          role="listbox"
          aria-label="指令菜单"
        >
          <ul className="search-slash-list">
            {matchedCommands.map((command, index) => {
              const isSelected = index === slashSelectedIndex;
              return (
                <li key={command.id} role="presentation">
                  <button
                    type="button"
                    role="option"
                    aria-selected={isSelected}
                    className={`search-slash-option${isSelected ? ' is-selected' : ''}`}
                    onMouseEnter={() => setSlashSelectedIndex(index)}
                    onMouseDown={(event) => {
                      event.preventDefault();
                      activateCommand(command, '');
                    }}
                  >
                    <span className="search-slash-option-main">
                      <span className="search-slash-option-icon" aria-hidden="true">
                        {command.icon}
                      </span>
                      <span className="search-slash-option-text">
                        <span className="search-slash-option-label">
                          {command.label}
                        </span>
                        <span className="search-slash-option-desc">
                          {command.description}
                        </span>
                      </span>
                    </span>
                    <kbd className="search-slash-kbd">{command.trigger}</kbd>
                  </button>
                </li>
              );
            })}
          </ul>
        </div>
      )}
    </div>
  );
};
