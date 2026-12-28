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
  deleteShelfBook,
  removeBookFromShelf,
  replaceShelfBookTags,
  updateShelfBookStatus,
  upsertShelfBook,
  type ShelfBook,
  type ShelfTag,
} from '@/entities/bookshelf';
import { useBookshelfErrorHandler } from '../model/useBookshelfErrorHandler';
import { TagMultiSelect } from './TagMultiSelect';
import './BookCardActionsMenu.css';

export interface BookCardActionsMenuProps {
  book: ShelfBook;
  tags: readonly ShelfTag[];
  onBookUpdated?: (book: ShelfBook) => void;
  onBookStatusChanged?: () => void;
  onBookRemoved?: () => void;
  onTagsChanged?: () => void;
}

type MenuMode = 'menu' | 'tags';

export const BookCardActionsMenu: React.FC<BookCardActionsMenuProps> = ({
  book,
  tags,
  onBookUpdated,
  onBookStatusChanged,
  onBookRemoved,
  onTagsChanged,
}) => {
  const handleBookshelfError = useBookshelfErrorHandler();
  const [isOpen, setIsOpen] = useState(false);
  const [mode, setMode] = useState<MenuMode>('menu');
  const [confirmingRemove, setConfirmingRemove] = useState(false);
  const [draftTagIds, setDraftTagIds] = useState<string[]>(book.tagIds);
  const [isSavingTags, setIsSavingTags] = useState(false);
  const [isUpdatingStatus, setIsUpdatingStatus] = useState(false);
  const [isRemoving, setIsRemoving] = useState(false);

  const menuId = useId();
  const containerRef = useRef<HTMLDivElement>(null);
  const triggerRef = useRef<HTMLButtonElement>(null);
  const popoverRef = useRef<HTMLDivElement>(null);
  const tagsControllerRef = useRef<AbortController | null>(null);
  const latestBookTagIdsRef = useRef<string[]>(book.tagIds);
  latestBookTagIdsRef.current = book.tagIds;

  useEffect(() => {
    if (tagsControllerRef.current === null) {
      setDraftTagIds(book.tagIds);
    }
  }, [book.tagIds]);

  useEffect(() => {
    return () => {
      tagsControllerRef.current?.abort();
      tagsControllerRef.current = null;
    };
  }, []);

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

  const handleToggleStatus = async () => {
    if (isUpdatingStatus) {
      return;
    }
    const nextStatus = book.status === 'completed' ? 'reading' : 'completed';
    setIsUpdatingStatus(true);
    try {
      const updated = await updateShelfBookStatus(book.id, nextStatus);
      upsertShelfBook(updated);
      onBookStatusChanged?.();
      toast.success(
        nextStatus === 'completed'
          ? `已将《${book.title}》标记为已完成`
          : `已将《${book.title}》移回在读`,
      );
      setIsOpen(false);
    } catch (err: unknown) {
      toast.error(
        handleBookshelfError(err, '更新阅读状态失败，请稍后重试').message,
      );
    } finally {
      setIsUpdatingStatus(false);
    }
  };

  const handleTagsChange = async (nextTagIds: string[]) => {
    setDraftTagIds(nextTagIds);

    tagsControllerRef.current?.abort();
    const controller = new AbortController();
    tagsControllerRef.current = controller;
    setIsSavingTags(true);

    try {
      const updated = await replaceShelfBookTags(
        book.id,
        nextTagIds,
        controller.signal,
      );
      if (
        controller.signal.aborted ||
        tagsControllerRef.current !== controller
      ) {
        return;
      }
      setDraftTagIds(updated.tagIds);
      upsertShelfBook(updated);
      onBookUpdated?.(updated);
    } catch (err: unknown) {
      if (
        controller.signal.aborted ||
        tagsControllerRef.current !== controller ||
        (err instanceof DOMException && err.name === 'AbortError')
      ) {
        return;
      }
      setDraftTagIds(latestBookTagIdsRef.current);
      toast.error(
        handleBookshelfError(err, '更新书籍标签失败，请稍后重试').message,
      );
    } finally {
      if (tagsControllerRef.current === controller) {
        tagsControllerRef.current = null;
        setIsSavingTags(false);
      }
    }
  };

  const handleRemoveBook = async () => {
    if (isRemoving) {
      return;
    }
    setIsRemoving(true);
    try {
      await deleteShelfBook(book.id);
      removeBookFromShelf(book.id);
      onBookRemoved?.();
      setIsOpen(false);
      setConfirmingRemove(false);
      toast.success(`已将《${book.title}》移出书架`);
    } catch (err: unknown) {
      toast.error(
        handleBookshelfError(err, '移出书架失败，请稍后重试').message,
      );
    } finally {
      setIsRemoving(false);
    }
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
                disabled={isUpdatingStatus}
                onClick={() => {
                  void handleToggleStatus();
                }}
              >
                {book.status === 'completed' ? (
                  <BookOpenIcon className="book-card-menu-item-icon" />
                ) : (
                  <CheckIcon className="book-card-menu-item-icon" />
                )}
                <span>
                  {isUpdatingStatus
                    ? '更新中...'
                    : book.status === 'completed'
                      ? '移回在读'
                      : '标记为已完成'}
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
                    {isRemoving ? '移出中...' : '移出书架？'}
                  </span>
                  <div className="book-card-menu-confirm-icons">
                    <button
                      type="button"
                      className="book-card-menu-icon-btn"
                      disabled={isRemoving}
                      onClick={() => setConfirmingRemove(false)}
                      aria-label="取消移出"
                      title="取消"
                    >
                      <CloseIcon size={12} />
                    </button>
                    <button
                      type="button"
                      className="book-card-menu-icon-btn book-card-menu-icon-btn--danger"
                      disabled={isRemoving}
                      onClick={() => {
                        void handleRemoveBook();
                      }}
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
                <span className="book-card-menu-subtitle">
                  {isSavingTags ? '保存中...' : '编辑标签'}
                </span>
                {draftTagIds.length > 0 && (
                  <span className="book-card-menu-subcount">
                    {draftTagIds.length}
                  </span>
                )}
              </div>

              <TagMultiSelect
                tags={tags}
                selectedTagIds={draftTagIds}
                onChange={(nextTagIds) => {
                  void handleTagsChange(nextTagIds);
                }}
                onTagCreated={() => {
                  onTagsChanged?.();
                }}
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
