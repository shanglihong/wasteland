import React, { useEffect, useId, useRef, useState } from 'react';
import { WEREAD_HOME_URL } from '@/shared/config';
import { supportsHoverPointer } from '@/shared/lib';
import { useReadingProgress } from '../model/useReadingProgress';
import './ReadingProgressWidget.css';

const RING_RADIUS = 9.2;
const RING_CIRCUMFERENCE = 2 * Math.PI * RING_RADIUS;
const MIN_RIGHT_SPACE_PX = 180;

interface TitleTooltipState {
  id: string;
  title: string;
  top: number;
  maxWidth: number;
}

export const ReadingProgressWidget: React.FC = () => {
  const {
    entries,
    primaryProgress,
    stagnantCount,
    isOpen,
    panelId,
    containerRef,
    triggerRef,
    toggle,
    close,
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

    const handleResize = () => {
      setTitleTooltip(null);
    };

    window.addEventListener('resize', handleResize);
    return () => {
      window.removeEventListener('resize', handleResize);
    };
  }, [isOpen]);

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

  const ringOffset =
    RING_CIRCUMFERENCE * (1 - Math.min(100, Math.max(0, primaryProgress)) / 100);

  return (
    <div ref={containerRef} className="reading-progress-widget">
      <button
        ref={triggerRef}
        type="button"
        className={`reading-progress-trigger${isOpen ? ' is-open' : ''}`}
        onClick={toggle}
        aria-haspopup="dialog"
        aria-expanded={isOpen}
        aria-controls={isOpen ? panelId : undefined}
        aria-label={isOpen ? '关闭阅读进度' : '打开阅读进度'}
        title="阅读进度"
      >
        <svg
          className="reading-progress-icon"
          width="19"
          height="19"
          viewBox="0 0 24 24"
          fill="none"
          aria-hidden="true"
        >
          <circle
            cx="12"
            cy="12"
            r={RING_RADIUS}
            stroke="var(--glass-divider)"
            strokeWidth="1.55"
          />
          <circle
            cx="12"
            cy="12"
            r={RING_RADIUS}
            stroke={
              stagnantCount > 0 ? 'var(--warning-solid)' : 'var(--accent-link)'
            }
            strokeWidth="1.65"
            strokeLinecap="round"
            strokeDasharray={RING_CIRCUMFERENCE}
            strokeDashoffset={ringOffset}
            transform="rotate(-90 12 12)"
          />
          <path
            d="M7.8 9.4c1.45 0 2.9.4 4.2 1.2 1.3-.8 2.75-1.2 4.2-1.2v5.8c-1.45 0-2.9.38-4.2 1.15-1.3-.77-2.75-1.15-4.2-1.15V9.4Z"
            stroke="currentColor"
            strokeWidth="1.45"
            strokeLinejoin="round"
          />
          <path
            d="M12 10.6v5.75"
            stroke="currentColor"
            strokeWidth="1.35"
            strokeLinecap="round"
          />
        </svg>
      </button>

      {isOpen && (
        <section
          ref={panelRef}
          id={panelId}
          className="reading-progress-panel"
          role="dialog"
          aria-labelledby={titleId}
        >
          <header className="reading-progress-header">
            <div className="reading-progress-heading">
              <h2 id={titleId} className="reading-progress-title">
                阅读进度
              </h2>
              <span className="reading-progress-count">{entries.length} 本</span>
            </div>

            <button
              type="button"
              className="reading-progress-close"
              onClick={() => close(true)}
              aria-label="关闭阅读进度"
              title="关闭"
            >
              <svg
                width="14"
                height="14"
                viewBox="0 0 16 16"
                fill="none"
                aria-hidden="true"
              >
                <path
                  d="M4.25 4.25L11.75 11.75M11.75 4.25L4.25 11.75"
                  stroke="currentColor"
                  strokeWidth="1.6"
                  strokeLinecap="round"
                />
              </svg>
            </button>
          </header>

          <ul
            className="reading-progress-list"
            aria-label="当前在读书籍列表"
            onScroll={() => setTitleTooltip(null)}
            onMouseLeave={() => setTitleTooltip(null)}
          >
            {entries.map(({ item, stagnation }) => {
              const isTooltipActive = titleTooltip?.id === item.id;
              return (
                <li key={item.id} className="reading-progress-row">
                  <a
                    href={item.url}
                    target="_blank"
                    rel="noopener noreferrer"
                    className="reading-progress-item"
                    aria-describedby={isTooltipActive ? tooltipId : undefined}
                    onMouseEnter={(event) =>
                      handleItemEnter(item.id, item.title, event.currentTarget)
                    }
                    onMouseLeave={() => setTitleTooltip(null)}
                    onFocus={(event) =>
                      handleItemEnter(item.id, item.title, event.currentTarget)
                    }
                    onBlur={() => setTitleTooltip(null)}
                  >
                    <div className="reading-progress-item-top">
                      <span
                        ref={(node) => {
                          titleRefs.current[item.id] = node;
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

          <footer className="reading-progress-footer">
            <a
              href={WEREAD_HOME_URL}
              target="_blank"
              rel="noopener noreferrer"
              className="reading-progress-footer-link"
            >
              <span>前往微信读书</span>
              <svg
                width="12"
                height="12"
                viewBox="0 0 16 16"
                fill="none"
                aria-hidden="true"
              >
                <path
                  d="M5.5 10.5L11 5M11 5H6.5M11 5V9.5"
                  stroke="currentColor"
                  strokeWidth="1.5"
                  strokeLinecap="round"
                  strokeLinejoin="round"
                />
              </svg>
            </a>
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
