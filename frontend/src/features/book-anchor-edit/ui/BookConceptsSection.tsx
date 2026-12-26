import React, { useEffect, useId, useRef, useState } from 'react';
import { PlusIcon, TrashIcon, toast } from '@/shared/ui';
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

const CONCEPT_POPOVER_MIN_WIDTH = 300;
const CONCEPT_POPOVER_MAX_WIDTH = 440;
const VIEWPORT_EDGE_PADDING = 20;

function estimatePopoverWidth(): number {
  if (typeof window === 'undefined') {
    return CONCEPT_POPOVER_MAX_WIDTH;
  }
  return Math.min(
    CONCEPT_POPOVER_MAX_WIDTH,
    Math.max(CONCEPT_POPOVER_MIN_WIDTH, window.innerWidth * 0.24),
  );
}

export const BookConceptsSection: React.FC<BookConceptsSectionProps> = ({
  bookId,
  concepts,
}) => {
  const editorRef = useRef<HTMLFormElement>(null);
  const nameInputRef = useRef<HTMLInputElement>(null);
  const nameFieldId = useId();
  const descFieldId = useId();

  const [editorMode, setEditorMode] = useState<ConceptEditorMode>(null);
  const [nameDraft, setNameDraft] = useState('');
  const [descDraft, setDescDraft] = useState('');
  const [formError, setFormError] = useState<string | null>(null);
  const [hoveredConceptId, setHoveredConceptId] = useState<string | null>(null);
  const [popoverAlign, setPopoverAlign] = useState<'start' | 'end'>('start');

  useEffect(() => {
    setEditorMode(null);
    setNameDraft('');
    setDescDraft('');
    setFormError(null);
    setHoveredConceptId(null);
  }, [bookId]);

  useEffect(() => {
    if (!editorMode) {
      return;
    }
    const frameId = window.requestAnimationFrame(() => {
      const reducedMotion = window.matchMedia?.(
        '(prefers-reduced-motion: reduce)',
      ).matches;
      editorRef.current?.scrollIntoView({
        behavior: reducedMotion ? 'auto' : 'smooth',
        block: 'nearest',
      });
      nameInputRef.current?.focus();
    });
    return () => {
      window.cancelAnimationFrame(frameId);
    };
  }, [editorMode]);

  const handleOpenCreate = () => {
    setHoveredConceptId(null);
    setEditorMode({ type: 'create' });
    setNameDraft('');
    setDescDraft('');
    setFormError(null);
  };

  const handleChipClick = (concept: BookConcept) => {
    setHoveredConceptId(null);
    if (editorMode?.type === 'edit' && editorMode.conceptId === concept.id) {
      handleCancelEdit();
      return;
    }
    setEditorMode({ type: 'edit', conceptId: concept.id });
    setNameDraft(concept.name);
    setDescDraft(concept.description);
    setFormError(null);
  };

  const handleChipEnter = (
    conceptId: string,
    target: HTMLButtonElement,
  ) => {
    const rect = target.getBoundingClientRect();
    const shouldAlignEnd =
      typeof window !== 'undefined' &&
      rect.left + estimatePopoverWidth() >
        window.innerWidth - VIEWPORT_EDGE_PADDING;
    setPopoverAlign(shouldAlignEnd ? 'end' : 'start');
    setHoveredConceptId(conceptId);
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
      {editorMode && (
        <form
          ref={editorRef}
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
        <div className="book-concepts-cloud">
          {concepts.map((concept) => {
            const isEditingThis =
              editorMode?.type === 'edit' &&
              editorMode.conceptId === concept.id;
            const hasDescription = concept.description.length > 0;
            const isPopoverVisible =
              hoveredConceptId === concept.id && !isEditingThis;
            const tooltipId = `${nameFieldId}-tip-${concept.id}`;

            return (
              <div key={concept.id} className="book-concept-chip-wrap">
                <button
                  type="button"
                  className={`book-concept-chip${isEditingThis ? ' is-editing' : ''}`}
                  aria-pressed={isEditingThis}
                  aria-describedby={isPopoverVisible ? tooltipId : undefined}
                  onClick={() => handleChipClick(concept)}
                  onMouseEnter={(event) =>
                    handleChipEnter(concept.id, event.currentTarget)
                  }
                  onMouseLeave={() =>
                    setHoveredConceptId((prev) =>
                      prev === concept.id ? null : prev,
                    )
                  }
                  onFocus={(event) =>
                    handleChipEnter(concept.id, event.currentTarget)
                  }
                  onBlur={() =>
                    setHoveredConceptId((prev) =>
                      prev === concept.id ? null : prev,
                    )
                  }
                >
                  <span className="book-concept-chip-name">{concept.name}</span>
                </button>

                {isPopoverVisible && (
                  <div
                    id={tooltipId}
                    role="tooltip"
                    className={`book-concept-popover${popoverAlign === 'end' ? ' is-align-end' : ''}`}
                  >
                    <div className="book-concept-popover-head">
                      <span className="book-concept-popover-title">
                        {concept.name}
                      </span>
                      <span className="book-concept-popover-hint">
                        点击编辑
                      </span>
                    </div>
                    <p
                      className={`book-concept-popover-desc${hasDescription ? '' : ' is-empty'}`}
                    >
                      {hasDescription
                        ? concept.description
                        : '暂无说明，点击气泡即可补充。'}
                    </p>
                  </div>
                )}
              </div>
            );
          })}

          {!isCreating && (
            <button
              type="button"
              className="book-concept-chip book-concept-chip--add"
              onClick={handleOpenCreate}
            >
              <PlusIcon className="book-concepts-add-icon" />
              <span>添加概念</span>
            </button>
          )}
        </div>
      ) : (
        !editorMode && (
          <button
            type="button"
            className="book-concepts-empty"
            onClick={handleOpenCreate}
          >
            尚未提炼核心概念，点击此处填入书名、目录或高频词。
          </button>
        )
      )}
    </section>
  );
};
