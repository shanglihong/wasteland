import React, { useRef } from 'react';
import { WEREAD_HOME_URL } from '@/shared/config';
import { getNextTabIndex } from '@/shared/lib';
import type {
  ReadingRankCategoryId,
  ReadingRankItem,
} from '@/entities/reading-rank';
import type { HoverPreviewContent } from '../model/useHoverPreview';
import type { ReadingRankBoardState } from '../model/useReadingRankBoard';
import {
  ExternalMiniIcon,
  ReadingCategoryIcon,
  SectionIcon,
  TrendUpMiniIcon,
} from './InfoIcons';

export interface ReadingRankBoardProps {
  drawerId: string;
  board: ReadingRankBoardState;
  previewId: string;
  previewItemId: string | null;
  onSelectCategory: (categoryId: ReadingRankCategoryId) => void;
  onShowPreview: (
    content: HoverPreviewContent,
    anchorElement: HTMLElement,
  ) => void;
  onScheduleHidePreview: () => void;
  onClearPreview: () => void;
}

function formatRankNumber(rank: number): string {
  return String(rank).padStart(2, '0');
}

function toBookPreview(item: ReadingRankItem): HoverPreviewContent {
  return {
    id: item.id,
    sectionId: 'reading-rank',
    title: item.title,
    summary: item.summary,
  };
}

export const ReadingRankBoard: React.FC<ReadingRankBoardProps> = ({
  drawerId,
  board,
  previewId,
  previewItemId,
  onSelectCategory,
  onShowPreview,
  onScheduleHidePreview,
  onClearPreview,
}) => {
  const {
    categories,
    activeCategoryId,
    activeCategory,
    items,
    updatedAtLabel,
    isRefreshing,
  } = board;
  const tabRefs = useRef<Array<HTMLButtonElement | null>>([]);

  const handleCategoryTabKeyDown = (
    event: React.KeyboardEvent<HTMLButtonElement>,
    index: number,
  ) => {
    const nextIndex = getNextTabIndex(event.key, index, categories.length);
    if (nextIndex === null) {
      return;
    }

    event.preventDefault();
    const nextCategory = categories[nextIndex];
    if (nextCategory) {
      onSelectCategory(nextCategory.id);
      tabRefs.current[nextIndex]?.focus();
    }
  };

  return (
    <div className="info-board">
      <div
        className="info-board-subtabs"
        role="tablist"
        aria-label="阅读榜单分类"
      >
        {categories.map((category, index) => {
          const isActive = category.id === activeCategoryId;
          return (
            <button
              key={category.id}
              ref={(node) => {
                tabRefs.current[index] = node;
              }}
              type="button"
              role="tab"
              id={`${drawerId}-book-subtab-${category.id}`}
              aria-selected={isActive}
              aria-controls={
                isActive ? `${drawerId}-book-subpanel-${category.id}` : undefined
              }
              tabIndex={isActive ? 0 : -1}
              className={`info-board-subtab${isActive ? ' is-active' : ''}`}
              onClick={() => onSelectCategory(category.id)}
              onKeyDown={(event) => handleCategoryTabKeyDown(event, index)}
            >
              <ReadingCategoryIcon categoryId={category.id} />
              <span>{category.label}</span>
            </button>
          );
        })}
      </div>

      <div
        id={`${drawerId}-book-subpanel-${activeCategory.id}`}
        role="tabpanel"
        aria-labelledby={`${drawerId}-book-subtab-${activeCategory.id}`}
        className="info-board-body"
        onScroll={onClearPreview}
        onMouseLeave={onScheduleHidePreview}
      >
        <ol
          className={`info-board-list${isRefreshing ? ' is-refreshing' : ''}`}
          aria-label={`微信读书${activeCategory.label}榜`}
        >
          {items.map((item) => {
            const isTopThree = item.rank <= 3;
            const isPreviewing = previewItemId === item.id;
            const previewContent = toBookPreview(item);
            return (
              <li key={item.id} className="info-board-row">
                <a
                  href={item.url}
                  target="_blank"
                  rel="noopener noreferrer"
                  className={`info-board-item${isPreviewing ? ' is-previewing' : ''}`}
                  aria-describedby={isPreviewing ? previewId : undefined}
                  onMouseEnter={(event) =>
                    onShowPreview(previewContent, event.currentTarget)
                  }
                  onMouseLeave={onScheduleHidePreview}
                  onFocus={(event) =>
                    onShowPreview(previewContent, event.currentTarget)
                  }
                  onBlur={onScheduleHidePreview}
                >
                  <span
                    className={`info-board-index${isTopThree ? ' is-top' : ''}`}
                    aria-hidden="true"
                  >
                    {formatRankNumber(item.rank)}
                  </span>

                  <div className="info-board-item-content">
                    <div className="info-board-item-head">
                      <span className="info-board-item-title">
                        {item.title}
                      </span>
                      {item.signal && (
                        <span
                          className={`info-board-signal info-board-signal--${item.signal.type}`}
                          aria-label={
                            item.signal.type === 'rising'
                              ? `上升 ${item.signal.label} 位`
                              : undefined
                          }
                        >
                          {item.signal.type === 'rising' && <TrendUpMiniIcon />}
                          <span>{item.signal.label}</span>
                        </span>
                      )}
                    </div>

                    <div className="info-board-item-meta">
                      <span className="info-board-item-primary">
                        {item.author}
                      </span>
                      <span className="info-board-meta-sep" aria-hidden="true">
                        ·
                      </span>
                      <span className="info-board-item-detail">
                        {item.genre}
                      </span>
                      <span className="info-board-meta-sep" aria-hidden="true">
                        ·
                      </span>
                      <span className="info-board-item-detail">
                        {item.ratingLabel}
                      </span>
                    </div>
                  </div>

                  <ExternalMiniIcon />
                </a>
              </li>
            );
          })}
        </ol>
      </div>

      <footer className="info-board-footer">
        <span className="info-board-footer-meta">
          <SectionIcon sectionId="reading-rank" />
          <span>{updatedAtLabel}</span>
        </span>
        <a
          href={WEREAD_HOME_URL}
          target="_blank"
          rel="noopener noreferrer"
          className="info-board-footer-link"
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
    </div>
  );
};
