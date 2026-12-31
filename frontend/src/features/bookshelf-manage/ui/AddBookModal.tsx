import React, { useEffect, useId, useMemo, useRef, useState } from 'react';
import {
  CheckIcon,
  CloudSyncIcon,
  Modal,
  SearchIcon,
  toast,
} from '@/shared/ui';
import {
  BookCover,
  MAX_READING_BOOKS,
  MAX_READING_GOAL_LENGTH,
  type ShelfBook,
  type WeReadCatalogBook,
} from '@/entities/bookshelf';
import { useAddShelfBook } from '../model/useAddShelfBook';
import { useWeReadBookSearch } from '../model/useWeReadBookSearch';
import './AddBookModal.css';

export interface AddBookModalProps {
  isOpen: boolean;
  readingCount: number;
  onClose: () => void;
  onBookAdded: (book: ShelfBook) => void;
  onOpenWeReadSettings?: () => void;
}

type AddBookStep = 1 | 2;

export const AddBookModal: React.FC<AddBookModalProps> = ({
  isOpen,
  readingCount,
  onClose,
  onBookAdded,
  onOpenWeReadSettings,
}) => {
  const goalInputId = useId();
  const searchInputRef = useRef<HTMLInputElement>(null);
  const goalInputRef = useRef<HTMLTextAreaElement>(null);

  const [step, setStep] = useState<AddBookStep>(1);
  const [searchQuery, setSearchQuery] = useState('');
  const [selectedBook, setSelectedBook] = useState<WeReadCatalogBook | null>(
    null,
  );
  const [readingGoal, setReadingGoal] = useState('');
  const [isGoalComposing, setIsGoalComposing] = useState(false);

  const isReadingLimitReached = readingCount >= MAX_READING_BOOKS;

  const {
    status: searchStatus,
    items: catalogItems,
    isRefreshing,
    errorMessage: searchErrorMessage,
    refresh: refreshCatalog,
    retry: retrySearch,
  } = useWeReadBookSearch(isOpen && !isReadingLimitReached, searchQuery);

  const {
    isSubmitting,
    error: submitError,
    submit: submitAddBook,
    clearError: clearSubmitError,
    reset: resetSubmitState,
  } = useAddShelfBook();

  useEffect(() => {
    if (!isOpen) {
      resetSubmitState();
      return;
    }
    setStep(1);
    setSearchQuery('');
    setSelectedBook(null);
    setReadingGoal('');
    setIsGoalComposing(false);
    resetSubmitState();
  }, [isOpen, resetSubmitState]);

  useEffect(() => {
    if (!isOpen || isReadingLimitReached) {
      return;
    }
    const frameId = window.requestAnimationFrame(() => {
      if (step === 1) {
        searchInputRef.current?.focus();
      } else {
        goalInputRef.current?.focus();
      }
    });
    return () => {
      window.cancelAnimationFrame(frameId);
    };
  }, [isOpen, step, isReadingLimitReached]);

  const sortedCatalog = useMemo(() => {
    return [...catalogItems].sort(
      (a, b) => (a.inShelf ? 1 : 0) - (b.inShelf ? 1 : 0),
    );
  }, [catalogItems]);

  const selectedBookId = selectedBook?.wereadBookId ?? null;
  const isSearchLoading = searchStatus === 'loading';
  const trimmedSearchQuery = searchQuery.trim();

  const loadingText = isRefreshing
    ? '正在同步微信读书书架...'
    : trimmedSearchQuery
      ? '正在搜索微信读书书架...'
      : '正在获取微信读书书架...';

  const handleGoBackToStep1 = () => {
    if (isSubmitting) {
      return;
    }
    clearSubmitError();
    setStep(1);
  };

  const handleGoNext = () => {
    if (selectedBook) {
      clearSubmitError();
      setStep(2);
    }
  };

  const handleOpenSettings = () => {
    onClose();
    onOpenWeReadSettings?.();
  };

  const handleSubmit = async () => {
    if (!selectedBook || isSubmitting) {
      return;
    }
    const created = await submitAddBook(
      selectedBook.wereadBookId,
      readingGoal,
    );
    if (!created) {
      return;
    }
    toast.success(`已将《${created.title}》加入书架`);
    onBookAdded(created);
  };

  const trimmedReadingGoal = readingGoal.trim();
  const canSubmit = Boolean(selectedBook) && trimmedReadingGoal.length > 0 && !isSubmitting;

  const stepperHeader = (
    <ol className="add-book-stepper" aria-label="添加书籍步骤">
      <li
        className={`add-book-stepper-item${step === 1 ? ' is-current' : ' is-done'}`}
      >
        <button
          type="button"
          className="add-book-stepper-btn"
          onClick={handleGoBackToStep1}
          disabled={step === 1 || isSubmitting}
        >
          <span className="add-book-stepper-num" aria-hidden="true">
            {step > 1 ? '✓' : '1'}
          </span>
          <span>选择书目</span>
        </button>
      </li>
      <li
        className={`add-book-stepper-sep${step === 2 ? ' is-filled' : ''}`}
        aria-hidden="true"
      />
      <li
        className={`add-book-stepper-item${step === 2 ? ' is-current' : ''}`}
      >
        <span className="add-book-stepper-static">
          <span className="add-book-stepper-num" aria-hidden="true">
            2
          </span>
          <span>阅读动机</span>
        </span>
      </li>
    </ol>
  );

  const footerContent = isReadingLimitReached ? (
    <div className="ui-modal-footer-actions add-book-limit-footer-actions">
      <button
        type="button"
        className="ui-modal-btn ui-modal-btn--primary"
        onClick={onClose}
      >
        知道了
      </button>
    </div>
  ) : step === 1 ? (
    <>
      <div className="add-book-footer-selected">
        {selectedBook ? (
          <span>已选：《{selectedBook.title}》</span>
        ) : (
          <span className="is-muted">选择一本书后进入下一步</span>
        )}
      </div>
      <div className="ui-modal-footer-actions">
        <button
          type="button"
          className="ui-modal-btn ui-modal-btn--ghost"
          onClick={onClose}
        >
          取消
        </button>
        <button
          type="button"
          className="ui-modal-btn ui-modal-btn--primary"
          disabled={!selectedBook}
          onClick={handleGoNext}
        >
          下一步
        </button>
      </div>
    </>
  ) : (
    <>
      <button
        type="button"
        className="ui-modal-btn ui-modal-btn--ghost"
        disabled={isSubmitting}
        onClick={handleGoBackToStep1}
      >
        上一步
      </button>
      <div className="ui-modal-footer-actions">
        <button
          type="button"
          className="ui-modal-btn ui-modal-btn--primary"
          disabled={!canSubmit}
          onClick={() => {
            void handleSubmit();
          }}
        >
          {isSubmitting ? (
            <>
              <span className="add-book-btn-spinner" aria-hidden="true" />
              <span>加入中...</span>
            </>
          ) : (
            '加入书架'
          )}
        </button>
      </div>
    </>
  );

  const renderCatalogBody = () => {
    if (isSearchLoading) {
      return (
        <div
          className="add-book-catalog-loading"
          role="status"
          aria-live="polite"
        >
          <span className="add-book-spinner" aria-hidden="true" />
          <span className="add-book-catalog-loading-text">{loadingText}</span>
        </div>
      );
    }

    if (searchStatus === 'unbound' || searchStatus === 'key_invalid') {
      return (
        <div
          className="add-book-catalog-state add-book-catalog-state--warning"
          role="status"
        >
          <p className="add-book-catalog-state-text">{searchErrorMessage}</p>
          {onOpenWeReadSettings && (
            <button
              type="button"
              className="ui-modal-btn add-book-state-btn--warning"
              onClick={handleOpenSettings}
            >
              前往设置
            </button>
          )}
        </div>
      );
    }

    if (searchStatus === 'error') {
      return (
        <div className="add-book-catalog-state" role="status">
          <p className="add-book-catalog-state-text">{searchErrorMessage}</p>
          <button
            type="button"
            className="ui-modal-btn ui-modal-btn--ghost"
            onClick={retrySearch}
          >
            重新加载
          </button>
        </div>
      );
    }

    if (sortedCatalog.length === 0) {
      return (
        <p className="add-book-catalog-empty">
          {trimmedSearchQuery
            ? '未找到匹配的微信读书书目'
            : '微信读书书架暂无可选书目'}
        </p>
      );
    }

    return sortedCatalog.map((item) => {
      const alreadyAdded = Boolean(item.inShelf);
      const isSelected = selectedBookId === item.wereadBookId;
      const isCompleted = Boolean(item.finishReading) || item.progress >= 100;

      return (
        <button
          key={item.wereadBookId}
          type="button"
          role="radio"
          aria-checked={isSelected}
          disabled={alreadyAdded}
          className={`add-book-catalog-item${isSelected ? ' is-selected' : ''}${alreadyAdded ? ' is-added' : ''}`}
          onClick={() => setSelectedBook(item)}
          onDoubleClick={() => {
            if (!alreadyAdded) {
              setSelectedBook(item);
              setStep(2);
            }
          }}
        >
          <BookCover
            title={item.title}
            cover={item.cover}
            tone={item.coverTone}
            size="sm"
          />
          <span className="add-book-catalog-meta">
            <span className="add-book-catalog-title">{item.title}</span>
            <span className="add-book-catalog-sub-row">
              <span className="add-book-catalog-author">{item.author}</span>
              {item.genre && (
                <span className="add-book-catalog-genre">{item.genre}</span>
              )}
              {isCompleted && (
                <span className="add-book-catalog-progress-text is-completed">
                  已读完
                </span>
              )}
            </span>
          </span>
          {alreadyAdded ? (
            <span className="add-book-catalog-badge">已在书架</span>
          ) : isSelected ? (
            <span className="add-book-catalog-check" aria-hidden="true">
              <CheckIcon size={12} strokeWidth={2} />
            </span>
          ) : null}
        </button>
      );
    });
  };

  return (
    <Modal
      isOpen={isOpen}
      size={isReadingLimitReached ? 'sm' : 'md'}
      title="添加书籍"
      headerExtra={isReadingLimitReached ? undefined : stepperHeader}
      closeLabel="关闭添加书籍弹窗"
      bodyClassName="add-book-modal-body"
      footer={footerContent}
      onClose={onClose}
    >
      {isReadingLimitReached ? (
        <section
          className="add-book-limit-state"
          role="status"
          aria-label="在读书籍数量已达上限"
        >
          <p className="add-book-limit-title">
            当前已有 {MAX_READING_BOOKS} 本在读书籍
          </p>
          <p className="add-book-limit-desc">
            请保持专注，先将在读书籍标记完成或移出，再导入新书。
          </p>
        </section>
      ) : step === 1 ? (
        <section className="add-book-step-pane" aria-label="第一步：选择书籍">
          <div className="add-book-search-bar">
            <div className="add-book-search-wrap">
              <SearchIcon className="add-book-search-icon" />
              <input
                ref={searchInputRef}
                type="search"
                className="ui-modal-input add-book-search-input"
                value={searchQuery}
                onChange={(event) => setSearchQuery(event.target.value)}
                placeholder="搜索微信读书书名、作者或题材..."
                aria-label="搜索微信读书书目"
              />
            </div>
            <button
              type="button"
              className={`add-book-refresh-btn${isRefreshing ? ' is-loading' : ''}`}
              onClick={refreshCatalog}
              disabled={isSearchLoading}
              aria-label="同步最新微信读书书架"
              title="同步最新微信读书书架"
            >
              <CloudSyncIcon className="add-book-refresh-icon" />
            </button>
          </div>

          <div
            className="add-book-catalog-list"
            role="radiogroup"
            aria-label="微信读书可选书目"
            aria-busy={isSearchLoading}
          >
            {renderCatalogBody()}
          </div>
        </section>
      ) : (
        <section
          className="add-book-step-pane add-book-step-pane--goal"
          aria-label="第二步：确立阅读动机"
          aria-busy={isSubmitting}
        >
          {selectedBook && (
            <div className="add-book-selected-summary">
              <BookCover
                title={selectedBook.title}
                cover={selectedBook.cover}
                tone={selectedBook.coverTone}
                size="sm"
              />
              <div className="add-book-catalog-meta">
                <span className="add-book-catalog-title">
                  {selectedBook.title}
                </span>
                <span className="add-book-catalog-sub-row">
                  <span className="add-book-catalog-author">
                    {selectedBook.author}
                  </span>
                  {selectedBook.genre && (
                    <span className="add-book-catalog-genre">
                      {selectedBook.genre}
                    </span>
                  )}
                  {(selectedBook.finishReading ||
                    selectedBook.progress >= 100) && (
                      <span className="add-book-catalog-progress-text is-completed">
                        已读完
                      </span>
                    )}
                </span>
              </div>
              <button
                type="button"
                className="add-book-change-btn"
                disabled={isSubmitting}
                onClick={handleGoBackToStep1}
              >
                更换
              </button>
            </div>
          )}

          <div className="add-book-field">
            <div className="add-book-label-row">
              <label htmlFor={goalInputId} className="add-book-label">
                阅读动机
                <span className="add-book-required" aria-hidden="true">
                  *
                </span>
              </label>
              <span className="add-book-char-count" aria-live="polite">
                {trimmedReadingGoal.length} / {MAX_READING_GOAL_LENGTH}
              </span>
            </div>
            <div className="add-book-goal-wrap">
              <textarea
                ref={goalInputRef}
                id={goalInputId}
                rows={4}
                maxLength={MAX_READING_GOAL_LENGTH}
                disabled={isSubmitting}
                required
                className="ui-modal-textarea add-book-goal-textarea"
                value={readingGoal}
                onChange={(event) => {
                  setReadingGoal(event.target.value);
                  if (submitError) {
                    clearSubmitError();
                  }
                }}
                onCompositionStart={() => setIsGoalComposing(true)}
                onCompositionEnd={() => setIsGoalComposing(false)}
                aria-describedby={`${goalInputId}-prompts`}
                aria-invalid={Boolean(submitError)}
              />
              {readingGoal.length === 0 && !isGoalComposing && (
                <ul
                  id={`${goalInputId}-prompts`}
                  className="add-book-goal-placeholder"
                  aria-hidden="true"
                >
                  <li>什么吸引了我？</li>
                  <li>为什么是这本书，而不是其他？</li>
                  <li>期待从中带走什么？</li>
                </ul>
              )}
            </div>
            {submitError && (
              <div className="add-book-submit-error" role="alert">
                <span>{submitError.message}</span>
                {submitError.needsWeReadSettings && onOpenWeReadSettings && (
                  <button
                    type="button"
                    className="add-book-submit-error-link"
                    onClick={handleOpenSettings}
                  >
                    前往设置
                  </button>
                )}
              </div>
            )}
          </div>

          {isSubmitting && (
            <div
              className="add-book-submit-overlay"
              role="status"
              aria-live="polite"
            >
              <span className="add-book-spinner" aria-hidden="true" />
              <span className="add-book-catalog-loading-text">
                正在加入书架并同步阅读进度...
              </span>
            </div>
          )}
        </section>
      )}
    </Modal>
  );
};
