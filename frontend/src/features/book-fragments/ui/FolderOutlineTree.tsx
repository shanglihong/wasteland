import React from 'react';
import type { FolderHeading } from '@/entities/bookshelf';

export interface OutlineH1Node {
  heading: FolderHeading;
  children: FolderHeading[];
}

export interface FolderOutlineTreeProps {
  items: readonly OutlineH1Node[];
  activeHeadingId: string | null;
  onSelect: (headingId: string) => void;
}

export const FolderOutlineTree: React.FC<FolderOutlineTreeProps> = ({
  items,
  activeHeadingId,
  onSelect,
}) => {
  if (items.length === 0) {
    return null;
  }

  return (
    <aside className="frag-outline-aside" aria-label="本节目录">
      <div className="frag-outline-head">目录</div>
      <nav className="frag-outline-tree" aria-label="章内一二级标题导航">
        {items.map((node, h1Index) => {
          const h1Number = String(h1Index + 1).padStart(2, '0');
          const isH1Active = activeHeadingId === node.heading.id;

          return (
            <div key={node.heading.id} className="frag-outline-group">
              <button
                type="button"
                className={`frag-outline-item is-h1${isH1Active ? ' is-active' : ''}`}
                aria-current={isH1Active ? 'location' : undefined}
                title={node.heading.title}
                onClick={() => onSelect(node.heading.id)}
              >
                <span className="frag-outline-index">{h1Number}</span>
                <span className="frag-outline-text">{node.heading.title}</span>
              </button>

              {node.children.length > 0 && (
                <div className="frag-outline-branch">
                  {node.children.map((h2, h2Index) => {
                    const isH2Active = activeHeadingId === h2.id;
                    return (
                      <button
                        key={h2.id}
                        type="button"
                        className={`frag-outline-item is-h2${isH2Active ? ' is-active' : ''}`}
                        aria-current={isH2Active ? 'location' : undefined}
                        title={h2.title}
                        onClick={() => onSelect(h2.id)}
                      >
                        <span className="frag-outline-index">
                          {`${h1Number}.${h2Index + 1}`}
                        </span>
                        <span className="frag-outline-text">{h2.title}</span>
                      </button>
                    );
                  })}
                </div>
              )}
            </div>
          );
        })}
      </nav>
    </aside>
  );
};
