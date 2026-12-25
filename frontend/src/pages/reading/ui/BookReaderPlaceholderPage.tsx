import React, { useEffect, useMemo, useState } from 'react';
import { Link, useParams } from 'react-router-dom';
import { ChevronLeftIcon, ExternalLinkIcon, toast } from '@/shared/ui';
import {
  resolveBookTags,
  setBookStatus,
  updateBookReadingGoal,
  useBookshelf,
} from '@/entities/bookshelf';
import './BookReaderPlaceholderPage.css';

export const BookReaderPlaceholderPage: React.FC = () => {
  const { bookId } = useParams<{ bookId: string }>();
  const { books, tags } = useBookshelf();

  const book = useMemo(
    () => books.find((item) => item.id === bookId) ?? null,
    [books, bookId],
  );

  const tagsById = useMemo(
    () => new Map(tags.map((tag) => [tag.id, tag])),
    [tags],
  );

  const [isEditingGoal, setIsEditingGoal] = useState(false);
  const [goalDraft, setGoalDraft] = useState('');

  useEffect(() => {
    setIsEditingGoal(false);
    setGoalDraft(book?.readingGoal ?? '');
  }, [book?.id, book?.readingGoal]);

  if (!book) {
    return (
      <main className="reader-stub-page">
        <div className="reader-stub-empty-wrap">
          <section className="reader-stub-card reader-stub-empty">
            <h1 className="reader-stub-empty-title">未找到该书籍</h1>
            <p className="reader-stub-empty-desc">
              该书籍可能已从书架移除，或链接地址已失效。
            </p>
            <Link to="/reading" className="reader-stub-primary-link">
              返回我的书架
            </Link>
          </section>
        </div>
      </main>
    );
  }

  const bookTags = resolveBookTags(book.tagIds, tagsById);
  const isCompleted = book.status === 'completed';

  const handleSaveGoal = () => {
    updateBookReadingGoal(book.id, goalDraft);
    setIsEditingGoal(false);
    toast.success('阅读目标已更新');
  };

  const handleToggleStatus = () => {
    const next = isCompleted ? 'reading' : 'completed';
    setBookStatus(book.id, next);
    toast.success(next === 'completed' ? '已标记为已完成' : '已移回在读');
  };

  return (
    <main className="reader-stub-page">
      <div className="reader-stub-layout">
        <aside className="reader-stub-sidebar" aria-label="本书目录导航">
          <Link to="/reading" className="reader-stub-back-link">
            <ChevronLeftIcon className="reader-stub-back-icon" />
            <span>返回书架</span>
          </Link>

          <div className="reader-stub-book-head">
            <h2 className="reader-stub-book-name">{book.title}</h2>
            <p className="reader-stub-book-author">{book.author}</p>
          </div>

          <nav className="reader-stub-nav" aria-label="单书伴读视图">
            <span className="reader-stub-nav-item is-active">书籍主页</span>
            <span className="reader-stub-nav-item is-disabled">
              全局思维导图（待设计）
            </span>
            <span className="reader-stub-nav-group-label">碎片目录</span>
            <span className="reader-stub-nav-item is-disabled">
              章节与碎片工作区（待设计）
            </span>
          </nav>
        </aside>

        <section className="reader-stub-main" aria-label="单书伴读预览">
          <div className="reader-stub-topbar">
            <span className="reader-stub-breadcrumb">{book.title}</span>
            <a
              href={book.wereadUrl}
              target="_blank"
              rel="noopener noreferrer"
              className="reader-stub-external-link"
            >
              <span>去微信读书</span>
              <ExternalLinkIcon />
            </a>
          </div>

          <div className="reader-stub-card reader-stub-hero">
            <div className="reader-stub-hero-top">
              <div>
                <h1 className="reader-stub-hero-title">{book.title}</h1>
                <p className="reader-stub-hero-meta">
                  {book.author}
                  {book.genre ? ` · ${book.genre}` : ''} · 微信读书进度{' '}
                  {book.progress}%
                </p>
              </div>
              <button
                type="button"
                className={`reader-stub-status-btn${isCompleted ? ' is-completed' : ''}`}
                onClick={handleToggleStatus}
              >
                {isCompleted ? '已完成' : '在读'}
              </button>
            </div>

            {bookTags.length > 0 && (
              <div className="reader-stub-tags">
                {bookTags.map((tag) => (
                  <span
                    key={tag.id}
                    className={`reader-stub-tag shelf-tag-tone--${tag.tone}`}
                  >
                    {tag.name}
                  </span>
                ))}
              </div>
            )}

            <div className="reader-stub-goal-block">
              <div className="reader-stub-block-head">
                <span className="reader-stub-block-label">阅读目标 / 动机</span>
                {!isEditingGoal && (
                  <button
                    type="button"
                    className="reader-stub-inline-btn"
                    onClick={() => {
                      setGoalDraft(book.readingGoal);
                      setIsEditingGoal(true);
                    }}
                  >
                    校准目标
                  </button>
                )}
              </div>

              {isEditingGoal ? (
                <div className="reader-stub-goal-editor">
                  <textarea
                    rows={3}
                    className="reader-stub-textarea"
                    value={goalDraft}
                    onChange={(event) => setGoalDraft(event.target.value)}
                    placeholder={
                      '什么吸引了你？为什么是这本书，而不是其他？\n期待从中带走什么？'
                    }
                  />
                  <div className="reader-stub-editor-actions">
                    <button
                      type="button"
                      className="reader-stub-editor-btn"
                      onClick={() => setIsEditingGoal(false)}
                    >
                      取消
                    </button>
                    <button
                      type="button"
                      className="reader-stub-editor-btn is-primary"
                      onClick={handleSaveGoal}
                    >
                      保存
                    </button>
                  </div>
                </div>
              ) : (
                <p className="reader-stub-goal-text">
                  {book.readingGoal || '尚未填写阅读目标，点击右上角即可补充。'}
                </p>
              )}
            </div>

            {book.initialConcepts.length > 0 && (
              <div className="reader-stub-concepts-block">
                <span className="reader-stub-block-label">初始核心概念</span>
                <div className="reader-stub-concepts-list">
                  {book.initialConcepts.map((concept) => (
                    <span key={concept} className="reader-stub-concept-chip">
                      {concept}
                    </span>
                  ))}
                </div>
              </div>
            )}
          </div>

          <div className="reader-stub-card reader-stub-notice">
            <p className="reader-stub-notice-text">
              当前已进入独立单书伴读空间（左侧仅呈现本书内部结构，与其他书籍完全隔离）。完整单书碎片目录、一二级标题笔记与全局思维导图将在下一步展开设计。
            </p>
          </div>
        </section>
      </div>
    </main>
  );
};
