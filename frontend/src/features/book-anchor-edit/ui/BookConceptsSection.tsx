import React, { useEffect, useId, useRef, useState } from 'react';
import { useDispatch } from 'react-redux';
import {
  EditIcon,
  Modal,
  PlusIcon,
  TrashIcon,
  toast,
} from '@/shared/ui';
import {
  MAX_BOOK_CONCEPTS,
  MAX_CONCEPT_DESCRIPTION_LENGTH,
  MAX_CONCEPT_NAME_LENGTH,
  createBookConceptApi,
  deleteBookConceptApi,
  resolveBookshelfApiError,
  syncBookConcepts,
  updateBookConceptApi,
  type BookConcept,
} from '@/entities/bookshelf';
import {
  clearCurrentUser,
  setCurrentUserWeReadBinding,
} from '@/entities/user';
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

function validateConceptDraft(
  nameRaw: string,
  descRaw: string,
): { name: string; description: string } | { error: string } {
  const name = nameRaw.trim();
  const description = descRaw.trim();
  if (!name) {
    return { error: '请输入概念名称' };
  }
  if (name.length > MAX_CONCEPT_NAME_LENGTH) {
    return { error: `概念名称请控制在 ${MAX_CONCEPT_NAME_LENGTH} 个字以内` };
  }
  if (description.length > MAX_CONCEPT_DESCRIPTION_LENGTH) {
    return {
      error: `概念说明请控制在 ${MAX_CONCEPT_DESCRIPTION_LENGTH} 个字以内`,
    };
  }
  return { name, description };
}

export const BookConceptsSection: React.FC<BookConceptsSectionProps> = ({
  bookId,
  concepts,
}) => {
  const dispatch = useDispatch();
  const handleConceptApiError = (error: unknown, fallbackMessage: string) => {
    const resolved = resolveBookshelfApiError(error, fallbackMessage);
    if (resolved.kind === 'unauthorized') {
      dispatch(clearCurrentUser());
    } else if (resolved.kind === 'unbound') {
      dispatch(setCurrentUserWeReadBinding({ bound: false }));
    }
    return resolved;
  };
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
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [isDeleting, setIsDeleting] = useState(false);

  const isBusy = isSubmitting || isDeleting;
  const isConceptLimitReached = concepts.length >= MAX_BOOK_CONCEPTS;

  useEffect(() => {
    setEditorMode(null);
    setNameDraft('');
    setDescDraft('');
    setFormError(null);
    setIsSubmitting(false);
    setIsDeleting(false);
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
    if (isConceptLimitReached) {
      toast.error(`单本书最多创建 ${MAX_BOOK_CONCEPTS} 个核心概念`);
      return;
    }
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
    if (isBusy) {
      return;
    }
    setEditorMode(null);
    setNameDraft('');
    setDescDraft('');
    setFormError(null);
  };

  const handleSubmit = async (event?: React.FormEvent) => {
    event?.preventDefault();
    if (!editorMode || isBusy) {
      return;
    }

    const validated = validateConceptDraft(nameDraft, descDraft);
    if ('error' in validated) {
      setFormError(validated.error);
      nameInputRef.current?.focus();
      return;
    }

    const editingId = editorMode.type === 'edit' ? editorMode.conceptId : null;
    if (
      concepts.some(
        (item) =>
          item.id !== editingId &&
          item.name.toLowerCase() === validated.name.toLowerCase(),
      )
    ) {
      setFormError('本书已存在同名核心概念');
      nameInputRef.current?.focus();
      return;
    }

    setIsSubmitting(true);
    setFormError(null);
    try {
      if (editorMode.type === 'create') {
        const created = await createBookConceptApi(bookId, validated);
        syncBookConcepts(bookId, [...concepts, created]);
        toast.success('已添加核心概念');
      } else {
        const updated = await updateBookConceptApi(
          bookId,
          editorMode.conceptId,
          validated,
        );
        syncBookConcepts(
          bookId,
          concepts.map((item) => (item.id === updated.id ? updated : item)),
        );
        toast.success('核心概念已更新');
      }
      setEditorMode(null);
      setNameDraft('');
      setDescDraft('');
    } catch (err: unknown) {
      const resolved = handleConceptApiError(
        err,
        editorMode.type === 'create'
          ? '添加核心概念失败，请稍后重试'
          : '更新核心概念失败，请稍后重试',
      );
      if (resolved.kind === 'unauthorized') {
        return;
      }
      setFormError(resolved.message);
      nameInputRef.current?.focus();
    } finally {
      setIsSubmitting(false);
    }
  };

  const handleDelete = async () => {
    if (editorMode?.type !== 'edit' || isBusy) {
      return;
    }
    const targetId = editorMode.conceptId;
    setIsDeleting(true);
    setFormError(null);
    try {
      await deleteBookConceptApi(bookId, targetId);
      syncBookConcepts(
        bookId,
        concepts.filter((item) => item.id !== targetId),
      );
      toast.success('已移除该核心概念');
      setEditorMode(null);
      setNameDraft('');
      setDescDraft('');
    } catch (err: unknown) {
      const resolved = handleConceptApiError(
        err,
        '删除核心概念失败，请稍后重试',
      );
      if (resolved.kind === 'unauthorized') {
        return;
      }
      setFormError(resolved.message);
    } finally {
      setIsDeleting(false);
    }
  };

  const handleFormKeyDown = (event: React.KeyboardEvent) => {
    if (event.nativeEvent.isComposing) {
      return;
    }
    if ((event.metaKey || event.ctrlKey) && event.key === 'Enter') {
      event.preventDefault();
      void handleSubmit();
    }
  };

  const isEditMode = editorMode?.type === 'edit';
  const canSubmit = nameDraft.trim().length > 0 && !isBusy;
  const formattedCount = padTwo(concepts.length);
  const detailedConcepts = concepts.filter(
    (item) => item.description.trim().length > 0,
  );
  const briefConcepts = concepts.filter(
    (item) => item.description.trim().length === 0,
  );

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
        <div className="book-concepts-list">
          {detailedConcepts.length > 0 && (
            <div className="book-concepts-grid">
              {detailedConcepts.map((concept, index) => (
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

                    <span className="book-concept-card-desc">
                      {concept.description}
                    </span>
                  </span>
                </button>
              ))}
            </div>
          )}

          {briefConcepts.length > 0 && (
            <div className="book-concepts-chips">
              {briefConcepts.map((concept, index) => (
                <button
                  key={concept.id}
                  type="button"
                  className="book-concept-chip"
                  onClick={() => handleCardClick(concept)}
                  title={`点击编辑或补充「${concept.name}」的说明`}
                >
                  <span className="book-concept-card-index" aria-hidden="true">
                    {padTwo(detailedConcepts.length + index + 1)}
                  </span>
                  <span className="book-concept-chip-title">
                    {concept.name}
                  </span>
                  <EditIcon
                    className="book-concept-chip-edit-icon"
                    strokeWidth={1.55}
                  />
                </button>
              ))}
            </div>
          )}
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
                disabled={isBusy}
                onClick={() => {
                  void handleDelete();
                }}
              >
                <TrashIcon className="book-concept-delete-icon" />
                <span>{isDeleting ? '删除中...' : '删除'}</span>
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
                disabled={isBusy}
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
                {isSubmitting
                  ? isEditMode
                    ? '保存中...'
                    : '添加中...'
                  : isEditMode
                    ? '保存'
                    : '添加'}
              </button>
            </div>
          </>
        }
      >
        <form
          id={formId}
          className="book-concept-modal-form"
          onSubmit={(event) => {
            void handleSubmit(event);
          }}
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
              disabled={isBusy}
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
              disabled={isBusy}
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
