import React, { useEffect, useState } from 'react';
import type { BookCoverTone } from '../model/types';
import './BookCover.css';

export type BookCoverSize = 'sm' | 'md' | 'lg';

export interface BookCoverProps {
  title: string;
  cover?: string;
  tone: BookCoverTone;
  size?: BookCoverSize;
  className?: string;
}

function getCoverGlyph(title: string): string {
  const cleaned = title.replace(/^《|》$/g, '').trim();
  return cleaned.slice(0, 1) || '书';
}

export const BookCover: React.FC<BookCoverProps> = ({
  title,
  cover,
  tone,
  size = 'md',
  className,
}) => {
  const [failed, setFailed] = useState(false);

  useEffect(() => {
    setFailed(false);
  }, [cover]);

  const showImage = Boolean(cover) && !failed;
  const classes = [
    'book-cover',
    `book-cover--${size}`,
    `book-cover--${tone}`,
    className,
  ]
    .filter(Boolean)
    .join(' ');

  return (
    <span className={classes} aria-hidden="true">
      {showImage ? (
        <img
          src={cover}
          alt=""
          className="book-cover-img"
          loading="lazy"
          referrerPolicy="no-referrer"
          onError={() => setFailed(true)}
        />
      ) : (
        <>
          {size !== 'sm' && <span className="book-cover-spine" />}
          <span className="book-cover-glyph">{getCoverGlyph(title)}</span>
        </>
      )}
    </span>
  );
};
