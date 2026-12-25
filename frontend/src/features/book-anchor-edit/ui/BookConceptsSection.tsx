import React, { useEffect, useId, useRef, useState } from 'react';
import { EditIcon, LayersIcon, PlusIcon, TrashIcon, toast } from '@/shared/ui';
import {
  MAX_CONCEPT_DESCRIPTION_LENGTH,
  MAX_CONCEPT_NAME_LENGTH,
  addBookConcept,
  deleteBookConcept,
  updateBookConcept,
  type BookConcept,
  type ShelfTagTone,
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

const CONCEPT_CARD_TONES: readonly ShelfTagTone[] = [
  'amber',
  'ocean',
  'emerald',
  'indigo',
  'rose',
  'cyan',
];

export const BookConceptsSection: React.FC<BookConceptsSectionProps> = ({
  bookId,
  concepts,
}) => {
  const nameInputRef = useRef<HTMLInputElement>(null);
  const nameFieldId = useId();
  const descFieldId = useId();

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
    if (editorMode?.type === 'edit' && editorMode.conceptId === concept.id) {
      handleCancelEdit();
      return;
    }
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
    if (event.key === 'Escape') {
      event.preventDefault();
      handleCancelEdit();
      return;
    }
    if ((event.metaKey || event.ctrlKey) && event.key === 'Enter') {
      event.preventDefault();
      handleSubmit();
    }
  };

  const isCreating = editorMode?.type === 'create';

  return (
    <section className="book-concepts-block" aria-label="核心概念">
      <div className="book-concepts-head">
        <div className="book-concepts-title-group">
          <h2 className="book-concepts-label">
            <LayersIcon className="book-concepts-label-icon" />
            <span>核心概念</span>
          </h2>
        </div>
        {!isCreating && (
          <button
            type="button"
            className="book-concepts-add-btn"
            onClick={handleOpenCreate}
          >
            <PlusIcon className="book-concepts-add-icon" />
            <span>添加概念</span>
          </button>
        )}
      </div>

      {editorMode && (
        <form
          className="book-concept-editor"
          onSubmit={handleSubmit}
          onKeyDown={handleFormKeyDown}
          aria-label={
            editorMode.type === 'create' ? '添加核心概念' : '编辑核心概念'
          }
        >
          <div className="book-concept-editor-field">
            <label htmlFor={nameFieldId} className="book-concept-editor-label">
              概念名称
            </label>
            <input
              ref={nameInputRef}
              id={nameFieldId}
              type="text"
              className="book-concept-editor-input"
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
              rows={3}
              className="book-concept-editor-textarea"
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

          <div className="book-concept-editor-footer">
            {editorMode.type === 'edit' ? (
              <button
                type="button"
                className="book-concept-delete-btn"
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

            <div className="book-concept-editor-actions">
              <button
                type="button"
                className="book-concept-editor-btn"
                onClick={handleCancelEdit}
              >
                取消
              </button>
              <button
                type="submit"
                className="book-concept-editor-btn is-primary"
              >
                {editorMode.type === 'create' ? '添加' : '保存'}
              </button>
            </div>
          </div>
        </form>
      )}

      {concepts.length > 0 ? (
        <div className="book-concepts-grid">
          {concepts.map((concept, index) => {
            const isEditingThis =
              editorMode?.type === 'edit' &&
              editorMode.conceptId === concept.id;
            const hasDescription = concept.description.length > 0;
            const tone = CONCEPT_CARD_TONES[index % CONCEPT_CARD_TONES.length];

            return (
              <button
                key={concept.id}
                type="button"
                className={`book-concept-card shelf-tag-tone--${tone}${isEditingThis ? ' is-editing' : ''}`}
                aria-pressed={isEditingThis}
                onClick={() => handleCardClick(concept)}
              >
                <span className="book-concept-card-head">
                  <span className="book-concept-card-name">{concept.name}</span>
                  <EditIcon className="book-concept-card-edit-icon" />
                </span>
                <p
                  className={`book-concept-card-desc${hasDescription ? '' : ' is-empty'}`}
                >
                  {hasDescription ? concept.description : '点击补充概念说明'}
                </p>
              </button>
            );
          })}
        </div>
      ) : (
        !editorMode && (
          <p className="book-concepts-empty">
            尚未提炼核心概念，点击右上角「添加概念」填入书名、目录或高频词。
          </p>
        )
      )}
    </section>
  );
};
