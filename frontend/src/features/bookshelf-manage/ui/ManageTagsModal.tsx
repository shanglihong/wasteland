import React, { useEffect, useState } from 'react';
import { CheckIcon, CloseIcon, EditIcon, TrashIcon, toast } from '@/shared/ui';
import {
  createShelfTag,
  deleteShelfTag,
  renameShelfTag,
  type ShelfTag,
} from '@/entities/bookshelf';
import { ShelfModal } from './ShelfModal';
import './ManageTagsModal.css';

export interface ManageTagsModalProps {
  isOpen: boolean;
  tags: readonly ShelfTag[];
  tagCounts: Readonly<Record<string, number>>;
  onClose: () => void;
  onTagDeleted?: (tagId: string) => void;
}

export const ManageTagsModal: React.FC<ManageTagsModalProps> = ({
  isOpen,
  tags,
  tagCounts,
  onClose,
  onTagDeleted,
}) => {
  const [newTagName, setNewTagName] = useState('');
  const [createError, setCreateError] = useState<string | null>(null);
  const [editingTagId, setEditingTagId] = useState<string | null>(null);
  const [editingName, setEditingName] = useState('');
  const [editError, setEditError] = useState<string | null>(null);
  const [confirmDeleteId, setConfirmDeleteId] = useState<string | null>(null);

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
  }, [isOpen]);

  const handleCreate = (event: React.FormEvent) => {
    event.preventDefault();
    const result = createShelfTag(newTagName);
    if (result.error) {
      setCreateError(result.error);
      return;
    }
    if (result.tag) {
      setNewTagName('');
      setCreateError(null);
      toast.success(`已创建标签「${result.tag.name}」`);
    }
  };

  const handleStartRename = (tag: ShelfTag) => {
    setConfirmDeleteId(null);
    setEditingTagId(tag.id);
    setEditingName(tag.name);
    setEditError(null);
  };

  const handleSaveRename = (tagId: string) => {
    const result = renameShelfTag(tagId, editingName);
    if (result.error) {
      setEditError(result.error);
      return;
    }
    setEditingTagId(null);
    setEditingName('');
    setEditError(null);
    toast.success('标签已重命名');
  };

  const handleConfirmDelete = (tag: ShelfTag) => {
    deleteShelfTag(tag.id);
    onTagDeleted?.(tag.id);
    setConfirmDeleteId(null);
    toast.success(`已删除标签「${tag.name}」`);
  };

  return (
    <ShelfModal
      isOpen={isOpen}
      title="管理书架标签"
      headerExtra={
        <p className="shelf-modal-subtitle">
          支持多选归类；删除标签仅解除关联，不影响书籍与笔记
        </p>
      }
      closeLabel="关闭标签管理弹窗"
      panelClassName="manage-tags-modal-panel"
      bodyClassName="manage-tags-body"
      footerClassName="manage-tags-footer"
      footer={
        <>
          <span className="manage-tags-footer-count">
            共 {tags.length} 个标签
          </span>
          <button
            type="button"
            className="shelf-modal-btn shelf-modal-btn--ghost"
            onClick={onClose}
          >
            完成
          </button>
        </>
      }
      onClose={onClose}
    >
      <form className="manage-tags-create-form" onSubmit={handleCreate}>
        <input
          type="text"
          className="shelf-modal-input"
          value={newTagName}
          onChange={(event) => {
            setNewTagName(event.target.value);
            if (createError) {
              setCreateError(null);
            }
          }}
          placeholder="输入新标签名称，如：经济学、人物传记"
          aria-label="新标签名称"
        />
        <button
          type="submit"
          className="shelf-modal-btn shelf-modal-btn--primary"
          disabled={!newTagName.trim()}
        >
          添加
        </button>
      </form>
      {createError && (
        <p className="manage-tags-error" role="alert">
          {createError}
        </p>
      )}

      {tags.length === 0 ? (
        <p className="manage-tags-empty">
          暂无自定义标签，可先在上方创建一个常用主题标签。
        </p>
      ) : (
        <ul className="manage-tags-list" aria-label="已有书架标签列表">
          {tags.map((tag) => {
            const count = tagCounts[tag.id] ?? 0;
            const isEditing = editingTagId === tag.id;
            const isConfirmingDelete = confirmDeleteId === tag.id;

            return (
              <li key={tag.id} className="manage-tags-row">
                {isEditing ? (
                  <div className="manage-tags-edit-wrap">
                    <div className="manage-tags-edit-controls">
                      <input
                        type="text"
                        className="shelf-modal-input manage-tags-edit-input"
                        value={editingName}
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
                            handleSaveRename(tag.id);
                          } else if (event.key === 'Escape') {
                            event.stopPropagation();
                            setEditingTagId(null);
                            setEditError(null);
                          }
                        }}
                        aria-label={`重命名标签 ${tag.name}`}
                      />
                      <button
                        type="button"
                        className="manage-tags-icon-btn"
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
                        onClick={() => handleSaveRename(tag.id)}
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
                        onClick={() => setConfirmDeleteId(null)}
                        aria-label="取消删除"
                        title="取消"
                      >
                        <CloseIcon size={12} />
                      </button>
                      <button
                        type="button"
                        className="manage-tags-icon-btn manage-tags-icon-btn--danger"
                        onClick={() => handleConfirmDelete(tag)}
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
                          onClick={() => handleStartRename(tag)}
                          aria-label={`重命名标签 ${tag.name}`}
                          title="重命名"
                        >
                          <EditIcon size={13} />
                        </button>
                        <button
                          type="button"
                          className="manage-tags-icon-btn manage-tags-icon-btn--danger-ghost"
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
    </ShelfModal>
  );
};
