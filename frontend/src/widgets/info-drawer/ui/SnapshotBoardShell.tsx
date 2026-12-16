import React, { useRef } from 'react';
import { getNextTabIndex } from '@/shared/lib';

const SKELETON_ROW_KEYS = ['s-1', 's-2', 's-3', 's-4', 's-5', 's-6'] as const;

export function formatRankNumber(rank: number): string {
  return String(rank).padStart(2, '0');
}

export interface SnapshotBoardShellProps<
  TCategoryId extends string,
  TCategory extends { id: TCategoryId; label: string },
> {
  drawerId: string;
  idScope: string;
  tabListLabel: string;
  loadingLabel: string;
  emptyMessage: string;
  listAriaLabel: string;
  categories: readonly TCategory[];
  activeCategoryId: TCategoryId;
  activeCategory: TCategory;
  itemCount: number;
  isLoading: boolean;
  errorMessage: string | null;
  updatedAtLabel: string;
  renderCategoryIcon: (categoryId: TCategoryId) => React.ReactNode;
  footerIcon: React.ReactNode;
  footerAction?: React.ReactNode;
  onSelectCategory: (categoryId: TCategoryId) => void;
  onRetry: () => void;
  onScheduleHidePreview: () => void;
  onClearPreview: () => void;
  children: React.ReactNode;
}

export function SnapshotBoardShell<
  TCategoryId extends string,
  TCategory extends { id: TCategoryId; label: string },
>({
  drawerId,
  idScope,
  tabListLabel,
  loadingLabel,
  emptyMessage,
  listAriaLabel,
  categories,
  activeCategoryId,
  activeCategory,
  itemCount,
  isLoading,
  errorMessage,
  updatedAtLabel,
  renderCategoryIcon,
  footerIcon,
  footerAction,
  onSelectCategory,
  onRetry,
  onScheduleHidePreview,
  onClearPreview,
  children,
}: SnapshotBoardShellProps<TCategoryId, TCategory>): React.ReactElement {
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
    if (isLoading && itemCount === 0) {
      return (
        <div
          className="info-board-skeleton-list"
          role="status"
          aria-label={loadingLabel}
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

    if (errorMessage && itemCount === 0) {
      return (
        <div className="info-board-state" role="status">
          <p className="info-board-state-text">{errorMessage}</p>
          <button
            type="button"
            className="info-board-retry-btn"
            onClick={onRetry}
          >
            重新加载
          </button>
        </div>
      );
    }

    if (itemCount === 0) {
      return (
        <div className="info-board-state" role="status">
          <p className="info-board-state-text">{emptyMessage}</p>
        </div>
      );
    }

    return (
      <ol className="info-board-list" aria-label={listAriaLabel}>
        {children}
      </ol>
    );
  };

  return (
    <div className="info-board">
      <div
        className="info-board-subtabs"
        role="tablist"
        aria-label={tabListLabel}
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
              id={`${drawerId}-${idScope}-subtab-${category.id}`}
              aria-selected={isActive}
              aria-controls={
                isActive
                  ? `${drawerId}-${idScope}-subpanel-${category.id}`
                  : undefined
              }
              tabIndex={isActive ? 0 : -1}
              className={`info-board-subtab${isActive ? ' is-active' : ''}`}
              onClick={() => onSelectCategory(category.id)}
              onKeyDown={(event) => handleCategoryTabKeyDown(event, index)}
            >
              {renderCategoryIcon(category.id)}
              <span>{category.label}</span>
            </button>
          );
        })}
      </div>

      <div
        id={`${drawerId}-${idScope}-subpanel-${activeCategory.id}`}
        role="tabpanel"
        aria-labelledby={`${drawerId}-${idScope}-subtab-${activeCategory.id}`}
        className="info-board-body"
        onScroll={onClearPreview}
        onMouseLeave={onScheduleHidePreview}
      >
        {renderBody()}
      </div>

      <footer className="info-board-footer">
        <span className="info-board-footer-meta">
          {footerIcon}
          <span>{updatedAtLabel}</span>
        </span>
        {footerAction}
      </footer>
    </div>
  );
}
