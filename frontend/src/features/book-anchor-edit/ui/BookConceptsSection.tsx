import React, { useEffect, useId, useRef, useState } from 'react';
import {
  EditIcon,
  Modal,
  PlusIcon,
  TrashIcon,
  toast,
} from '@/shared/ui';
import {
  MAX_CONCEPT_DESCRIPTION_LENGTH,
  MAX_CONCEPT_NAME_LENGTH,
  addBookConcept,
  deleteBookConcept,
  updateBookConcept,
  type BookConcept,
} from '@/entities/bookshelf';
import './BookConceptsSection.css';

export interface BookConceptsSectionProps {
  bookId: string;
  concepts: readonly BookConcept[];
}

type ConceptEditorMode =
  | { type: 'create' }
  | { type: 'edit'; conceptId: string }
  | null;

function padTwo(value: number): string {
  return String(value).padStart(2, '0');
}

export const BookConceptsSection: React.FC<BookConceptsSectionProps> = ({
  bookId,
  concepts,
}) => {
  const nameInputRef = useRef<HTMLInputElement>(null);
  const idPrefix = useId();
  const headingId = `${idPrefix}-heading`;
  const formId = `${idPrefix}-form`;
  const nameFieldId = `${idPrefix}-name`;
  const descFieldId = `${idPrefix}-desc`;

  const [editorMode, setEditorMode] = useState<ConceptEditorMode>(null);
  const [nameDraft, setNameDraft] = useState('');
  const [descDraft, setDescDraft] = useState('');
  const [formError, setFormError] = useState<string | null>(null);

  useEffect(() => {
    setEditorMode(null);
    setNameDraft('');
    setDescDraft('');
    setFormError(null);
  }, [bookId]);

  useEffect(() => {
    if (!editorMode) {
      return;
    }
    const frameId = window.requestAnimationFrame(() => {
      nameInputRef.current?.focus();
    });
    return () => {
      window.cancelAnimationFrame(frameId);
    };
  }, [editorMode]);

  const handleOpenCreate = () => {
    setEditorMode({ type: 'create' });
    setNameDraft('');
    setDescDraft('');
    setFormError(null);
  };

  const handleCardClick = (concept: BookConcept) => {
    setEditorMode({ type: 'edit', conceptId: concept.id });
    setNameDraft(concept.name);
    setDescDraft(concept.description);
    setFormError(null);
  };

  const handleCancelEdit = () => {
    setEditorMode(null);
    setNameDraft('');
    setDescDraft('');
    setFormError(null);
  };

  const handleSubmit = (event?: React.FormEvent) => {
    event?.preventDefault();
    if (!editorMode) {
      return;
    }

    const result =
      editorMode.type === 'create'
        ? addBookConcept(bookId, { name: nameDraft, description: descDraft })
        : updateBookConcept(bookId, editorMode.conceptId, {
            name: nameDraft,
            description: descDraft,
          });

    if (result.error) {
      setFormError(result.error);
      nameInputRef.current?.focus();
      return;
    }

    toast.success(
      editorMode.type === 'create' ? '已添加核心概念' : '核心概念已更新',
    );
    handleCancelEdit();
  };

  const handleDelete = () => {
    if (editorMode?.type !== 'edit') {
      return;
    }
    deleteBookConcept(bookId, editorMode.conceptId);
    toast.success('已移除该核心概念');
    handleCancelEdit();
  };

  const handleFormKeyDown = (event: React.KeyboardEvent) => {
    if (event.nativeEvent.isComposing) {
      return;
    }
    if ((event.metaKey || event.ctrlKey) && event.key === 'Enter') {
      event.preventDefault();
      handleSubmit();
    }
  };

  const isEditMode = editorMode?.type === 'edit';
  const canSubmit = nameDraft.trim().length > 0;
  const formattedCount = padTwo(concepts.length);

  return (
    <section className="book-concepts-section" aria-labelledby={headingId}>
      <header className="book-concepts-header">
        <div className="book-concepts-heading">
          <h2 id={headingId} className="book-concepts-title">
            核心概念
          </h2>
          <span
            className="book-concepts-count"
            aria-label={`共 ${concepts.length} 个核心概念`}
          >
            {formattedCount}
          </span>
        </div>

        <button
          type="button"
          className="book-concepts-add-btn"
          onClick={handleOpenCreate}
        >
          <PlusIcon className="book-concepts-add-icon" />
          <span>添加概念</span>
        </button>
      </header>

      {concepts.length === 0 ? (
        <button
          type="button"
          className="book-concepts-empty"
          onClick={handleOpenCreate}
        >
          <span className="book-concepts-empty-title">暂无核心概念</span>
          <span className="book-concepts-empty-desc">
            提炼本书反复出现的关键术语、框架或心智模型，点击即可添加。
          </span>
        </button>
      ) : (
        <div className="book-concepts-grid">
          {concepts.map((concept, index) => {
            const hasDescription = concept.description.trim().length > 0;
            return (
              <button
                key={concept.id}
                type="button"
                className="book-concept-card"
                onClick={() => handleCardClick(concept)}
                title={`点击编辑「${concept.name}」`}
              >
                <span className="book-concept-card-index" aria-hidden="true">
                  {padTwo(index + 1)}
                </span>

                <span className="book-concept-card-body">
                  <span className="book-concept-card-head">
                    <span className="book-concept-card-title">
                      {concept.name}
                    </span>
                    <EditIcon
                      className="book-concept-card-edit-icon"
                      strokeWidth={1.55}
                    />
                  </span>

                  <span
                    className={`book-concept-card-desc${hasDescription ? '' : ' is-empty'}`}
                  >
                    {hasDescription
                      ? concept.description
                      : '暂无说明，点击卡片补充你对这个概念的理解。'}
                  </span>
                </span>
              </button>
            );
          })}
        </div>
      )}

      <Modal
        isOpen={editorMode !== null}
        size="sm"
        title={isEditMode ? '编辑核心概念' : '添加核心概念'}
        closeLabel="关闭核心概念弹窗"
        onClose={handleCancelEdit}
        footer={
          <>
            {isEditMode ? (
              <button
                type="button"
                className="ui-modal-btn book-concept-delete-btn"
                onClick={handleDelete}
              >
                <TrashIcon className="book-concept-delete-icon" />
                <span>删除</span>
              </button>
            ) : (
              <span className="book-concept-editor-hint">
                Cmd/Ctrl + Enter 保存
              </span>
            )}

            <div className="ui-modal-footer-actions">
              <button
                type="button"
                className="ui-modal-btn ui-modal-btn--ghost"
                onClick={handleCancelEdit}
              >
                取消
              </button>
              <button
                type="submit"
                form={formId}
                className="ui-modal-btn ui-modal-btn--primary"
                disabled={!canSubmit}
              >
                {isEditMode ? '保存' : '添加'}
              </button>
            </div>
          </>
        }
      >
        <form
          id={formId}
          className="book-concept-modal-form"
          onSubmit={handleSubmit}
          onKeyDown={handleFormKeyDown}
        >
          <div className="book-concept-editor-field">
            <label htmlFor={nameFieldId} className="book-concept-editor-label">
              概念名称
            </label>
            <input
              ref={nameInputRef}
              id={nameFieldId}
              type="text"
              autoComplete="off"
              className="ui-modal-input"
              maxLength={MAX_CONCEPT_NAME_LENGTH}
              value={nameDraft}
              onChange={(event) => {
                setNameDraft(event.target.value);
                if (formError) {
                  setFormError(null);
                }
              }}
              placeholder="例如：分税制、前景理论、杠杆点..."
            />
          </div>

          <div className="book-concept-editor-field">
            <div className="book-concept-editor-label-row">
              <label
                htmlFor={descFieldId}
                className="book-concept-editor-label"
              >
                概念说明（选填）
              </label>
              <span className="book-concept-editor-count">
                {descDraft.trim().length}/{MAX_CONCEPT_DESCRIPTION_LENGTH}
              </span>
            </div>
            <textarea
              id={descFieldId}
              rows={4}
              className="ui-modal-textarea"
              maxLength={MAX_CONCEPT_DESCRIPTION_LENGTH}
              value={descDraft}
              onChange={(event) => {
                setDescDraft(event.target.value);
                if (formError) {
                  setFormError(null);
                }
              }}
              placeholder="写下你对这个概念的理解、定义或关键上下文..."
            />
          </div>

          {formError && (
            <p className="book-concept-editor-error" role="alert">
              {formError}
            </p>
          )}
        </form>
      </Modal>
    </section>
  );
};
