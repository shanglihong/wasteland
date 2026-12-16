import React from 'react';
import { WEREAD_HOME_URL } from '@/shared/config';
import { ExternalLinkIcon } from '@/shared/ui';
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
import { SnapshotBoardShell, formatRankNumber } from './SnapshotBoardShell';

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
    errorMessage,
    retry,
  } = board;

  return (
    <SnapshotBoardShell
      drawerId={drawerId}
      idScope="book"
      tabListLabel="阅读榜单分类"
      loadingLabel="正在加载阅读榜单"
      emptyMessage="当前分类暂无榜单书籍，稍后再来看看"
      listAriaLabel={`微信读书${activeCategory.label}榜`}
      categories={categories}
      activeCategoryId={activeCategoryId}
      activeCategory={activeCategory}
      itemCount={items.length}
      isLoading={isLoading}
      errorMessage={errorMessage}
      updatedAtLabel={updatedAtLabel}
      renderCategoryIcon={(categoryId) => (
        <ReadingCategoryIcon categoryId={categoryId} />
      )}
      footerIcon={<SectionIcon sectionId="reading-rank" />}
      footerAction={
        <a
          href={WEREAD_HOME_URL}
          target="_blank"
          rel="noopener noreferrer"
          className="info-board-footer-link"
        >
          <span>前往微信读书</span>
          <ExternalLinkIcon />
        </a>
      }
      onSelectCategory={onSelectCategory}
      onRetry={retry}
      onScheduleHidePreview={onScheduleHidePreview}
      onClearPreview={onClearPreview}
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
                  <span className="info-board-item-primary">{item.author}</span>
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
    </SnapshotBoardShell>
  );
};
