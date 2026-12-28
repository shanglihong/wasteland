import React, { useEffect, useId, useRef, useState } from 'react';
import { Link } from 'react-router-dom';
import { supportsHoverPointer } from '@/shared/lib';
import type { ShelfBook, ShelfTag } from '../model/types';
import { BookCover } from './BookCover';
import './BookShelfCard.css';

export interface BookShelfCardProps {
  book: ShelfBook;
  to: string;
  tags: readonly ShelfTag[];
  index?: number;
  highlighted?: boolean;
  actionsSlot?: React.ReactNode;
}

function getVisibleTagLimit(tags: readonly ShelfTag[]): number {
  if (tags.length <= 1) {
    return tags.length;
  }
  const firstLength = tags[0].name.length;
  const secondLength = tags[1].name.length;
  if (firstLength > 6 || firstLength + secondLength > 10) {
    return 1;
  }
  return 2;
}

function isHorizontallyOverflowing(element: HTMLElement | null): boolean {
  return element ? element.scrollWidth > element.clientWidth : false;
}

export const BookShelfCard: React.FC<BookShelfCardProps> = ({
  book,
  to,
  tags,
  index,
  highlighted = false,
  actionsSlot,
}) => {
  const [showTitleTooltip, setShowTitleTooltip] = useState(false);
  const [showTagsTooltip, setShowTagsTooltip] = useState(false);

  const tooltipId = useId();
  const tagsTooltipId = useId();
  const titleRef = useRef<HTMLAnchorElement>(null);
  const tagTextRefs = useRef<Array<HTMLSpanElement | null>>([]);

  useEffect(() => {
    setShowTitleTooltip(false);
  }, [book.title]);

  useEffect(() => {
    setShowTagsTooltip(false);
  }, [tags]);

  const isCompleted = book.status === 'completed';
  const visibleTags = tags.slice(0, getVisibleTagLimit(tags));
  const hiddenTagCount = tags.length - visibleTags.length;

  const updateTitleTooltip = (requireHoverPointer: boolean) => {
    if (requireHoverPointer && !supportsHoverPointer()) {
      return;
    }
    setShowTitleTooltip(isHorizontallyOverflowing(titleRef.current));
  };

  const handleTagsEnter = () => {
    if (!supportsHoverPointer() || tags.length === 0) {
      return;
    }
    const hasTruncatedTag = visibleTags.some((_, tagIndex) =>
      isHorizontallyOverflowing(tagTextRefs.current[tagIndex] ?? null),
    );
    setShowTagsTooltip(hiddenTagCount > 0 || hasTruncatedTag);
  };

  return (
    <article
      className={`bookshelf-card${highlighted ? ' is-highlighted' : ''}`}
    >
      <Link
        to={to}
        className="bookshelf-card-overlay-link"
        tabIndex={-1}
        aria-hidden="true"
      />

      <div className={`bookshelf-card-showcase is-tone-${book.coverTone}`}>
        {index !== undefined && (
          <span className="bookshelf-card-index" aria-hidden="true">
            {String(index).padStart(2, '0')}
          </span>
        )}

        {actionsSlot && (
          <div className="bookshelf-card-actions">{actionsSlot}</div>
        )}

        <div className="bookshelf-card-stage">
          <span className="bookshelf-card-stage-line" aria-hidden="true" />
          <BookCover
            title={book.title}
            cover={book.cover}
            tone={book.coverTone}
            size="lg"
          />
          <span className="bookshelf-card-stage-line" aria-hidden="true" />
        </div>
      </div>

      <div className="bookshelf-card-main">
        <h2 className="bookshelf-card-title-heading">
          <Link
            ref={titleRef}
            to={to}
            className="bookshelf-card-title"
            aria-describedby={showTitleTooltip ? tooltipId : undefined}
            onMouseEnter={() => updateTitleTooltip(true)}
            onMouseLeave={() => setShowTitleTooltip(false)}
            onFocus={() => updateTitleTooltip(false)}
            onBlur={() => setShowTitleTooltip(false)}
          >
            {book.title}
          </Link>
          {showTitleTooltip && (
            <span
              id={tooltipId}
              role="tooltip"
              className="bookshelf-card-title-tooltip"
            >
              {book.title}
            </span>
          )}
        </h2>

        <div className="bookshelf-card-subline">
          <span className="bookshelf-card-author" title={book.author}>
            {book.author}
          </span>
          <span
            className={`bookshelf-card-status${isCompleted ? ' is-completed' : ''}`}
          >
            <span className="bookshelf-card-status-dot" aria-hidden="true" />
            <span>{isCompleted ? '已完成' : '在读'}</span>
          </span>
        </div>

        <div className="bookshelf-card-progress-row">
          <div
            className="bookshelf-card-progress-track"
            role="progressbar"
            aria-valuenow={book.progress}
            aria-valuemin={0}
            aria-valuemax={100}
            aria-label={`阅读进度 ${book.progress}%`}
          >
            <div
              className={`bookshelf-card-progress-fill${isCompleted ? ' is-completed' : ''}`}
              style={{ width: `${book.progress}%` }}
            />
          </div>
          <span className="bookshelf-card-progress-value">
            {book.progress}%
          </span>
        </div>

        <footer className="bookshelf-card-footer">
          <div className="bookshelf-card-tags-wrap">
            {visibleTags.length > 0 && (
              <Link
                to={to}
                tabIndex={-1}
                className="bookshelf-card-tags"
                aria-label="所属标签"
                aria-describedby={showTagsTooltip ? tagsTooltipId : undefined}
                onMouseEnter={handleTagsEnter}
                onMouseLeave={() => setShowTagsTooltip(false)}
              >
                {visibleTags.map((tag, tagIndex) => (
                  <span
                    key={tag.id}
                    className={`bookshelf-card-tag shelf-tag-tone--${tag.tone}`}
                  >
                    <span
                      ref={(node) => {
                        tagTextRefs.current[tagIndex] = node;
                      }}
                      className="bookshelf-card-tag-text"
                    >
                      {tag.name}
                    </span>
                  </span>
                ))}
                {hiddenTagCount > 0 && (
                  <span className="bookshelf-card-tag-more">
                    +{hiddenTagCount}
                  </span>
                )}
              </Link>
            )}

            {showTagsTooltip && (
              <div
                id={tagsTooltipId}
                role="tooltip"
                className="bookshelf-card-tags-tooltip"
              >
                {tags.map((tag) => (
                  <span
                    key={tag.id}
                    className={`bookshelf-card-tags-tooltip-item shelf-tag-tone--${tag.tone}`}
                  >
                    {tag.name}
                  </span>
                ))}
              </div>
            )}
          </div>

          <span className="bookshelf-card-fragments">
            {book.fragmentCount ?? book.notes.length} 碎片
          </span>
        </footer>
      </div>
    </article>
  );
};
