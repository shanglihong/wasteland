import React, { useEffect, useId, useMemo, useRef, useState } from 'react';
import { CheckIcon, SearchIcon, toast } from '@/shared/ui';
import {
  BookCover,
  WEREAD_CATALOG_BOOKS,
  addBookFromWeRead,
  type ShelfBook,
  type WeReadCatalogBook,
} from '@/entities/bookshelf';
import { ShelfModal } from './ShelfModal';
import './AddBookModal.css';

export interface AddBookModalProps {
  isOpen: boolean;
  existingBooks: readonly ShelfBook[];
  onClose: () => void;
  onBookAdded: (book: ShelfBook) => void;
}

type AddBookStep = 1 | 2;

export const AddBookModal: React.FC<AddBookModalProps> = ({
  isOpen,
  existingBooks,
  onClose,
  onBookAdded,
}) => {
  const goalInputId = useId();
  const searchInputRef = useRef<HTMLInputElement>(null);
  const goalInputRef = useRef<HTMLTextAreaElement>(null);

  const [step, setStep] = useState<AddBookStep>(1);
  const [searchQuery, setSearchQuery] = useState('');
  const [selectedBookId, setSelectedBookId] = useState<string | null>(null);
  const [readingGoal, setReadingGoal] = useState('');
  const [isGoalComposing, setIsGoalComposing] = useState(false);

  useEffect(() => {
    if (!isOpen) {
      return;
    }
    setStep(1);
    setSearchQuery('');
    setSelectedBookId(null);
    setReadingGoal('');
    setIsGoalComposing(false);
  }, [isOpen]);

  useEffect(() => {
    if (!isOpen) {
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
  }, [isOpen, step]);

  const existingWeReadIds = useMemo(
    () => new Set(existingBooks.map((book) => book.wereadBookId)),
    [existingBooks],
  );

  const filteredCatalog = useMemo(() => {
    const keyword = searchQuery.trim().toLowerCase();
    const list = WEREAD_CATALOG_BOOKS.filter((item) => {
      if (!keyword) {
        return true;
      }
      return (
        item.title.toLowerCase().includes(keyword) ||
        item.author.toLowerCase().includes(keyword) ||
        item.genre.toLowerCase().includes(keyword)
      );
    });
    return [...list].sort((a, b) => {
      const aExists = existingWeReadIds.has(a.wereadBookId) ? 1 : 0;
      const bExists = existingWeReadIds.has(b.wereadBookId) ? 1 : 0;
      return aExists - bExists;
    });
  }, [searchQuery, existingWeReadIds]);

  const selectedBook: WeReadCatalogBook | null = useMemo(
    () =>
      WEREAD_CATALOG_BOOKS.find(
        (item) => item.wereadBookId === selectedBookId,
      ) ?? null,
    [selectedBookId],
  );

  const handleGoNext = () => {
    if (selectedBook) {
      setStep(2);
    }
  };

  const handleSubmit = () => {
    if (!selectedBook) {
      return;
    }
    const created = addBookFromWeRead({
      catalogBook: selectedBook,
      readingGoal,
    });
    if (!created) {
      toast.error('该书籍已在书架中');
      return;
    }
    toast.success(`已将《${created.title}》加入书架`);
    onBookAdded(created);
  };

  const stepperHeader = (
    <ol className="add-book-stepper" aria-label="添加书籍步骤">
      <li
        className={`add-book-stepper-item${step === 1 ? ' is-current' : ' is-done'}`}
      >
        <button
          type="button"
          className="add-book-stepper-btn"
          onClick={() => setStep(1)}
          disabled={step === 1}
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
          <span>阅读目标</span>
        </span>
      </li>
    </ol>
  );

  const footerContent =
    step === 1 ? (
      <>
        <div className="add-book-footer-selected">
          {selectedBook ? (
            <span>已选：《{selectedBook.title}》</span>
          ) : (
            <span className="is-muted">选择一本书后进入下一步</span>
          )}
        </div>
        <div className="shelf-modal-footer-actions">
          <button
            type="button"
            className="shelf-modal-btn shelf-modal-btn--ghost"
            onClick={onClose}
          >
            取消
          </button>
          <button
            type="button"
            className="shelf-modal-btn shelf-modal-btn--primary"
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
          className="shelf-modal-btn shelf-modal-btn--ghost"
          onClick={() => setStep(1)}
        >
          上一步
        </button>
        <div className="shelf-modal-footer-actions">
          <button
            type="button"
            className="shelf-modal-btn shelf-modal-btn--primary"
            onClick={handleSubmit}
          >
            加入书架
          </button>
        </div>
      </>
    );

  return (
    <ShelfModal
      isOpen={isOpen}
      title="添加书籍"
      headerExtra={stepperHeader}
      closeLabel="关闭添加书籍弹窗"
      panelClassName="add-book-modal-panel"
      bodyClassName="add-book-modal-body"
      footer={footerContent}
      onClose={onClose}
    >
      {step === 1 ? (
        <section className="add-book-step-pane" aria-label="第一步：选择书籍">
          <div className="add-book-search-wrap">
            <SearchIcon className="add-book-search-icon" />
            <input
              ref={searchInputRef}
              type="search"
              className="shelf-modal-input add-book-search-input"
              value={searchQuery}
              onChange={(event) => setSearchQuery(event.target.value)}
              placeholder="搜索微信读书书名、作者或题材..."
              aria-label="搜索微信读书书目"
            />
          </div>

          <div
            className="add-book-catalog-list"
            role="radiogroup"
            aria-label="微信读书可选书目"
          >
            {filteredCatalog.length === 0 ? (
              <p className="add-book-catalog-empty">
                未找到匹配的微信读书书目
              </p>
            ) : (
              filteredCatalog.map((item) => {
                const alreadyAdded = existingWeReadIds.has(item.wereadBookId);
                const isSelected = selectedBookId === item.wereadBookId;
                return (
                  <button
                    key={item.wereadBookId}
                    type="button"
                    role="radio"
                    aria-checked={isSelected}
                    disabled={alreadyAdded}
                    className={`add-book-catalog-item${isSelected ? ' is-selected' : ''}${alreadyAdded ? ' is-added' : ''}`}
                    onClick={() => setSelectedBookId(item.wereadBookId)}
                    onDoubleClick={() => {
                      if (!alreadyAdded) {
                        setSelectedBookId(item.wereadBookId);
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
                      <span className="add-book-catalog-title">
                        {item.title}
                      </span>
                      <span className="add-book-catalog-sub-row">
                        <span className="add-book-catalog-author">
                          {item.author}
                        </span>
                        <span className="add-book-catalog-genre">
                          {item.genre}
                        </span>
                        <span
                          className={`add-book-catalog-progress-text${item.progress >= 100 ? ' is-completed' : ''}`}
                        >
                          {item.progress}%
                        </span>
                      </span>
                    </span>
                    {alreadyAdded ? (
                      <span className="add-book-catalog-badge">已在书架</span>
                    ) : isSelected ? (
                      <span
                        className="add-book-catalog-check"
                        aria-hidden="true"
                      >
                        <CheckIcon size={12} strokeWidth={2} />
                      </span>
                    ) : null}
                  </button>
                );
              })
            )}
          </div>
        </section>
      ) : (
        <section
          className="add-book-step-pane"
          aria-label="第二步：确立阅读目标"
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
                  <span className="add-book-catalog-genre">
                    {selectedBook.genre}
                  </span>
                  <span className="add-book-catalog-progress-text">
                    {selectedBook.progress}%
                  </span>
                </span>
              </div>
              <button
                type="button"
                className="add-book-change-btn"
                onClick={() => setStep(1)}
              >
                更换
              </button>
            </div>
          )}

          <div className="add-book-field">
            <label htmlFor={goalInputId} className="add-book-label">
              阅读目标
            </label>
            <div className="add-book-goal-wrap">
              <textarea
                ref={goalInputRef}
                id={goalInputId}
                rows={4}
                className="shelf-modal-textarea add-book-goal-textarea"
                value={readingGoal}
                onChange={(event) => setReadingGoal(event.target.value)}
                onCompositionStart={() => setIsGoalComposing(true)}
                onCompositionEnd={() => setIsGoalComposing(false)}
                aria-describedby={`${goalInputId}-prompts`}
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
          </div>
        </section>
      )}
    </ShelfModal>
  );
};
