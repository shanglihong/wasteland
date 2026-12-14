import React, { useRef } from 'react';
import { formatRelativeTime, getNextTabIndex } from '@/shared/lib';
import type {
  HotTopicCategoryId,
  HotTopicItem,
} from '@/entities/hot-topics';
import type { HoverPreviewContent } from '../model/useHoverPreview';
import type { HotTopicsBoardState } from '../model/useHotTopicsBoard';
import {
  ClockMiniIcon,
  ExternalMiniIcon,
  HotCategoryIcon,
} from './InfoIcons';

const SKELETON_ROW_KEYS = ['s-1', 's-2', 's-3', 's-4', 's-5', 's-6'] as const;

export interface HotTopicsBoardProps {
  drawerId: string;
  board: HotTopicsBoardState;
  previewId: string;
  previewItemId: string | null;
  onSelectCategory: (categoryId: HotTopicCategoryId) => void;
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

function toHotTopicPreview(
  item: HotTopicItem,
  detailParts: readonly string[],
): HoverPreviewContent {
  return {
    id: item.id,
    sectionId: 'hot-topics',
    title: item.title,
    metaParts: [
      { label: item.source },
      ...detailParts.map((label) => ({ label })),
    ],
    summary: item.summary,
  };
}

export const HotTopicsBoard: React.FC<HotTopicsBoardProps> = ({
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
    nowMs,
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
          aria-label="正在加载热点榜单"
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
            当前分类暂无热点内容，稍后再来看看
          </p>
        </div>
      );
    }

    return (
      <ol
        className={`info-board-list${isRefreshing ? ' is-refreshing' : ''}`}
        aria-label={`${activeCategory.label}热点榜单`}
      >
        {items.map((item) => {
          const isTopThree = item.rank <= 3;
          const timeLabel = formatRelativeTime(item.publishedAt, nowMs);
          const detailParts = [item.heatLabel, timeLabel].filter(
            (part): part is string => Boolean(part),
          );
          const previewContent = toHotTopicPreview(item, detailParts);
          const isPreviewing = previewItemId === item.id;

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
                      >
                        {item.signal.label}
                      </span>
                    )}
                  </div>

                  <div className="info-board-item-meta">
                    <span className="info-board-item-primary">
                      {item.source}
                    </span>
                    {detailParts.map((detail, detailIndex) => (
                      <React.Fragment key={`${item.id}-meta-${detailIndex}`}>
                        <span
                          className="info-board-meta-sep"
                          aria-hidden="true"
                        >
                          ·
                        </span>
                        <span className="info-board-item-detail">{detail}</span>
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
        aria-label="热点领域分类"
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
              id={`${drawerId}-hot-subtab-${category.id}`}
              aria-selected={isActive}
              aria-controls={
                isActive ? `${drawerId}-hot-subpanel-${category.id}` : undefined
              }
              tabIndex={isActive ? 0 : -1}
              className={`info-board-subtab${isActive ? ' is-active' : ''}`}
              onClick={() => onSelectCategory(category.id)}
              onKeyDown={(event) => handleCategoryTabKeyDown(event, index)}
            >
              <HotCategoryIcon categoryId={category.id} />
              <span>{category.label}</span>
            </button>
          );
        })}
      </div>

      <div
        id={`${drawerId}-hot-subpanel-${activeCategory.id}`}
        role="tabpanel"
        aria-labelledby={`${drawerId}-hot-subtab-${activeCategory.id}`}
        className="info-board-body"
        onScroll={onClearPreview}
        onMouseLeave={onScheduleHidePreview}
      >
        {renderBody()}
      </div>

      <footer className="info-board-footer">
        <span className="info-board-footer-meta">
          <ClockMiniIcon />
          <span>{updatedAtLabel}</span>
        </span>
        {errorMessage && items.length > 0 && (
          <span className="info-board-footer-error" role="status">
            {errorMessage}
          </span>
        )}
      </footer>
    </div>
  );
};
