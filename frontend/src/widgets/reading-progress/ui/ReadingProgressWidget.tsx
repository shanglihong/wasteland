import React, { useEffect, useId, useRef, useState } from 'react';
import { WEREAD_HOME_URL } from '@/shared/config';
import { supportsHoverPointer } from '@/shared/lib';
import { CloseIcon, ExternalLinkIcon } from '@/shared/ui';
import { useReadingProgress } from '../model/useReadingProgress';
import './ReadingProgressWidget.css';

const MIN_RIGHT_SPACE_PX = 180;
const SKELETON_ROW_KEYS = ['rp-s-1', 'rp-s-2', 'rp-s-3'] as const;

export interface ReadingProgressWidgetProps {
  onOpenReading?: () => void;
  onOpenWeReadSettings?: () => void;
}

interface TitleTooltipState {
  id: string;
  title: string;
  top: number;
  maxWidth: number;
}

interface TriggerLabels {
  ariaLabel: string;
  title: string;
}

function resolveTriggerLabels(
  isOpen: boolean,
  isKeyInvalid: boolean,
  stagnantCount: number,
): TriggerLabels {
  const baseAriaLabel = isOpen ? '关闭阅读进度' : '打开阅读进度';
  if (isKeyInvalid) {
    return {
      ariaLabel: `${baseAriaLabel}（微信读书密钥已失效）`,
      title: '阅读进度 · 密钥已失效',
    };
  }
  if (stagnantCount > 0) {
    return {
      ariaLabel: `${baseAriaLabel}（有 ${stagnantCount} 本书籍已搁置）`,
      title: `阅读进度 · ${stagnantCount} 本已搁置`,
    };
  }
  return {
    ariaLabel: baseAriaLabel,
    title: '阅读进度',
  };
}

export const ReadingProgressWidget: React.FC<ReadingProgressWidgetProps> = ({
  onOpenReading,
  onOpenWeReadSettings,
}) => {
  const {
    status,
    entries,
    stagnantCount,
    isKeyInvalid,
    errorMessage,
    updatedAtLabel,
    isOpen,
    panelId,
    containerRef,
    triggerRef,
    toggle,
    close,
    retry,
  } = useReadingProgress();

  const titleId = useId();
  const tooltipId = useId();
  const panelRef = useRef<HTMLElement>(null);
  const titleRefs = useRef<Record<string, HTMLSpanElement | null>>({});
  const [titleTooltip, setTitleTooltip] = useState<TitleTooltipState | null>(
    null,
  );

  useEffect(() => {
    if (!isOpen) {
      setTitleTooltip(null);
      return;
    }

    panelRef.current?.focus();

    const handleResize = () => {
      setTitleTooltip(null);
    };

    window.addEventListener('resize', handleResize);
    return () => {
      window.removeEventListener('resize', handleResize);
    };
  }, [isOpen]);

  useEffect(() => {
    setTitleTooltip(null);
  }, [status, entries]);

  const handleItemEnter = (
    itemId: string,
    fullTitle: string,
    anchorElement: HTMLElement,
  ) => {
    if (!supportsHoverPointer()) {
      return;
    }

    const titleElement = titleRefs.current[itemId];
    const panelElement = panelRef.current;
    if (!titleElement || !panelElement) {
      setTitleTooltip(null);
      return;
    }

    // 仅在书名被截断且浮窗右侧有足够空间时展示完整标题毛玻璃气泡
    const panelRect = panelElement.getBoundingClientRect();
    const availableRightSpace = window.innerWidth - panelRect.right - 26;
    if (
      titleElement.scrollWidth <= titleElement.clientWidth ||
      availableRightSpace < MIN_RIGHT_SPACE_PX
    ) {
      setTitleTooltip(null);
      return;
    }

    const rowRect = anchorElement.getBoundingClientRect();
    setTitleTooltip({
      id: itemId,
      title: fullTitle,
      top: Math.max(8, rowRect.top - panelRect.top),
      maxWidth: Math.min(340, Math.floor(availableRightSpace)),
    });
  };

  const handleOpenSettings = () => {
    close();
    onOpenWeReadSettings?.();
  };

  const handleOpenReading = () => {
    close();
    onOpenReading?.();
  };

  const hasNudgeDot = isKeyInvalid || stagnantCount > 0;
  const { ariaLabel: triggerAriaLabel, title: triggerTitle } =
    resolveTriggerLabels(isOpen, isKeyInvalid, stagnantCount);

  const renderPanelBody = () => {
    if (status === 'loading' && entries.length === 0) {
      return (
        <div
          className="reading-progress-skeleton-list"
          role="status"
          aria-label="正在加载阅读进度"
        >
          {SKELETON_ROW_KEYS.map((key) => (
            <div key={key} className="reading-progress-skeleton-row">
              <div className="reading-progress-skeleton-top">
                <span className="reading-progress-skeleton-line reading-progress-skeleton-line--title" />
                <span className="reading-progress-skeleton-line reading-progress-skeleton-line--status" />
              </div>
              <span className="reading-progress-skeleton-line reading-progress-skeleton-line--bar" />
            </div>
          ))}
        </div>
      );
    }

    if (status === 'key_invalid') {
      return (
        <div
          className="reading-progress-state reading-progress-state--warning"
          role="status"
        >
          <p className="reading-progress-state-text">{errorMessage}</p>
          {onOpenWeReadSettings && (
            <button
              type="button"
              className="reading-progress-action-btn reading-progress-action-btn--warning"
              onClick={handleOpenSettings}
            >
              前往设置
            </button>
          )}
        </div>
      );
    }

    if (status === 'unavailable' || status === 'error') {
      return (
        <div className="reading-progress-state" role="status">
          <p className="reading-progress-state-text">{errorMessage}</p>
          {status === 'unavailable' && (
            <p className="reading-progress-state-hint">
              进度每小时同步一次，绑定后不会立即更新
            </p>
          )}
          <button
            type="button"
            className="reading-progress-action-btn"
            onClick={retry}
          >
            {status === 'unavailable' ? '刷新查看' : '重新加载'}
          </button>
        </div>
      );
    }

    if (entries.length === 0) {
      return (
        <div className="reading-progress-state" role="status">
          <p className="reading-progress-state-text">近 30 天暂无在读书籍</p>
          <p className="reading-progress-state-hint">
            在微信读书翻开一本书后，进度会自动同步到这里
          </p>
        </div>
      );
    }

    return (
      <ul
        className="reading-progress-list"
        aria-label="当前在读书籍列表"
        onScroll={() => setTitleTooltip(null)}
        onMouseLeave={() => setTitleTooltip(null)}
      >
        {entries.map(({ item, stagnation }) => {
          const isTooltipActive = titleTooltip?.id === item.bookId;
          return (
            <li key={item.bookId} className="reading-progress-row">
              <a
                href={item.url}
                target="_blank"
                rel="noopener noreferrer"
                className="reading-progress-item"
                aria-describedby={isTooltipActive ? tooltipId : undefined}
                onMouseEnter={(event) =>
                  handleItemEnter(item.bookId, item.title, event.currentTarget)
                }
                onMouseLeave={() => setTitleTooltip(null)}
                onFocus={(event) =>
                  handleItemEnter(item.bookId, item.title, event.currentTarget)
                }
                onBlur={() => setTitleTooltip(null)}
              >
                <div className="reading-progress-item-top">
                  <span
                    ref={(node) => {
                      if (node) {
                        titleRefs.current[item.bookId] = node;
                      } else {
                        delete titleRefs.current[item.bookId];
                      }
                    }}
                    className="reading-progress-book-title"
                  >
                    {item.title}
                  </span>
                  <span
                    className={`reading-progress-status reading-progress-status--${stagnation.level}`}
                  >
                    {stagnation.needsNudge && (
                      <span
                        className="reading-progress-status-dot"
                        aria-hidden="true"
                      />
                    )}
                    {stagnation.label}
                  </span>
                </div>

                <div className="reading-progress-bar-row">
                  <div
                    className="reading-progress-track"
                    role="progressbar"
                    aria-valuenow={item.progress}
                    aria-valuemin={0}
                    aria-valuemax={100}
                    aria-label={`${item.title}阅读进度 ${item.progress}%`}
                  >
                    <div
                      className={`reading-progress-fill${stagnation.needsNudge ? ' is-stagnant' : ''}`}
                      style={{ width: `${item.progress}%` }}
                    />
                  </div>
                  <span className="reading-progress-percent">
                    {item.progress}%
                  </span>
                </div>
              </a>
            </li>
          );
        })}
      </ul>
    );
  };

  return (
    <div ref={containerRef} className="reading-progress-widget">
      <button
        ref={triggerRef}
        type="button"
        className={`reading-progress-trigger${isOpen ? ' is-open' : ''}${isKeyInvalid ? ' has-alert' : ''}`}
        onClick={toggle}
        aria-haspopup="dialog"
        aria-expanded={isOpen}
        aria-controls={isOpen ? panelId : undefined}
        aria-label={triggerAriaLabel}
        title={triggerTitle}
      >
        <svg
          className="reading-progress-icon"
          width="19"
          height="19"
          viewBox="0 0 24 24"
          fill="none"
          aria-hidden="true"
        >
          <path
            d="M4 5.2C6.45 5.2 9.2 5.85 12 7.3C14.8 5.85 17.55 5.2 20 5.2V16.8C17.55 16.8 14.8 17.45 12 18.8C9.2 17.45 6.45 16.8 4 16.8V5.2Z"
            stroke="currentColor"
            strokeWidth="1.65"
            strokeLinejoin="round"
          />
          <path
            d="M12 7.3V18.7"
            stroke="currentColor"
            strokeWidth="1.65"
            strokeLinecap="round"
          />
        </svg>
        {hasNudgeDot && (
          <span className="reading-progress-alert-dot" aria-hidden="true" />
        )}
      </button>

      {isOpen && (
        <section
          ref={panelRef}
          id={panelId}
          className="reading-progress-panel"
          role="dialog"
          aria-labelledby={titleId}
          tabIndex={-1}
        >
          <header className="reading-progress-header">
            <div className="reading-progress-heading">
              <h2 id={titleId} className="reading-progress-title">
                阅读进度
              </h2>
              {status === 'ready' && entries.length > 0 && (
                <span className="reading-progress-count">
                  {entries.length} 本
                </span>
              )}
            </div>

            <button
              type="button"
              className="reading-progress-close"
              onClick={() => close(true)}
              aria-label="关闭阅读进度"
              title="关闭"
            >
              <CloseIcon />
            </button>
          </header>

          {renderPanelBody()}

          <footer className="reading-progress-footer">
            <span
              className={`reading-progress-footer-meta${isKeyInvalid ? ' is-warning' : ''}`}
            >
              {updatedAtLabel}
            </span>
            <div className="reading-progress-footer-actions">
              {onOpenReading && (
                <button
                  type="button"
                  className="reading-progress-footer-link reading-progress-footer-btn"
                  onClick={handleOpenReading}
                >
                  阅读工作台
                </button>
              )}
              <a
                href={WEREAD_HOME_URL}
                target="_blank"
                rel="noopener noreferrer"
                className="reading-progress-footer-link"
              >
                <span>前往微信读书</span>
                <ExternalLinkIcon />
              </a>
            </div>
          </footer>

          {titleTooltip && (
            <div
              id={tooltipId}
              role="tooltip"
              className="reading-progress-title-tooltip"
              style={{
                top: `${titleTooltip.top}px`,
                maxWidth: `${titleTooltip.maxWidth}px`,
              }}
            >
              {titleTooltip.title}
            </div>
          )}
        </section>
      )}
    </div>
  );
};
