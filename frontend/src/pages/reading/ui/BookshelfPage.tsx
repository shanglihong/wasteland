import React, { useEffect, useMemo, useRef, useState } from 'react';
import { useSelector } from 'react-redux';
import { Link, useNavigate } from 'react-router-dom';
import { getNextTabIndex } from '@/shared/lib';
import {
  ChevronLeftIcon,
  CloseIcon,
  PlugIcon,
  PlusIcon,
  PresetBrandIcon,
  SearchIcon,
  TagIcon,
} from '@/shared/ui';
import {
  BookShelfCard,
  fetchReadingConnectors,
  resetReadingConnectors,
  resolveBookTags,
  syncReadingConnectors,
  useReadingConnectors,
  type BookStatusFilter,
  type ShelfBook,
} from '@/entities/bookshelf';
import { selectIsWeReadBound } from '@/entities/user';
import {
  AddBookModal,
  BookCardActionsMenu,
  ConnectorsConfigModal,
  ManageTagsModal,
} from '@/features/bookshelf-manage';
import { useBookshelfData } from '../model/useBookshelfData';
import './BookshelfPage.css';

interface StatusTabMeta {
  id: BookStatusFilter;
  label: string;
}

const STATUS_TABS: readonly StatusTabMeta[] = [
  { id: 'all', label: '全部' },
  { id: 'reading', label: '在读' },
  { id: 'completed', label: '已完成' },
];

function padTwo(value: number): string {
  return String(value).padStart(2, '0');
}

export const BookshelfPage: React.FC = () => {
  const navigate = useNavigate();

  const [statusFilter, setStatusFilter] = useState<BookStatusFilter>('all');
  const [selectedTagIds, setSelectedTagIds] = useState<string[]>([]);
  const [searchQuery, setSearchQuery] = useState('');
  const [addModalOpen, setAddModalOpen] = useState(false);
  const [connectorsOpen, setConnectorsOpen] = useState(false);
  const [manageTagsOpen, setManageTagsOpen] = useState(false);
  const [highlightedBookId, setHighlightedBookId] = useState<string | null>(
    null,
  );
  const connectors = useReadingConnectors();
  const isWeReadBound = useSelector(selectIsWeReadBound);
  const activeConnectors = useMemo<
    Array<{ id: 'weread' | 'feishu'; label: string }>
  >(() => {
    const items: Array<{ id: 'weread' | 'feishu'; label: string }> = [];
    if (isWeReadBound && connectors.wereadImport.enabled) {
      items.push({ id: 'weread', label: '微信读书' });
    }
    return items;
  }, [isWeReadBound, connectors.wereadImport.enabled]);
  const isConnectorActive = activeConnectors.length > 0;

  useEffect(() => {
    if (!isWeReadBound) {
      resetReadingConnectors();
      return;
    }
    const controller = new AbortController();
    void fetchReadingConnectors(controller.signal)
      .then((latest) => {
        if (!controller.signal.aborted) {
          syncReadingConnectors(latest);
        }
      })
      .catch(() => {
        // 静默忽略首屏连接器状态探测失败，打开弹窗时会重新拉取
      });
    return () => {
      controller.abort();
    };
  }, [isWeReadBound]);

  const {
    booksStatus,
    books,
    counts: statusCounts,
    tags,
    tagCounts,
    errorMessage,
    applyBookUpdate,
    refreshBooks,
    refreshTags,
    refreshAll,
  } = useBookshelfData({
    status: statusFilter,
    selectedTagIds,
    keyword: searchQuery,
  });

  const statusTabRefs = useRef<Array<HTMLButtonElement | null>>([]);

  useEffect(() => {
    if (!highlightedBookId) {
      return;
    }
    const timerId = window.setTimeout(() => {
      setHighlightedBookId(null);
    }, 2600);
    return () => {
      window.clearTimeout(timerId);
    };
  }, [highlightedBookId]);

  const tagsById = useMemo(() => {
    const map = new Map(tags.map((tag) => [tag.id, tag]));
    return map;
  }, [tags]);

  const hasActiveFilter =
    statusFilter !== 'all' ||
    selectedTagIds.length > 0 ||
    searchQuery.trim().length > 0;

  const sectionHeading =
    statusFilter === 'reading'
      ? '在读书籍'
      : statusFilter === 'completed'
        ? '已完成书籍'
        : '全部书籍';

  const handleStatusTabKeyDown = (
    event: React.KeyboardEvent<HTMLButtonElement>,
    index: number,
  ) => {
    const nextIndex = getNextTabIndex(
      event.key,
      index,
      STATUS_TABS.length,
      'horizontal',
    );
    if (nextIndex === null) {
      return;
    }
    event.preventDefault();
    const nextTab = STATUS_TABS[nextIndex];
    if (nextTab) {
      setStatusFilter(nextTab.id);
      statusTabRefs.current[nextIndex]?.focus();
    }
  };

  const handleToggleTagFilter = (tagId: string) => {
    setSelectedTagIds((prev) =>
      prev.includes(tagId)
        ? prev.filter((id) => id !== tagId)
        : [...prev, tagId],
    );
  };

  const handleClearFilters = () => {
    setStatusFilter('all');
    setSelectedTagIds([]);
    setSearchQuery('');
  };

  const handleTagDeleted = (tagId: string) => {
    setSelectedTagIds((prev) => prev.filter((id) => id !== tagId));
  };

  const handleTagsChanged = (action: 'create' | 'rename' | 'delete') => {
    if (action === 'delete') {
      refreshAll();
    } else {
      refreshTags();
    }
  };

  const handleBookAdded = (book: ShelfBook) => {
    setAddModalOpen(false);
    setStatusFilter('all');
    setSelectedTagIds([]);
    setSearchQuery('');
    setHighlightedBookId(book.id);
    refreshAll();
  };

  const renderMainContent = () => {
    if (booksStatus === 'loading') {
      return (
        <section
          className="bookshelf-empty-state bookshelf-loading-state"
          role="status"
          aria-live="polite"
        >
          <span className="bookshelf-spinner" aria-hidden="true" />
          <p className="bookshelf-empty-desc">正在加载书架书籍...</p>
        </section>
      );
    }

    if (booksStatus === 'unbound') {
      return (
        <section className="bookshelf-empty-state" role="status">
          <h2 className="bookshelf-empty-title">尚未绑定微信读书账号</h2>
          <p className="bookshelf-empty-desc">
            {errorMessage ||
              '绑定微信读书密钥后，即可从个人书架导入书籍并管理阅读档案。'}
          </p>
          <button
            type="button"
            className="bookshelf-add-btn"
            onClick={() => navigate('/settings?tab=weread')}
          >
            前往设置
          </button>
        </section>
      );
    }

    if (booksStatus === 'error') {
      return (
        <section className="bookshelf-empty-state" role="status">
          <h2 className="bookshelf-empty-title">加载书架失败</h2>
          <p className="bookshelf-empty-desc">{errorMessage}</p>
          <button
            type="button"
            className="bookshelf-secondary-btn"
            onClick={refreshBooks}
          >
            重新加载
          </button>
        </section>
      );
    }

    if (statusCounts.all === 0) {
      return (
        <section className="bookshelf-empty-state" aria-live="polite">
          <h2 className="bookshelf-empty-title">书架还是空的</h2>
          <p className="bookshelf-empty-desc">
            从微信读书挑选一本正在读的书加入书架，写下你的阅读目标，随时进入专注的单书伴读空间。
          </p>
          <button
            type="button"
            className="bookshelf-add-btn"
            onClick={() => setAddModalOpen(true)}
          >
            添加第一本书
          </button>
        </section>
      );
    }

    if (books.length === 0) {
      return (
        <section className="bookshelf-empty-state" aria-live="polite">
          <h2 className="bookshelf-empty-title">没有符合条件的书籍</h2>
          <p className="bookshelf-empty-desc">
            {selectedTagIds.length > 1
              ? '多选标签按交集筛选，当前组合下暂无同时包含这些标签的书籍。'
              : '试试切换阅读状态、减少标签筛选或修改关键词。'}
          </p>
          {hasActiveFilter && (
            <button
              type="button"
              className="bookshelf-secondary-btn"
              onClick={handleClearFilters}
            >
              清空筛选条件
            </button>
          )}
        </section>
      );
    }

    return (
      <section className="bookshelf-grid-section" aria-label="书籍列表">
        <div className="bookshelf-grid-meta">
          <div className="bookshelf-grid-heading">
            <h2 className="bookshelf-section-title">{sectionHeading}</h2>
            <span className="bookshelf-result-badge">
              {hasActiveFilter
                ? `已筛选 ${books.length} / ${statusCounts.all} 本`
                : `共 ${statusCounts.all} 本书`}
            </span>
          </div>
          <span className="bookshelf-grid-hint">点击卡片进入单书伴读</span>
        </div>

        <div className="bookshelf-grid">
          {books.map((book, index) => (
            <BookShelfCard
              key={book.id}
              book={book}
              index={index + 1}
              to={`/reading/${book.id}`}
              tags={resolveBookTags(book.tagIds, tagsById)}
              highlighted={highlightedBookId === book.id}
              actionsSlot={
                <BookCardActionsMenu
                  book={book}
                  tags={tags}
                  onBookUpdated={applyBookUpdate}
                  onBookStatusChanged={refreshBooks}
                  onBookRemoved={refreshAll}
                  onTagsChanged={refreshTags}
                />
              }
            />
          ))}
        </div>
      </section>
    );
  };

  return (
    <main className="bookshelf-page">
      <div className="bookshelf-container">
        <div className="bookshelf-topbar">
          <Link to="/" className="bookshelf-back-link">
            <ChevronLeftIcon className="bookshelf-back-icon" />
            <span>返回首页</span>
          </Link>

          <div className="bookshelf-topbar-actions">
            <button
              type="button"
              className={`bookshelf-connector-btn${isConnectorActive ? ' is-active' : ''}`}
              onClick={() => setConnectorsOpen(true)}
              title={
                isConnectorActive
                  ? `已连接：${activeConnectors.map((item) => item.label).join('、')}`
                  : '连接器'
              }
            >
              <PlugIcon
                active={isConnectorActive}
                className="bookshelf-btn-icon bookshelf-connector-icon"
              />
              <span>{isConnectorActive ? '已连接' : '连接器'}</span>
              {isConnectorActive && (
                <span className="bookshelf-connector-brands" aria-hidden="true">
                  {activeConnectors.map((item) => (
                    <span key={item.id} className="bookshelf-connector-brand">
                      <PresetBrandIcon id={item.id} size="var(--icon-xs)" />
                    </span>
                  ))}
                </span>
              )}
            </button>

            <span className="bookshelf-topbar-divider" aria-hidden="true" />

            <button
              type="button"
              className="bookshelf-add-btn"
              onClick={() => setAddModalOpen(true)}
            >
              <PlusIcon className="bookshelf-btn-icon" />
              <span>添加书籍</span>
            </button>
          </div>
        </div>

        <header className="bookshelf-hero">
          <div className="bookshelf-hero-left">
            <div className="bookshelf-eyebrow">
              <span className="bookshelf-eyebrow-line" aria-hidden="true" />
              <span className="bookshelf-eyebrow-en">READING JOURNAL</span>
              <span>阅读档案</span>
            </div>

            <h1 className="bookshelf-title">我的书架</h1>

            <p className="bookshelf-subtitle">
              从微信读书书架导入书籍，保持专注，最多 3 本在读。
            </p>
          </div>

          <dl className="bookshelf-stats" aria-label="藏书统计">
            <div className="bookshelf-stat-item">
              <dt className="bookshelf-stat-label">全部藏书</dt>
              <dd className="bookshelf-stat-value is-accent">
                {padTwo(statusCounts.all)}
              </dd>
            </div>
            <div className="bookshelf-stat-item">
              <dt className="bookshelf-stat-label">正在阅读</dt>
              <dd className="bookshelf-stat-value">
                {padTwo(statusCounts.reading)}
              </dd>
            </div>
            <div className="bookshelf-stat-item">
              <dt className="bookshelf-stat-label">已完成</dt>
              <dd className="bookshelf-stat-value">
                {padTwo(statusCounts.completed)}
              </dd>
            </div>
          </dl>
        </header>

        <section className="bookshelf-controls" aria-label="书架筛选与搜索">
          <div className="bookshelf-controls-top">
            <div
              className="bookshelf-status-tabs"
              role="tablist"
              aria-label="按阅读状态筛选"
            >
              {STATUS_TABS.map((tab, index) => {
                const selected = statusFilter === tab.id;
                const count = statusCounts[tab.id];
                return (
                  <button
                    key={tab.id}
                    ref={(node) => {
                      statusTabRefs.current[index] = node;
                    }}
                    type="button"
                    role="tab"
                    aria-selected={selected}
                    tabIndex={selected ? 0 : -1}
                    className={`bookshelf-status-tab${selected ? ' is-active' : ''}`}
                    onClick={() => setStatusFilter(tab.id)}
                    onKeyDown={(event) => handleStatusTabKeyDown(event, index)}
                  >
                    <span>{tab.label}</span>
                    <span className="bookshelf-status-count">{count}</span>
                  </button>
                );
              })}
            </div>

            <div className="bookshelf-controls-right">
              <div className="bookshelf-search-box">
                <SearchIcon className="bookshelf-search-icon" />
                <input
                  type="search"
                  className="bookshelf-search-input"
                  value={searchQuery}
                  onChange={(event) => setSearchQuery(event.target.value)}
                  placeholder="搜索书名或作者..."
                  aria-label="搜索书架书籍"
                />
                {searchQuery && (
                  <button
                    type="button"
                    className="bookshelf-search-clear"
                    onClick={() => setSearchQuery('')}
                    aria-label="清空搜索词"
                  >
                    <CloseIcon size={12} />
                  </button>
                )}
              </div>

              {tags.length === 0 && (
                <button
                  type="button"
                  className="bookshelf-manage-tags-btn"
                  onClick={() => setManageTagsOpen(true)}
                >
                  <TagIcon className="bookshelf-manage-tags-icon" />
                  <span>管理标签</span>
                </button>
              )}
            </div>
          </div>

          {tags.length > 0 && (
            <div className="bookshelf-tags-bar">
              <div
                className="bookshelf-tags-scroll"
                role="group"
                aria-label="按标签多选筛选"
              >
                <button
                  type="button"
                  aria-pressed={selectedTagIds.length === 0}
                  className={`bookshelf-tag-filter${selectedTagIds.length === 0 ? ' is-active' : ''}`}
                  onClick={() => setSelectedTagIds([])}
                >
                  全部标签
                </button>

                {tags.map((tag) => {
                  const active = selectedTagIds.includes(tag.id);
                  const count = tagCounts[tag.id] ?? 0;
                  return (
                    <button
                      key={tag.id}
                      type="button"
                      aria-pressed={active}
                      className={`bookshelf-tag-filter shelf-tag-tone--${tag.tone}${active ? ' is-active' : ''}`}
                      onClick={() => handleToggleTagFilter(tag.id)}
                    >
                      <span>{tag.name}</span>
                      {count > 0 && (
                        <span className="bookshelf-tag-count">{count}</span>
                      )}
                    </button>
                  );
                })}
              </div>

              <div className="bookshelf-tags-bar-actions">
                {selectedTagIds.length > 0 && (
                  <button
                    type="button"
                    className="bookshelf-text-action"
                    onClick={() => setSelectedTagIds([])}
                  >
                    清空已选 ({selectedTagIds.length})
                  </button>
                )}
                <button
                  type="button"
                  className="bookshelf-manage-tags-btn"
                  onClick={() => setManageTagsOpen(true)}
                >
                  <TagIcon className="bookshelf-manage-tags-icon" />
                  <span>管理标签</span>
                </button>
              </div>
            </div>
          )}
        </section>

        {renderMainContent()}
      </div>

      <AddBookModal
        isOpen={addModalOpen}
        readingCount={statusCounts.reading}
        onClose={() => setAddModalOpen(false)}
        onBookAdded={handleBookAdded}
        onOpenWeReadSettings={() => navigate('/settings?tab=weread')}
      />

      <ConnectorsConfigModal
        isOpen={connectorsOpen}
        onClose={() => setConnectorsOpen(false)}
        onOpenWeReadSettings={() => navigate('/settings?tab=weread')}
      />

      <ManageTagsModal
        isOpen={manageTagsOpen}
        tags={tags}
        tagCounts={tagCounts}
        onClose={() => setManageTagsOpen(false)}
        onTagDeleted={handleTagDeleted}
        onTagsChanged={handleTagsChanged}
      />
    </main>
  );
};
