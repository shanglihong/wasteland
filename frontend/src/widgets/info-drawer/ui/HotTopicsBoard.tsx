import React from 'react';
import { formatRelativeTime } from '@/shared/lib';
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
import { SnapshotBoardShell, formatRankNumber } from './SnapshotBoardShell';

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
    errorMessage,
    retry,
  } = board;

  return (
    <SnapshotBoardShell
      drawerId={drawerId}
      idScope="hot"
      tabListLabel="热点领域分类"
      loadingLabel="正在加载热点榜单"
      emptyMessage="当前分类暂无热点内容，稍后再来看看"
      listAriaLabel={`${activeCategory.label}热点榜单`}
      categories={categories}
      activeCategoryId={activeCategoryId}
      activeCategory={activeCategory}
      itemCount={items.length}
      isLoading={isLoading}
      errorMessage={errorMessage}
      updatedAtLabel={updatedAtLabel}
      renderCategoryIcon={(categoryId) => (
        <HotCategoryIcon categoryId={categoryId} />
      )}
      footerIcon={<ClockMiniIcon />}
      onSelectCategory={onSelectCategory}
      onRetry={retry}
      onScheduleHidePreview={onScheduleHidePreview}
      onClearPreview={onClearPreview}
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
                  <span className="info-board-item-primary">{item.source}</span>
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
    </SnapshotBoardShell>
  );
};
