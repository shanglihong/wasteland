import React, { useEffect, useId, useRef, useState } from 'react';
import { getNextTabIndex } from '@/shared/lib';
import { CloseIcon } from '@/shared/ui';
import type { HotTopicCategoryId } from '@/entities/hot-topics';
import type { ReadingRankCategoryId } from '@/entities/reading-rank';
import {
  DEFAULT_INFO_SECTION_ID,
  INFO_SECTIONS,
  type InfoSectionId,
} from '../config/sections';
import { useHotTopicsBoard } from '../model/useHotTopicsBoard';
import { useHoverPreview } from '../model/useHoverPreview';
import { useReadingRankBoard } from '../model/useReadingRankBoard';
import { HotTopicsBoard } from './HotTopicsBoard';
import { SectionIcon } from './InfoIcons';
import { ReadingRankBoard } from './ReadingRankBoard';
import './InfoDrawer.css';

const FOCUSABLE_SELECTOR =
  'a[href], button:not([disabled]), input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])';

function getFocusableElements(container: HTMLElement): HTMLElement[] {
  return Array.from(
    container.querySelectorAll<HTMLElement>(FOCUSABLE_SELECTOR),
  ).filter((element) => element.getClientRects().length > 0);
}

export interface InfoDrawerProps {
  id: string;
  isOpen: boolean;
  onClose: (restoreFocus?: boolean) => void;
}

export const InfoDrawer: React.FC<InfoDrawerProps> = ({
  id,
  isOpen,
  onClose,
}) => {
  const [activeSectionId, setActiveSectionId] = useState<InfoSectionId>(
    DEFAULT_INFO_SECTION_ID,
  );
  const [failedCoverUrl, setFailedCoverUrl] = useState<string | null>(null);
  const readingRankBoard = useReadingRankBoard(
    isOpen && activeSectionId === 'reading-rank',
  );
  const hotTopicsBoard = useHotTopicsBoard(
    isOpen && activeSectionId === 'hot-topics',
  );

  const previewId = useId();
  const panelRef = useRef<HTMLElement>(null);
  const sectionTabRefs = useRef<Array<HTMLButtonElement | null>>([]);

  const {
    previewContent,
    previewRef,
    previewStyle,
    showPreview,
    scheduleHide,
    clearPreview,
  } = useHoverPreview(panelRef, isOpen, failedCoverUrl);

  // 抽屉打开时聚焦面板、锁定背景滚动并监听 Escape 关闭；关闭时清空封面失败记录
  useEffect(() => {
    if (!isOpen) {
      setFailedCoverUrl(null);
      return;
    }

    const previousOverflow = document.body.style.overflow;
    document.body.style.overflow = 'hidden';
    panelRef.current?.focus();

    const handleKeyDown = (event: KeyboardEvent) => {
      if (event.key === 'Escape') {
        event.preventDefault();
        onClose(true);
        return;
      }

      if (event.key !== 'Tab') {
        return;
      }

      const panel = panelRef.current;
      if (!panel) {
        return;
      }

      const focusable = getFocusableElements(panel);
      if (focusable.length === 0) {
        event.preventDefault();
        panel.focus();
        return;
      }

      const first = focusable[0];
      const last = focusable[focusable.length - 1];
      const active = document.activeElement;

      if (!active || !panel.contains(active) || active === panel) {
        event.preventDefault();
        (event.shiftKey ? last : first).focus();
        return;
      }

      if (event.shiftKey && active === first) {
        event.preventDefault();
        last.focus();
      } else if (!event.shiftKey && active === last) {
        event.preventDefault();
        first.focus();
      }
    };

    document.addEventListener('keydown', handleKeyDown);
    return () => {
      document.body.style.overflow = previousOverflow;
      document.removeEventListener('keydown', handleKeyDown);
    };
  }, [isOpen, onClose]);

  const handleSelectSection = (sectionId: InfoSectionId) => {
    clearPreview();
    setActiveSectionId(sectionId);
  };

  const handleSectionTabKeyDown = (
    event: React.KeyboardEvent<HTMLButtonElement>,
    index: number,
  ) => {
    const nextIndex = getNextTabIndex(event.key, index, INFO_SECTIONS.length);
    if (nextIndex === null) {
      return;
    }

    event.preventDefault();
    const nextSection = INFO_SECTIONS[nextIndex];
    if (nextSection) {
      handleSelectSection(nextSection.id);
      sectionTabRefs.current[nextIndex]?.focus();
    }
  };

  const handleSelectBookCategory = (categoryId: ReadingRankCategoryId) => {
    clearPreview();
    readingRankBoard.selectCategory(categoryId);
  };

  const handleSelectHotCategory = (categoryId: HotTopicCategoryId) => {
    clearPreview();
    hotTopicsBoard.selectCategory(categoryId);
  };

  const showPreviewCover = Boolean(
    previewContent?.cover && previewContent.cover !== failedCoverUrl,
  );
  const hasPreviewBody = showPreviewCover || Boolean(previewContent?.summary);

  if (!isOpen) {
    return null;
  }

  return (
    <div className="info-drawer-root">
      <div
        className="info-drawer-backdrop"
        aria-hidden="true"
        onClick={() => onClose(false)}
      />

      {previewContent && (
        <div
          ref={previewRef}
          id={previewId}
          role="tooltip"
          className={`info-drawer-preview-card${showPreviewCover ? ' has-cover' : ''}`}
          style={previewStyle}
        >
          <div
            className={`info-drawer-preview-header${hasPreviewBody ? ' has-body' : ''}`}
          >
            <div className="info-drawer-preview-title">
              <SectionIcon sectionId={previewContent.sectionId} />
              <span>{previewContent.title}</span>
            </div>
            {previewContent.metaParts && previewContent.metaParts.length > 0 && (
              <div className="info-drawer-preview-meta">
                {previewContent.metaParts.map((part, index) => (
                  <React.Fragment
                    key={`${previewContent.id}-preview-meta-${index}`}
                  >
                    {index > 0 && (
                      <span className="info-board-meta-sep" aria-hidden="true">
                        ·
                      </span>
                    )}
                    <span
                      className={
                        part.isHighlight
                          ? 'info-drawer-preview-meta-part info-board-item-rating-high'
                          : index === 0
                            ? 'info-drawer-preview-meta-part is-primary'
                            : 'info-drawer-preview-meta-part'
                      }
                    >
                      {part.label}
                    </span>
                  </React.Fragment>
                ))}
              </div>
            )}
          </div>
          {hasPreviewBody && (
            <div className="info-drawer-preview-body">
              {showPreviewCover && previewContent.cover && (
                <div className="info-drawer-preview-cover-frame">
                  <img
                    key={previewContent.cover}
                    src={previewContent.cover}
                    alt={`${previewContent.title} 封面`}
                    className="info-drawer-preview-cover"
                    loading="eager"
                    referrerPolicy="no-referrer"
                    onError={() =>
                      setFailedCoverUrl(previewContent.cover ?? null)
                    }
                  />
                </div>
              )}
              {previewContent.summary && (
                <p className="info-drawer-preview-summary">
                  {previewContent.summary}
                </p>
              )}
            </div>
          )}
        </div>
      )}

      <aside
        ref={panelRef}
        id={id}
        className="info-drawer-panel"
        role="dialog"
        aria-modal="true"
        aria-label="资讯"
        tabIndex={-1}
      >
        <header className="info-drawer-header">
          <div
            className="info-drawer-section-tabs"
            role="tablist"
            aria-label="资讯板块"
          >
            {INFO_SECTIONS.map((section, index) => {
              const isActive = section.id === activeSectionId;
              return (
                <button
                  key={section.id}
                  ref={(node) => {
                    sectionTabRefs.current[index] = node;
                  }}
                  type="button"
                  role="tab"
                  id={`${id}-section-${section.id}`}
                  aria-selected={isActive}
                  aria-controls={
                    isActive ? `${id}-section-panel-${section.id}` : undefined
                  }
                  tabIndex={isActive ? 0 : -1}
                  className={`info-drawer-section-tab${isActive ? ' is-active' : ''}`}
                  onClick={() => handleSelectSection(section.id)}
                  onKeyDown={(event) => handleSectionTabKeyDown(event, index)}
                >
                  <SectionIcon sectionId={section.id} />
                  <span>{section.label}</span>
                </button>
              );
            })}
          </div>

          <div className="info-drawer-actions">
            <button
              type="button"
              className="info-drawer-icon-btn"
              onClick={() => onClose(true)}
              aria-label="关闭资讯"
              title="关闭"
            >
              <CloseIcon />
            </button>
          </div>
        </header>

        <section
          id={`${id}-section-panel-${activeSectionId}`}
          role="tabpanel"
          aria-labelledby={`${id}-section-${activeSectionId}`}
          className="info-drawer-section-body"
        >
          {activeSectionId === 'reading-rank' ? (
            <ReadingRankBoard
              drawerId={id}
              board={readingRankBoard}
              previewId={previewId}
              previewItemId={previewContent?.id ?? null}
              onSelectCategory={handleSelectBookCategory}
              onShowPreview={showPreview}
              onScheduleHidePreview={scheduleHide}
              onClearPreview={clearPreview}
            />
          ) : (
            <HotTopicsBoard
              drawerId={id}
              board={hotTopicsBoard}
              previewId={previewId}
              previewItemId={previewContent?.id ?? null}
              onSelectCategory={handleSelectHotCategory}
              onShowPreview={showPreview}
              onScheduleHidePreview={scheduleHide}
              onClearPreview={clearPreview}
            />
          )}
        </section>
      </aside>
    </div>
  );
};
