import React from 'react';
import type { NoteType } from '@/entities/bookshelf';

export interface NoteTypeIconProps {
  type: NoteType;
  className?: string;
}

export const NoteTypeIcon: React.FC<NoteTypeIconProps> = ({
  type,
  className = '',
}) => {
  const combinedClass = `frag-type-icon frag-type-icon--${type}${className ? ` ${className}` : ''}`;

  switch (type) {
    case 'quote':
      return (
        <svg
          className={combinedClass}
          viewBox="0 0 24 24"
          fill="none"
          aria-hidden="true"
        >
          <path
            d="M9.5 11H6.5C5.95 11 5.5 10.55 5.5 10V7.5C5.5 6.95 5.95 6.5 6.5 6.5H9C9.55 6.5 10 6.95 10 7.5V11C10 14 8.5 16 6 17.2M18.5 11H15.5C14.95 11 14.5 10.55 14.5 10V7.5C14.5 6.95 14.95 6.5 15.5 6.5H18C18.55 6.5 19 6.95 19 7.5V11C19 14 17.5 16 15 17.2"
            stroke="currentColor"
            strokeWidth="1.7"
            strokeLinecap="round"
            strokeLinejoin="round"
          />
        </svg>
      );
    case 'story':
      return (
        <svg
          className={combinedClass}
          viewBox="0 0 24 24"
          fill="none"
          aria-hidden="true"
        >
          <path
            d="M6.5 4.5H17.5A1.5 1.5 0 0 1 19 6V19.5L12 15.5L5 19.5V6A1.5 1.5 0 0 1 6.5 4.5Z"
            stroke="currentColor"
            strokeWidth="1.7"
            strokeLinecap="round"
            strokeLinejoin="round"
          />
        </svg>
      );
    case 'association':
      return (
        <svg
          className={combinedClass}
          viewBox="0 0 24 24"
          fill="none"
          aria-hidden="true"
        >
          <path
            d="M12 3.5L14 9.5L20 11.5L14 13.5L12 19.5L10 13.5L4 11.5L10 9.5L12 3.5Z"
            stroke="currentColor"
            strokeWidth="1.7"
            strokeLinecap="round"
            strokeLinejoin="round"
          />
        </svg>
      );
    case 'question':
      return (
        <svg
          className={combinedClass}
          viewBox="0 0 24 24"
          fill="none"
          aria-hidden="true"
        >
          <circle
            cx="12"
            cy="12"
            r="8.5"
            stroke="currentColor"
            strokeWidth="1.7"
          />
          <path
            d="M9.6 9.5C9.9 8.2 10.9 7.5 12.1 7.5C13.5 7.5 14.5 8.4 14.5 9.6C14.5 10.6 13.9 11.2 13 11.7C12.3 12.1 12 12.6 12 13.4"
            stroke="currentColor"
            strokeWidth="1.7"
            strokeLinecap="round"
          />
          <circle cx="12" cy="16.4" r="0.9" fill="currentColor" />
        </svg>
      );
    case 'insight':
      return (
        <svg
          className={combinedClass}
          viewBox="0 0 24 24"
          fill="none"
          aria-hidden="true"
        >
          <path
            d="M9.5 18H14.5M10.2 20.5H13.8M12 3.8A6 6 0 0 0 8.2 14.5C8.8 15 9.2 15.7 9.4 16.5H14.6C14.8 15.7 15.2 15 15.8 14.5A6 6 0 0 0 12 3.8Z"
            stroke="currentColor"
            strokeWidth="1.7"
            strokeLinecap="round"
            strokeLinejoin="round"
          />
        </svg>
      );
    case 'emotion':
      return (
        <svg
          className={combinedClass}
          viewBox="0 0 24 24"
          fill="none"
          aria-hidden="true"
        >
          <path
            d="M12 19.2C12 19.2 4.5 14.6 4.5 9.4A4.2 4.2 0 0 1 12 6.8A4.2 4.2 0 0 1 19.5 9.4C19.5 14.6 12 19.2 12 19.2Z"
            stroke="currentColor"
            strokeWidth="1.7"
            strokeLinecap="round"
            strokeLinejoin="round"
          />
        </svg>
      );
    case 'action':
      return (
        <svg
          className={combinedClass}
          viewBox="0 0 24 24"
          fill="none"
          aria-hidden="true"
        >
          <path
            d="M13.2 3.5L6.2 13H11.8L10.8 20.5L17.8 11H12.2L13.2 3.5Z"
            stroke="currentColor"
            strokeWidth="1.7"
            strokeLinecap="round"
            strokeLinejoin="round"
          />
        </svg>
      );
  }
};
