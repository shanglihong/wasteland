import React, { useEffect, useId, useRef, useState } from 'react';
import { useDismissableLayer } from '@/shared/lib';
import {
  BookOpenIcon,
  CheckIcon,
  ChevronLeftIcon,
  CloseIcon,
  MoreVerticalIcon,
  TagIcon,
  TrashIcon,
  toast,
} from '@/shared/ui';
import {
  removeBookFromShelf,
  setBookStatus,
  updateBookTags,
  type ShelfBook,
  type ShelfTag,
} from '@/entities/bookshelf';
import { TagMultiSelect } from './TagMultiSelect';
import './BookCardActionsMenu.css';

export interface BookCardActionsMenuProps {
  book: ShelfBook;
  tags: readonly ShelfTag[];
}

type MenuMode = 'menu' | 'tags';

export const BookCardActionsMenu: React.FC<BookCardActionsMenuProps> = ({
  book,
  tags,
}) => {
  const [isOpen, setIsOpen] = useState(false);
  const [mode, setMode] = useState<MenuMode>('menu');
  const [confirmingRemove, setConfirmingRemove] = useState(false);

  const menuId = useId();
  const containerRef = useRef<HTMLDivElement>(null);
  const triggerRef = useRef<HTMLButtonElement>(null);
  const popoverRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (!isOpen || mode !== 'menu') {
      return;
    }
    popoverRef.current?.focus();
  }, [isOpen, mode]);

  useDismissableLayer({
    isOpen,
    containerRef,
    onDismiss: (restoreFocus) => {
      setIsOpen(false);
      setMode('menu');
      setConfirmingRemove(false);
      if (restoreFocus) {
        triggerRef.current?.focus();
      }
    },
  });

  const handleToggleOpen = () => {
    setIsOpen((prev) => {
      const next = !prev;
      if (next) {
        setMode('menu');
        setConfirmingRemove(false);
      }
      return next;
    });
  };

  const handleToggleStatus = () => {
    const nextStatus = book.status === 'completed' ? 'reading' : 'completed';
    setBookStatus(book.id, nextStatus);
    toast.success(
      nextStatus === 'completed'
        ? `已将《${book.title}》标记为已完成`
        : `已将《${book.title}》移回在读`,
    );
    setIsOpen(false);
  };

  const handleTagsChange = (nextTagIds: string[]) => {
    updateBookTags(book.id, nextTagIds);
  };

  const handleRemoveBook = () => {
    removeBookFromShelf(book.id);
    setIsOpen(false);
    setConfirmingRemove(false);
    toast.success(`已将《${book.title}》移出书架`);
  };

  return (
    <div ref={containerRef} className="book-card-menu">
      <button
        ref={triggerRef}
        type="button"
        className={`book-card-menu-trigger${isOpen ? ' is-open' : ''}`}
        aria-haspopup="menu"
        aria-expanded={isOpen}
        aria-controls={isOpen ? menuId : undefined}
        aria-label={`管理《${book.title}》`}
        title="更多操作"
        onClick={handleToggleOpen}
      >
        <MoreVerticalIcon className="book-card-menu-trigger-icon" />
      </button>

      {isOpen && (
        <div
          ref={popoverRef}
          id={menuId}
          className="book-card-menu-popover"
          role={mode === 'menu' ? 'menu' : 'dialog'}
          aria-label={`管理《${book.title}》`}
          tabIndex={-1}
        >
          {mode === 'menu' && (
            <div className="book-card-menu-list">
              <button
                type="button"
                role="menuitem"
                className="book-card-menu-item"
                onClick={handleToggleStatus}
              >
                {book.status === 'completed' ? (
                  <BookOpenIcon className="book-card-menu-item-icon" />
                ) : (
                  <CheckIcon className="book-card-menu-item-icon" />
                )}
                <span>
                  {book.status === 'completed' ? '移回在读' : '标记为已完成'}
                </span>
              </button>

              <button
                type="button"
                role="menuitem"
                className="book-card-menu-item"
                onClick={() => {
                  setConfirmingRemove(false);
                  setMode('tags');
                }}
              >
                <TagIcon className="book-card-menu-item-icon" />
                <span>编辑标签</span>
              </button>

              <div className="book-card-menu-divider" role="separator" />

              {confirmingRemove ? (
                <div
                  className="book-card-menu-confirm-row"
                  role="group"
                  aria-label="确认移出书架"
                >
                  <span className="book-card-menu-confirm-label">
                    移出书架？
                  </span>
                  <div className="book-card-menu-confirm-icons">
                    <button
                      type="button"
                      className="book-card-menu-icon-btn"
                      onClick={() => setConfirmingRemove(false)}
                      aria-label="取消移出"
                      title="取消"
                    >
                      <CloseIcon size={12} />
                    </button>
                    <button
                      type="button"
                      className="book-card-menu-icon-btn book-card-menu-icon-btn--danger"
                      onClick={handleRemoveBook}
                      aria-label="确认移出书架"
                      title="确认移出"
                    >
                      <CheckIcon size={13} />
                    </button>
                  </div>
                </div>
              ) : (
                <button
                  type="button"
                  role="menuitem"
                  className="book-card-menu-item book-card-menu-item--danger"
                  onClick={() => setConfirmingRemove(true)}
                >
                  <TrashIcon className="book-card-menu-item-icon" />
                  <span>从书架移除</span>
                </button>
              )}
            </div>
          )}

          {mode === 'tags' && (
            <div className="book-card-menu-subpanel">
              <div className="book-card-menu-subhead">
                <button
                  type="button"
                  className="book-card-menu-icon-btn"
                  onClick={() => setMode('menu')}
                  aria-label="返回操作菜单"
                  title="返回"
                >
                  <ChevronLeftIcon size={13} />
                </button>
                <span className="book-card-menu-subtitle">编辑标签</span>
                {book.tagIds.length > 0 && (
                  <span className="book-card-menu-subcount">
                    {book.tagIds.length}
                  </span>
                )}
              </div>

              <TagMultiSelect
                tags={tags}
                selectedTagIds={book.tagIds}
                onChange={handleTagsChange}
                compact
                autoFocus
                placeholder="搜索或输入新标签..."
                ariaLabel={`编辑《${book.title}》的标签`}
              />
            </div>
          )}
        </div>
      )}
    </div>
  );
};
