import React, { useEffect, useState } from 'react';
import {
  CheckIcon,
  CloseIcon,
  EditIcon,
  Modal,
  TrashIcon,
  toast,
} from '@/shared/ui';
import {
  MAX_SHELF_TAGS,
  MAX_TAG_NAME_LENGTH,
  createShelfTagApi,
  deleteShelfTagApi,
  renameShelfTagApi,
  type ShelfTag,
} from '@/entities/bookshelf';
import { useBookshelfErrorHandler } from '../model/useBookshelfErrorHandler';
import './ManageTagsModal.css';

export interface ManageTagsModalProps {
  isOpen: boolean;
  tags: readonly ShelfTag[];
  tagCounts: Readonly<Record<string, number>>;
  onClose: () => void;
  onTagDeleted?: (tagId: string) => void;
  onTagsChanged?: (action: 'create' | 'rename' | 'delete', tagId: string) => void;
}

export const ManageTagsModal: React.FC<ManageTagsModalProps> = ({
  isOpen,
  tags,
  tagCounts,
  onClose,
  onTagDeleted,
  onTagsChanged,
}) => {
  const handleBookshelfError = useBookshelfErrorHandler();
  const [newTagName, setNewTagName] = useState('');
  const [createError, setCreateError] = useState<string | null>(null);
  const [editingTagId, setEditingTagId] = useState<string | null>(null);
  const [editingName, setEditingName] = useState('');
  const [editError, setEditError] = useState<string | null>(null);
  const [confirmDeleteId, setConfirmDeleteId] = useState<string | null>(null);
  const [isCreating, setIsCreating] = useState(false);
  const [busyTagId, setBusyTagId] = useState<string | null>(null);

  const isTagLimitReached = tags.length >= MAX_SHELF_TAGS;

  useEffect(() => {
    if (!isOpen) {
      return;
    }
    setNewTagName('');
    setCreateError(null);
    setEditingTagId(null);
    setEditingName('');
    setEditError(null);
    setConfirmDeleteId(null);
    setIsCreating(false);
    setBusyTagId(null);
  }, [isOpen]);

  const resolveTagErrorMessage = (err: unknown, fallback: string): string =>
    handleBookshelfError(err, fallback).message;

  const handleCreate = async (event: React.FormEvent) => {
    event.preventDefault();
    if (isCreating || isTagLimitReached) {
      return;
    }

    const trimmed = newTagName.trim();
    if (!trimmed) {
      setCreateError('请输入标签名称');
      return;
    }
    if (trimmed.length > MAX_TAG_NAME_LENGTH) {
      setCreateError(`标签名称请控制在 ${MAX_TAG_NAME_LENGTH} 个字以内`);
      return;
    }
    if (
      tags.some((tag) => tag.name.toLowerCase() === trimmed.toLowerCase())
    ) {
      setCreateError('同名书架标签已存在');
      return;
    }

    setIsCreating(true);
    setCreateError(null);
    try {
      const created = await createShelfTagApi(trimmed);
      setNewTagName('');
      toast.success(`已创建标签「${created.name}」`);
      onTagsChanged?.('create', created.id);
    } catch (err: unknown) {
      setCreateError(resolveTagErrorMessage(err, '创建标签失败，请稍后重试'));
    } finally {
      setIsCreating(false);
    }
  };

  const handleStartRename = (tag: ShelfTag) => {
    if (busyTagId !== null) {
      return;
    }
    setConfirmDeleteId(null);
    setEditingTagId(tag.id);
    setEditingName(tag.name);
    setEditError(null);
  };

  const handleSaveRename = async (tag: ShelfTag) => {
    if (busyTagId !== null) {
      return;
    }

    const trimmed = editingName.trim();
    if (!trimmed) {
      setEditError('标签名称不能为空');
      return;
    }
    if (trimmed.length > MAX_TAG_NAME_LENGTH) {
      setEditError(`标签名称请控制在 ${MAX_TAG_NAME_LENGTH} 个字以内`);
      return;
    }
    if (trimmed === tag.name) {
      setEditingTagId(null);
      setEditingName('');
      setEditError(null);
      return;
    }
    if (
      tags.some(
        (item) =>
          item.id !== tag.id &&
          item.name.toLowerCase() === trimmed.toLowerCase(),
      )
    ) {
      setEditError('同名书架标签已存在');
      return;
    }

    setBusyTagId(tag.id);
    setEditError(null);
    try {
      await renameShelfTagApi(tag.id, trimmed);
      setEditingTagId(null);
      setEditingName('');
      toast.success('标签已重命名');
      onTagsChanged?.('rename', tag.id);
    } catch (err: unknown) {
      setEditError(resolveTagErrorMessage(err, '重命名标签失败，请稍后重试'));
    } finally {
      setBusyTagId(null);
    }
  };

  const handleConfirmDelete = async (tag: ShelfTag) => {
    if (busyTagId !== null) {
      return;
    }
    setBusyTagId(tag.id);
    try {
      await deleteShelfTagApi(tag.id);
      setConfirmDeleteId(null);
      onTagDeleted?.(tag.id);
      onTagsChanged?.('delete', tag.id);
      toast.success(`已删除标签「${tag.name}」`);
    } catch (err: unknown) {
      toast.error(resolveTagErrorMessage(err, '删除标签失败，请稍后重试'));
    } finally {
      setBusyTagId(null);
    }
  };

  return (
    <Modal
      isOpen={isOpen}
      size="sm"
      title="管理书架标签"
      subtitle={`最多创建 ${MAX_SHELF_TAGS} 个标签；删除标签仅解除关联，不影响书籍与笔记`}
      closeLabel="关闭标签管理弹窗"
      bodyClassName="manage-tags-body"
      footer={
        <>
          <span className="manage-tags-footer-count">
            共 {tags.length} / {MAX_SHELF_TAGS} 个标签
          </span>
          <button
            type="button"
            className="ui-modal-btn ui-modal-btn--ghost"
            onClick={onClose}
          >
            完成
          </button>
        </>
      }
      onClose={onClose}
    >
      <form
        className="manage-tags-create-form"
        onSubmit={(event) => {
          void handleCreate(event);
        }}
      >
        <input
          type="text"
          className="ui-modal-input"
          value={newTagName}
          maxLength={MAX_TAG_NAME_LENGTH}
          disabled={isCreating || isTagLimitReached}
          onChange={(event) => {
            setNewTagName(event.target.value);
            if (createError) {
              setCreateError(null);
            }
          }}
          placeholder={
            isTagLimitReached
              ? `已达 ${MAX_SHELF_TAGS} 个标签上限，请先删除旧标签`
              : '输入新标签名称，如：经济学、人物传记'
          }
          aria-label="新标签名称"
        />
        <button
          type="submit"
          className="ui-modal-btn ui-modal-btn--primary"
          disabled={!newTagName.trim() || isCreating || isTagLimitReached}
        >
          {isCreating ? '添加中...' : '添加'}
        </button>
      </form>
      {isTagLimitReached && !createError && (
        <p className="manage-tags-limit-hint">
          自定义标签已达 {MAX_SHELF_TAGS} 个上限，删除不需要的标签后可继续新建。
        </p>
      )}
      {createError && (
        <p className="manage-tags-error" role="alert">
          {createError}
        </p>
      )}

      {tags.length === 0 ? (
        <p className="manage-tags-empty">暂无标签</p>
      ) : (
        <ul className="manage-tags-list" aria-label="已有书架标签列表">
          {tags.map((tag) => {
            const count = tag.bookCount ?? tagCounts[tag.id] ?? 0;
            const isEditing = editingTagId === tag.id;
            const isConfirmingDelete = confirmDeleteId === tag.id;
            const isRowBusy = busyTagId === tag.id;

            return (
              <li key={tag.id} className="manage-tags-row">
                {isEditing ? (
                  <div className="manage-tags-edit-wrap">
                    <div className="manage-tags-edit-controls">
                      <input
                        type="text"
                        className="ui-modal-input manage-tags-edit-input"
                        value={editingName}
                        maxLength={MAX_TAG_NAME_LENGTH}
                        disabled={isRowBusy}
                        autoFocus
                        onChange={(event) => {
                          setEditingName(event.target.value);
                          if (editError) {
                            setEditError(null);
                          }
                        }}
                        onKeyDown={(event) => {
                          if (event.key === 'Enter') {
                            event.preventDefault();
                            void handleSaveRename(tag);
                          } else if (event.key === 'Escape') {
                            event.stopPropagation();
                            if (!isRowBusy) {
                              setEditingTagId(null);
                              setEditError(null);
                            }
                          }
                        }}
                        aria-label={`重命名标签 ${tag.name}`}
                      />
                      <button
                        type="button"
                        className="manage-tags-icon-btn"
                        disabled={isRowBusy}
                        onClick={() => {
                          setEditingTagId(null);
                          setEditError(null);
                        }}
                        aria-label="取消重命名"
                        title="取消"
                      >
                        <CloseIcon size={12} />
                      </button>
                      <button
                        type="button"
                        className="manage-tags-icon-btn manage-tags-icon-btn--accent"
                        disabled={isRowBusy || !editingName.trim()}
                        onClick={() => {
                          void handleSaveRename(tag);
                        }}
                        aria-label="保存新名称"
                        title="保存"
                      >
                        <CheckIcon size={13} />
                      </button>
                    </div>
                    {editError && (
                      <p className="manage-tags-error" role="alert">
                        {editError}
                      </p>
                    )}
                  </div>
                ) : isConfirmingDelete ? (
                  <div className="manage-tags-confirm-bar">
                    <span className="manage-tags-confirm-text">
                      删除「{tag.name}」？
                      {count > 0 && (
                        <span className="manage-tags-confirm-sub">
                          将从 {count} 本书解除关联
                        </span>
                      )}
                    </span>
                    <div className="manage-tags-row-actions">
                      <button
                        type="button"
                        className="manage-tags-icon-btn"
                        disabled={isRowBusy}
                        onClick={() => setConfirmDeleteId(null)}
                        aria-label="取消删除"
                        title="取消"
                      >
                        <CloseIcon size={12} />
                      </button>
                      <button
                        type="button"
                        className="manage-tags-icon-btn manage-tags-icon-btn--danger"
                        disabled={isRowBusy}
                        onClick={() => {
                          void handleConfirmDelete(tag);
                        }}
                        aria-label={`确认删除标签 ${tag.name}`}
                        title="确认删除"
                      >
                        <CheckIcon size={13} />
                      </button>
                    </div>
                  </div>
                ) : (
                  <div className="manage-tags-display">
                    <div className="manage-tags-info">
                      <span
                        className={`manage-tags-pill shelf-tag-tone--${tag.tone}`}
                      >
                        {tag.name}
                      </span>
                    </div>
                    <div className="manage-tags-row-right">
                      <span className="manage-tags-count">{count} 本</span>
                      <div className="manage-tags-row-actions">
                        <button
                          type="button"
                          className="manage-tags-icon-btn"
                          disabled={busyTagId !== null}
                          onClick={() => handleStartRename(tag)}
                          aria-label={`重命名标签 ${tag.name}`}
                          title="重命名"
                        >
                          <EditIcon size={13} />
                        </button>
                        <button
                          type="button"
                          className="manage-tags-icon-btn manage-tags-icon-btn--danger-ghost"
                          disabled={busyTagId !== null}
                          onClick={() => {
                            setEditingTagId(null);
                            setConfirmDeleteId(tag.id);
                          }}
                          aria-label={`删除标签 ${tag.name}`}
                          title="删除"
                        >
                          <TrashIcon size={13} />
                        </button>
                      </div>
                    </div>
                  </div>
                )}
              </li>
            );
          })}
        </ul>
      )}
    </Modal>
  );
};
