import React from 'react';
import type { FolderHeading } from '@/entities/bookshelf';

export interface OutlineH1Node {
  heading: FolderHeading;
  children: FolderHeading[];
}

export interface FolderOutlineTreeProps {
  items: readonly OutlineH1Node[];
  activeHeadingId: string | null;
  dropHeadingId?: string | null;
  onSelect: (headingId: string) => void;
  onHeadingDragOver?: (
    headingId: string,
    event: React.DragEvent<HTMLElement>,
  ) => void;
  onHeadingDrop?: (
    headingId: string,
    event: React.DragEvent<HTMLElement>,
  ) => void;
}

export const FolderOutlineTree: React.FC<FolderOutlineTreeProps> = ({
  items,
  activeHeadingId,
  dropHeadingId = null,
  onSelect,
  onHeadingDragOver,
  onHeadingDrop,
}) => {
  if (items.length === 0) {
    return null;
  }

  const renderOutlineItem = (
    heading: FolderHeading,
    indexLabel: string,
    levelClass: 'is-h1' | 'is-h2',
  ) => {
    const isActive = activeHeadingId === heading.id;
    const isDropTarget = dropHeadingId === heading.id;
    return (
      <button
        key={heading.id}
        type="button"
        className={`frag-outline-item ${levelClass}${isActive ? ' is-active' : ''}${isDropTarget ? ' is-drop-target' : ''}`}
        aria-current={isActive ? 'location' : undefined}
        title={heading.title}
        onClick={() => onSelect(heading.id)}
        onDragOver={
          onHeadingDragOver
            ? (event) => onHeadingDragOver(heading.id, event)
            : undefined
        }
        onDrop={
          onHeadingDrop
            ? (event) => onHeadingDrop(heading.id, event)
            : undefined
        }
      >
        <span className="frag-outline-index">{indexLabel}</span>
        <span className="frag-outline-text">{heading.title}</span>
      </button>
    );
  };

  return (
    <aside className="frag-outline-aside" aria-label="本节目录">
      <div className="frag-outline-head">目录</div>
      <nav className="frag-outline-tree" aria-label="章内一二级标题导航">
        {items.map((node, h1Index) => {
          const h1Number = String(h1Index + 1).padStart(2, '0');
          return (
            <div key={node.heading.id} className="frag-outline-group">
              {renderOutlineItem(node.heading, h1Number, 'is-h1')}
              {node.children.length > 0 && (
                <div className="frag-outline-branch">
                  {node.children.map((h2, h2Index) =>
                    renderOutlineItem(
                      h2,
                      `${h1Number}.${h2Index + 1}`,
                      'is-h2',
                    ),
                  )}
                </div>
              )}
            </div>
          );
        })}
      </nav>
    </aside>
  );
};
