import React from 'react';
import ReactMarkdown, { type Components } from 'react-markdown';
import remarkGfm from 'remark-gfm';
import { isSafeHref, remarkHighlight, remarkUnderline } from '@/shared/lib';
import './RichTextContent.css';

export interface RichTextContentProps {
  content: string;
  compact?: boolean;
  className?: string;
}

const REMARK_PLUGINS = [remarkGfm, remarkHighlight, remarkUnderline];

const renderHeading: Components['h1'] = ({ children }) => (
  <p className="ui-richtext-heading">{children}</p>
);

const MARKDOWN_COMPONENTS: Components = {
  a: ({ href, children }) =>
    isSafeHref(href) ? (
      <a
        href={href}
        target="_blank"
        rel="noopener noreferrer"
        onClick={(event) => event.stopPropagation()}
      >
        {children}
      </a>
    ) : (
      <span>{children}</span>
    ),
  h1: renderHeading,
  h2: renderHeading,
  h3: renderHeading,
  h4: renderHeading,
  h5: renderHeading,
  h6: renderHeading,
};

export const RichTextContent: React.FC<RichTextContentProps> = React.memo(
  ({ content, compact = false, className = '' }) => {
    if (!content) {
      return null;
    }

    const rootClassName = [
      'ui-richtext',
      compact ? 'ui-richtext--compact' : '',
      className,
    ]
      .filter(Boolean)
      .join(' ');

    return (
      <div className={rootClassName}>
        <ReactMarkdown
          remarkPlugins={REMARK_PLUGINS}
          components={MARKDOWN_COMPONENTS}
          skipHtml
        >
          {content}
        </ReactMarkdown>
      </div>
    );
  },
);

RichTextContent.displayName = 'RichTextContent';
