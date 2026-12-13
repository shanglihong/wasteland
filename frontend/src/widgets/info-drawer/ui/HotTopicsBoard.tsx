import React, { useRef } from 'react';
import { getNextTabIndex } from '@/shared/lib';
import type { HotTopicCategoryId, HotTopicItem } from '@/entities/hot-topics';
import type { HoverPreviewContent } from '../model/useHoverPreview';
import type { HotTopicsBoardState } from '../model/useHotTopicsBoard';
import {
  ClockMiniIcon,
  ExternalMiniIcon,
  HotCategoryIcon,
} from './InfoIcons';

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

function toHotTopicPreview(item: HotTopicItem): HoverPreviewContent {
  return {
    id: item.id,
    sectionId: 'hot-topics',
    title: item.title,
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
        <ol
          className={`info-board-list${isRefreshing ? ' is-refreshing' : ''}`}
          aria-label={`${activeCategory.label}热点榜单`}
        >
          {items.map((item) => {
            const isTopThree = item.rank <= 3;
            const isPreviewing = previewItemId === item.id;
            const previewContent = toHotTopicPreview(item);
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
                        >
                          {item.signal.label}
                        </span>
                      )}
                    </div>

                    <div className="info-board-item-meta">
                      <span className="info-board-item-primary">
                        {item.source}
                      </span>
                      <span className="info-board-meta-sep" aria-hidden="true">
                        ·
                      </span>
                      <span className="info-board-item-detail">
                        {item.heatLabel}
                      </span>
                      <span className="info-board-meta-sep" aria-hidden="true">
                        ·
                      </span>
                      <span className="info-board-item-detail">
                        {item.timeLabel}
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
          <ClockMiniIcon />
          <span>{updatedAtLabel}</span>
        </span>
      </footer>
    </div>
  );
};
