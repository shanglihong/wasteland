import React, { useRef } from 'react';
import { WEREAD_HOME_URL } from '@/shared/config';
import { getNextTabIndex } from '@/shared/lib';
import type {
  ReadingRankCategoryId,
  ReadingRankItem,
} from '@/entities/reading-rank';
import type {
  HoverPreviewContent,
  HoverPreviewMetaPart,
} from '../model/useHoverPreview';
import type { ReadingRankBoardState } from '../model/useReadingRankBoard';
import {
  ExternalMiniIcon,
  ReadingCategoryIcon,
  SectionIcon,
  TrendUpMiniIcon,
} from './InfoIcons';

const SKELETON_ROW_KEYS = ['s-1', 's-2', 's-3', 's-4', 's-5', 's-6'] as const;
const HIGH_RATING_THRESHOLD = 90;
const RATING_PERCENT_PATTERN = /(\d+(?:\.\d+)?)\s*%/;

function isHighRatingLabel(ratingLabel?: string): boolean {
  if (!ratingLabel) {
    return false;
  }
  const match = RATING_PERCENT_PATTERN.exec(ratingLabel);
  if (!match) {
    return false;
  }
  const value = Number(match[1]);
  return Number.isFinite(value) && value > HIGH_RATING_THRESHOLD;
}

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

function toBookPreview(
  item: ReadingRankItem,
  detailParts: readonly HoverPreviewMetaPart[],
): HoverPreviewContent {
  return {
    id: item.id,
    sectionId: 'reading-rank',
    title: item.title,
    metaParts: [{ label: item.author }, ...detailParts],
    summary: item.summary,
    cover: item.cover,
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
    isLoading,
    isRefreshing,
    errorMessage,
    refresh,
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

  const renderBody = () => {
    if (isLoading && items.length === 0) {
      return (
        <div
          className="info-board-skeleton-list"
          role="status"
          aria-label="正在加载阅读榜单"
        >
          {SKELETON_ROW_KEYS.map((key) => (
            <div key={key} className="info-board-skeleton-row">
              <span className="info-board-skeleton-index" />
              <div className="info-board-skeleton-content">
                <span className="info-board-skeleton-line info-board-skeleton-line--title" />
                <span className="info-board-skeleton-line info-board-skeleton-line--meta" />
              </div>
            </div>
          ))}
        </div>
      );
    }

    if (errorMessage && items.length === 0) {
      return (
        <div className="info-board-state" role="status">
          <p className="info-board-state-text">{errorMessage}</p>
          <button
            type="button"
            className="info-board-retry-btn"
            onClick={refresh}
          >
            重新加载
          </button>
        </div>
      );
    }

    if (items.length === 0) {
      return (
        <div className="info-board-state" role="status">
          <p className="info-board-state-text">
            当前分类暂无榜单书籍，稍后再来看看
          </p>
        </div>
      );
    }

    return (
      <ol
        className={`info-board-list${isRefreshing ? ' is-refreshing' : ''}`}
        aria-label={`微信读书${activeCategory.label}榜`}
      >
        {items.map((item) => {
          const isTopThree = item.rank <= 3;
          const isPreviewing = previewItemId === item.id;
          const detailParts: HoverPreviewMetaPart[] = [];
          if (item.genre) {
            detailParts.push({ label: item.genre });
          }
          if (item.ratingLabel) {
            detailParts.push({
              label: item.ratingLabel,
              isHighlight: isHighRatingLabel(item.ratingLabel),
            });
          }
          const previewContent = toBookPreview(item, detailParts);

          const handleEnterOrFocus = (
            event: React.SyntheticEvent<HTMLAnchorElement>,
          ) => {
            onShowPreview(previewContent, event.currentTarget);
          };

          return (
            <li key={item.id} className="info-board-row">
              <a
                href={item.url}
                target="_blank"
                rel="noopener noreferrer"
                className={`info-board-item${isPreviewing ? ' is-previewing' : ''}`}
                aria-describedby={isPreviewing ? previewId : undefined}
                onMouseEnter={handleEnterOrFocus}
                onMouseLeave={onScheduleHidePreview}
                onFocus={handleEnterOrFocus}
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
                    <span className="info-board-item-title">{item.title}</span>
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
                    {detailParts.map((detail, detailIndex) => (
                      <React.Fragment key={`${item.id}-meta-${detailIndex}`}>
                        <span
                          className="info-board-meta-sep"
                          aria-hidden="true"
                        >
                          ·
                        </span>
                        <span
                          className={`info-board-item-detail${detail.isHighlight ? ' info-board-item-rating-high' : ''}`}
                        >
                          {detail.label}
                        </span>
                      </React.Fragment>
                    ))}
                  </div>
                </div>

                <ExternalMiniIcon />
              </a>
            </li>
          );
        })}
      </ol>
    );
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
        {renderBody()}
      </div>

      <footer className="info-board-footer">
        <span className="info-board-footer-meta">
          <SectionIcon sectionId="reading-rank" />
          <span>{updatedAtLabel}</span>
        </span>
        {errorMessage && items.length > 0 ? (
          <span className="info-board-footer-error" role="status">
            {errorMessage}
          </span>
        ) : (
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
        )}
      </footer>
    </div>
  );
};
