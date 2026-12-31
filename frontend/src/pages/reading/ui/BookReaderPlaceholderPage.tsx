import React, { Suspense, lazy, useEffect, useMemo, useRef, useState } from 'react';
import { Link, useNavigate, useParams } from 'react-router-dom';
import {
  BookOpenIcon,
  ChevronLeftIcon,
  CloudSyncIcon,
  EditIcon,
  FolderIcon,
  MindMapIcon,
  PlusIcon,
  SidebarToggleIcon,
  TargetIcon,
  toast,
} from '@/shared/ui';
import {
  BookCover,
  MAX_FOLDER_NAME_LENGTH,
  MAX_READING_GOAL_LENGTH,
  createBookFolderApi,
  syncBookNotesApi,
  updateShelfBookGoal,
  updateShelfBookStatus,
  upsertBookFolder,
  upsertShelfBook,
} from '@/entities/bookshelf';
import { BookConceptsSection } from '@/features/book-anchor-edit';
import { FolderFragmentsWorkspace } from '@/features/book-fragments';
import { useBookshelfErrorHandler } from '@/features/bookshelf-manage';
import { useBookHomeData } from '../model/useBookHomeData';
import './BookReaderPlaceholderPage.css';

const BookMindmapCanvas = lazy(() =>
  import('@/features/book-mindmap').then((mod) => ({
    default: mod.BookMindmapCanvas,
  })),
);

const SIDEBAR_COLLAPSE_STORAGE_KEY = 'wasteland.reading.sidebarCollapsed';
const SIDEBAR_WIDTH_STORAGE_KEY = 'wasteland.reading.sidebarWidth';
const SIDEBAR_MIN_WIDTH = 220;
const SIDEBAR_MAX_WIDTH = 440;
const SIDEBAR_DEFAULT_WIDTH = 280;

function clampSidebarWidth(width: number): number {
  return Math.min(SIDEBAR_MAX_WIDTH, Math.max(SIDEBAR_MIN_WIDTH, Math.round(width)));
}

function readInitialSidebarWidth(): number | null {
  if (typeof window === 'undefined') {
    return null;
  }
  try {
    const raw = window.localStorage.getItem(SIDEBAR_WIDTH_STORAGE_KEY);
    if (!raw) {
      return null;
    }
    const parsed = Number(raw);
    return Number.isFinite(parsed) ? clampSidebarWidth(parsed) : null;
  } catch {
    return null;
  }
}

function persistSidebarWidth(width: number | null): void {
  if (typeof window === 'undefined') {
    return;
  }
  try {
    if (width === null) {
      window.localStorage.removeItem(SIDEBAR_WIDTH_STORAGE_KEY);
    } else {
      window.localStorage.setItem(SIDEBAR_WIDTH_STORAGE_KEY, String(width));
    }
  } catch {
    // 忽略存储异常
  }
}

function readInitialSidebarCollapsed(): boolean {
  if (typeof window === 'undefined') {
    return false;
  }
  if (window.innerWidth <= 640) {
    return true;
  }
  try {
    return window.localStorage.getItem(SIDEBAR_COLLAPSE_STORAGE_KEY) === '1';
  } catch {
    return false;
  }
}

function formatStartDate(iso: string): string {
  const date = new Date(iso);
  if (Number.isNaN(date.getTime())) {
    return '';
  }
  const year = date.getFullYear();
  const month = String(date.getMonth() + 1).padStart(2, '0');
  const day = String(date.getDate()).padStart(2, '0');
  return `${year}-${month}-${day}`;
}

export const BookReaderPlaceholderPage: React.FC = () => {
  const handleBookshelfError = useBookshelfErrorHandler();
  const navigate = useNavigate();
  const [isUpdatingStatus, setIsUpdatingStatus] = useState(false);
  const [isSavingGoal, setIsSavingGoal] = useState(false);
  const { bookId, '*': subPath = '' } = useParams<{
    bookId: string;
    '*': string;
  }>();
  const {
    status: loadStatus,
    book,
    errorMessage: loadErrorMessage,
    refreshBook,
  } = useBookHomeData(bookId);
  const isMindmapView = subPath === 'mindmap';
  const folderRouteMatch = subPath.match(/^folders\/([^/]+)$/);
  const activeFolderId = folderRouteMatch
    ? decodeURIComponent(folderRouteMatch[1])
    : null;

  const activeFolder = useMemo(
    () =>
      activeFolderId && book
        ? (book.folders.find((item) => item.id === activeFolderId) ?? null)
        : null,
    [activeFolderId, book],
  );

  const isHomeView = !isMindmapView && !activeFolder;

  const folderNoteCountMap = useMemo(() => {
    const map = new Map<string, number>();
    if (!book) {
      return map;
    }
    for (const note of book.notes) {
      map.set(note.folderId, (map.get(note.folderId) ?? 0) + 1);
    }
    return map;
  }, [book]);

  const [isEditingGoal, setIsEditingGoal] = useState(false);
  const [goalDraft, setGoalDraft] = useState('');
  const [sidebarCollapsed, setSidebarCollapsed] = useState<boolean>(
    readInitialSidebarCollapsed,
  );
  const [sidebarWidth, setSidebarWidth] = useState<number | null>(
    readInitialSidebarWidth,
  );
  const [isResizingSidebar, setIsResizingSidebar] = useState(false);
  const [isAddingFolder, setIsAddingFolder] = useState(false);
  const [isCreatingFolder, setIsCreatingFolder] = useState(false);
  const [folderNameDraft, setFolderNameDraft] = useState('');
  const [folderError, setFolderError] = useState<string | null>(null);
  const [isSyncingNotes, setIsSyncingNotes] = useState(false);
  const [folderContentRefreshToken, setFolderContentRefreshToken] = useState(0);
  const sidebarRef = useRef<HTMLElement>(null);
  const folderInputRef = useRef<HTMLInputElement>(null);
  const goalTextareaRef = useRef<HTMLTextAreaElement>(null);
  const syncNotesAbortRef = useRef<AbortController | null>(null);

  useEffect(() => {
    setIsEditingGoal(false);
    setGoalDraft(book?.readingGoal ?? '');
  }, [book?.id, book?.readingGoal]);

  useEffect(() => {
    if (!isEditingGoal) {
      return;
    }
    const frameId = window.requestAnimationFrame(() => {
      const textarea = goalTextareaRef.current;
      if (!textarea) {
        return;
      }
      textarea.focus();
      const length = textarea.value.length;
      textarea.setSelectionRange(length, length);
    });
    return () => {
      window.cancelAnimationFrame(frameId);
    };
  }, [isEditingGoal]);

  useEffect(() => {
    setIsAddingFolder(false);
    setFolderNameDraft('');
    setFolderError(null);
    setIsSyncingNotes(false);
    return () => {
      syncNotesAbortRef.current?.abort();
      syncNotesAbortRef.current = null;
    };
  }, [book?.id]);

  useEffect(() => {
    if (!isAddingFolder) {
      return;
    }
    const frameId = window.requestAnimationFrame(() => {
      folderInputRef.current?.focus();
    });
    return () => {
      window.cancelAnimationFrame(frameId);
    };
  }, [isAddingFolder]);

  useEffect(() => {
    if (!isResizingSidebar) {
      return;
    }
    const prevCursor = document.body.style.cursor;
    const prevUserSelect = document.body.style.userSelect;
    document.body.style.cursor = 'col-resize';
    document.body.style.userSelect = 'none';

    let latestWidth =
      sidebarRef.current?.getBoundingClientRect().width ??
      SIDEBAR_DEFAULT_WIDTH;

    const handlePointerMove = (event: PointerEvent) => {
      latestWidth = clampSidebarWidth(event.clientX);
      setSidebarWidth(latestWidth);
    };

    const handlePointerEnd = () => {
      persistSidebarWidth(clampSidebarWidth(latestWidth));
      setIsResizingSidebar(false);
    };

    window.addEventListener('pointermove', handlePointerMove);
    window.addEventListener('pointerup', handlePointerEnd);
    window.addEventListener('pointercancel', handlePointerEnd);
    return () => {
      document.body.style.cursor = prevCursor;
      document.body.style.userSelect = prevUserSelect;
      window.removeEventListener('pointermove', handlePointerMove);
      window.removeEventListener('pointerup', handlePointerEnd);
      window.removeEventListener('pointercancel', handlePointerEnd);
    };
  }, [isResizingSidebar]);

  if (loadStatus === 'loading') {
    return (
      <main className="reader-stub-page">
        <div className="reader-stub-empty-wrap">
          <section
            className="reader-stub-card reader-stub-empty"
            role="status"
            aria-live="polite"
          >
            <h1 className="reader-stub-empty-title">正在加载书籍主页...</h1>
            <p className="reader-stub-empty-desc">
              正在同步书籍档案、阅读目标与核心概念。
            </p>
          </section>
        </div>
      </main>
    );
  }

  if (loadStatus === 'unbound') {
    return (
      <main className="reader-stub-page">
        <div className="reader-stub-empty-wrap">
          <section className="reader-stub-card reader-stub-empty" role="status">
            <h1 className="reader-stub-empty-title">尚未绑定微信读书账号</h1>
            <p className="reader-stub-empty-desc">
              {loadErrorMessage ||
                '绑定微信读书密钥后，即可查看和管理个人书架书籍。'}
            </p>
            <button
              type="button"
              className="reader-stub-primary-link"
              onClick={() => navigate('/settings?tab=weread')}
            >
              前往设置
            </button>
          </section>
        </div>
      </main>
    );
  }

  if (loadStatus === 'error') {
    return (
      <main className="reader-stub-page">
        <div className="reader-stub-empty-wrap">
          <section className="reader-stub-card reader-stub-empty" role="status">
            <h1 className="reader-stub-empty-title">加载书籍主页失败</h1>
            <p className="reader-stub-empty-desc">
              {loadErrorMessage || '请稍后重试。'}
            </p>
            <button
              type="button"
              className="reader-stub-primary-link"
              onClick={refreshBook}
            >
              重新加载
            </button>
          </section>
        </div>
      </main>
    );
  }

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

  const isCompleted = book.status === 'completed';
  const progress = Math.min(100, Math.max(0, Math.round(book.progress)));
  const startedDate = formatStartDate(book.addedAt);
  const trimmedGoalDraft = goalDraft.trim();
  const canSaveGoal =
    trimmedGoalDraft.length > 0 &&
    trimmedGoalDraft.length <= MAX_READING_GOAL_LENGTH &&
    !isSavingGoal;

  const handleSaveGoal = async () => {
    if (isSavingGoal) {
      return;
    }
    if (!trimmedGoalDraft) {
      toast.error('阅读目标不能为空');
      goalTextareaRef.current?.focus();
      return;
    }
    if (trimmedGoalDraft.length > MAX_READING_GOAL_LENGTH) {
      toast.error(`阅读目标请控制在 ${MAX_READING_GOAL_LENGTH} 字以内`);
      goalTextareaRef.current?.focus();
      return;
    }
    setIsSavingGoal(true);
    try {
      const updated = await updateShelfBookGoal(book.id, trimmedGoalDraft);
      upsertShelfBook(updated);
      setIsEditingGoal(false);
      toast.success('阅读目标已更新');
    } catch (err: unknown) {
      const resolved = handleBookshelfError(
        err,
        '更新阅读目标失败，请稍后重试',
      );
      if (resolved.kind !== 'unauthorized') {
        toast.error(resolved.message);
      }
    } finally {
      setIsSavingGoal(false);
    }
  };

  const handleToggleStatus = async () => {
    if (isUpdatingStatus) {
      return;
    }
    const next = isCompleted ? 'reading' : 'completed';
    setIsUpdatingStatus(true);
    try {
      const updated = await updateShelfBookStatus(book.id, next);
      upsertShelfBook(updated);
      toast.success(next === 'completed' ? '已标记为已完成' : '已移回在读');
    } catch (err: unknown) {
      toast.error(
        handleBookshelfError(err, '更新阅读状态失败，请稍后重试').message,
      );
    } finally {
      setIsUpdatingStatus(false);
    }
  };

  const handleToggleSidebar = () => {
    setSidebarCollapsed((prev) => {
      const next = !prev;
      if (typeof window !== 'undefined' && window.innerWidth > 640) {
        try {
          window.localStorage.setItem(
            SIDEBAR_COLLAPSE_STORAGE_KEY,
            next ? '1' : '0',
          );
        } catch {
          // 忽略存储异常
        }
      }
      return next;
    });
  };

  const handleOpenAddFolder = () => {
    setIsAddingFolder(true);
    setFolderNameDraft('');
    setFolderError(null);
  };

  const handleCreateFolder = async (event: React.FormEvent) => {
    event.preventDefault();
    if (isCreatingFolder || !book) {
      return;
    }
    const name = folderNameDraft.trim();
    if (!name) {
      setFolderError('请输入子目录名称');
      folderInputRef.current?.focus();
      return;
    }
    if (name.length > MAX_FOLDER_NAME_LENGTH) {
      setFolderError(`子目录名称请控制在 ${MAX_FOLDER_NAME_LENGTH} 个字以内`);
      folderInputRef.current?.focus();
      return;
    }
    setIsCreatingFolder(true);
    setFolderError(null);
    try {
      const created = await createBookFolderApi(book.id, name);
      upsertBookFolder(book.id, created);
      setIsAddingFolder(false);
      setFolderNameDraft('');
      setFolderError(null);
      toast.success(`已新建子目录「${created.name}」`);
      navigate(`/reading/${book.id}/folders/${created.id}`);
      handleCloseMobileSidebar();
    } catch (error) {
      const resolved = handleBookshelfError(error, '创建子目录失败，请稍后重试');
      if (resolved.kind === 'error') {
        setFolderError(resolved.message);
        folderInputRef.current?.focus();
      }
    } finally {
      setIsCreatingFolder(false);
    }
  };

  const handleCloseMobileSidebar = () => {
    if (typeof window !== 'undefined' && window.innerWidth <= 640) {
      setSidebarCollapsed(true);
    }
  };

  const handleSidebarResizeStart = (
    event: React.PointerEvent<HTMLDivElement>,
  ) => {
    if (event.button !== 0 || window.innerWidth <= 640) {
      return;
    }
    event.preventDefault();
    setIsResizingSidebar(true);
  };

  const handleSidebarResizeReset = () => {
    setSidebarWidth(null);
    persistSidebarWidth(null);
  };

  const handleSidebarResizeKeyDown = (
    event: React.KeyboardEvent<HTMLDivElement>,
  ) => {
    const current =
      sidebarWidth ??
      Math.round(
        sidebarRef.current?.getBoundingClientRect().width ??
          SIDEBAR_DEFAULT_WIDTH,
      );
    if (event.key === 'ArrowLeft') {
      event.preventDefault();
      const next = clampSidebarWidth(current - 16);
      setSidebarWidth(next);
      persistSidebarWidth(next);
    } else if (event.key === 'ArrowRight') {
      event.preventDefault();
      const next = clampSidebarWidth(current + 16);
      setSidebarWidth(next);
      persistSidebarWidth(next);
    } else if (event.key === 'Home') {
      event.preventDefault();
      handleSidebarResizeReset();
    }
  };

  const handleSyncWeReadNotes = async () => {
    if (isSyncingNotes || !book) {
      return;
    }
    syncNotesAbortRef.current?.abort();
    const controller = new AbortController();
    syncNotesAbortRef.current = controller;
    setIsSyncingNotes(true);
    try {
      const result = await syncBookNotesApi(book.id, {
        signal: controller.signal,
      });
      if (controller.signal.aborted) {
        return;
      }
      if (result.createdCount > 0) {
        const folderPart =
          result.folderCreatedCount > 0
            ? `、${result.folderCreatedCount} 个目录`
            : '';
        toast.success(`同步完成：新增 ${result.createdCount} 条笔记${folderPart}`);
        refreshBook();
        setFolderContentRefreshToken((prev) => prev + 1);
      } else {
        toast.info('已是最新，暂无新增笔记');
      }
    } catch (error) {
      if (controller.signal.aborted) {
        return;
      }
      handleBookshelfError(error, '同步笔记失败，请稍后重试');
    } finally {
      if (syncNotesAbortRef.current === controller) {
        syncNotesAbortRef.current = null;
        setIsSyncingNotes(false);
      }
    }
  };

  const sidebarStyle: React.CSSProperties | undefined =
    !sidebarCollapsed && sidebarWidth !== null
      ? { width: `${sidebarWidth}px` }
      : undefined;

  return (
    <main className="reader-stub-page">
      <div className="reader-stub-layout">
        {!sidebarCollapsed && (
          <div
            className="reader-stub-sidebar-backdrop"
            aria-hidden="true"
            onClick={() => setSidebarCollapsed(true)}
          />
        )}

        <aside
          ref={sidebarRef}
          style={sidebarStyle}
          className={`reader-stub-sidebar${sidebarCollapsed ? ' is-collapsed' : ''}${isResizingSidebar ? ' is-resizing' : ''}`}
          aria-label="本书目录导航"
        >
          <div className="reader-stub-sidebar-header">
            <Link to="/reading" className="reader-stub-back-link">
              <ChevronLeftIcon className="reader-stub-topbar-icon" />
              <span>返回书架</span>
            </Link>

            <button
              type="button"
              className="reader-stub-topbar-icon-btn is-trailing"
              onClick={handleToggleSidebar}
              aria-expanded={!sidebarCollapsed}
              aria-label="收起导航栏"
              title="收起导航栏"
            >
              <SidebarToggleIcon className="reader-stub-topbar-icon" />
            </button>
          </div>

          <nav className="reader-stub-nav" aria-label="单书伴读视图">
            <div className="reader-stub-nav-section">
              <Link
                to={`/reading/${book.id}`}
                className={`reader-stub-nav-item${isHomeView ? ' is-active' : ''}`}
                aria-current={isHomeView ? 'page' : undefined}
                onClick={handleCloseMobileSidebar}
              >
                <BookOpenIcon
                  strokeWidth={1.65}
                  className="reader-stub-nav-icon"
                />
                <span>书籍主页</span>
              </Link>

              <Link
                to={`/reading/${book.id}/mindmap`}
                className={`reader-stub-nav-item${isMindmapView ? ' is-active' : ''}`}
                aria-current={isMindmapView ? 'page' : undefined}
                onClick={handleCloseMobileSidebar}
              >
                <MindMapIcon className="reader-stub-nav-icon is-mindmap" />
                <span>全局思维导图</span>
              </Link>
            </div>

            <div className="reader-stub-nav-divider" aria-hidden="true" />

            <div className="reader-stub-nav-group-head">
              <span className="reader-stub-nav-group-label">
                <FolderIcon className="reader-stub-nav-icon is-folder" />
                <span>碎片目录</span>
              </span>
              <button
                type="button"
                className="reader-stub-nav-add-btn"
                onClick={handleOpenAddFolder}
                aria-label="新建子目录"
                title="新建子目录"
              >
                <PlusIcon className="reader-stub-nav-add-icon" />
              </button>
            </div>

            {isAddingFolder && (
              <form
                className="reader-stub-nav-creator"
                onSubmit={handleCreateFolder}
              >
                <input
                  ref={folderInputRef}
                  type="text"
                  className="reader-stub-nav-creator-input"
                  value={folderNameDraft}
                  onChange={(event) => {
                    setFolderNameDraft(event.target.value);
                    if (folderError) {
                      setFolderError(null);
                    }
                  }}
                  onKeyDown={(event) => {
                    if (event.nativeEvent.isComposing) {
                      return;
                    }
                    if (event.key === 'Escape') {
                      event.preventDefault();
                      setIsAddingFolder(false);
                      setFolderError(null);
                    }
                  }}
                  maxLength={MAX_FOLDER_NAME_LENGTH}
                  placeholder="子目录名称，回车创建"
                  aria-label="新建子目录名称"
                />
                {folderError && (
                  <p className="reader-stub-nav-creator-error" role="alert">
                    {folderError}
                  </p>
                )}
                <div className="reader-stub-nav-creator-actions">
                  <button
                    type="button"
                    className="reader-stub-nav-creator-btn"
                    onClick={() => {
                      setIsAddingFolder(false);
                      setFolderError(null);
                    }}
                  >
                    取消
                  </button>
                  <button
                    type="submit"
                    className="reader-stub-nav-creator-btn is-primary"
                  >
                    创建
                  </button>
                </div>
              </form>
            )}

            {book.folders.length === 0 ? (
              <span className="reader-stub-nav-empty">请先新建子目录</span>
            ) : (
              <div className="reader-stub-nav-branch">
                {book.folders.map((folder) => {
                  const isFolderActive = activeFolder?.id === folder.id;
                  return (
                    <Link
                      key={folder.id}
                      to={`/reading/${book.id}/folders/${folder.id}`}
                      className={`reader-stub-nav-item is-sub${isFolderActive ? ' is-active' : ''}`}
                      aria-current={isFolderActive ? 'page' : undefined}
                      onClick={handleCloseMobileSidebar}
                      title={folder.name}
                    >
                      <span className="reader-stub-nav-text">
                        {folder.name}
                      </span>
                      <span className="reader-stub-nav-count">
                        {folder.noteCount ?? folderNoteCountMap.get(folder.id) ?? 0}
                      </span>
                    </Link>
                  );
                })}
              </div>
            )}
          </nav>

          {!sidebarCollapsed && (
            <div
              role="separator"
              tabIndex={0}
              aria-orientation="vertical"
              aria-label="拖动调整侧边栏宽度，双击恢复默认"
              aria-valuemin={SIDEBAR_MIN_WIDTH}
              aria-valuemax={SIDEBAR_MAX_WIDTH}
              aria-valuenow={sidebarWidth ?? SIDEBAR_DEFAULT_WIDTH}
              title="拖动调整宽度，双击恢复默认"
              className={`reader-stub-sidebar-resizer${isResizingSidebar ? ' is-active' : ''}`}
              onPointerDown={handleSidebarResizeStart}
              onDoubleClick={handleSidebarResizeReset}
              onKeyDown={handleSidebarResizeKeyDown}
            />
          )}
        </aside>

        <div className="reader-stub-workspace">
          <header className="reader-stub-topbar">
            <div className="reader-stub-topbar-left">
              {sidebarCollapsed && (
                <>
                  <Link
                    to="/reading"
                    className="reader-stub-topbar-icon-btn is-leading"
                    aria-label="返回书架"
                    title="返回书架"
                  >
                    <ChevronLeftIcon className="reader-stub-topbar-icon" />
                  </Link>
                  <button
                    type="button"
                    className="reader-stub-topbar-icon-btn"
                    onClick={handleToggleSidebar}
                    aria-expanded={false}
                    aria-label="展开导航栏"
                    title="展开导航栏"
                  >
                    <SidebarToggleIcon className="reader-stub-topbar-icon" />
                  </button>
                  <span
                    className="reader-stub-topbar-divider"
                    aria-hidden="true"
                  />
                </>
              )}

              <nav className="reader-stub-breadcrumb" aria-label="当前位置">
                {!isHomeView ? (
                  <Link
                    to={`/reading/${book.id}`}
                    className="reader-stub-breadcrumb-book is-link"
                    title={book.title}
                  >
                    {book.title}
                  </Link>
                ) : (
                  <span
                    className="reader-stub-breadcrumb-book"
                    title={book.title}
                  >
                    {book.title}
                  </span>
                )}
                <span className="reader-stub-breadcrumb-sep" aria-hidden="true">
                  /
                </span>
                <span className="reader-stub-breadcrumb-current">
                  {isMindmapView
                    ? '全局思维导图'
                    : activeFolder
                      ? activeFolder.name
                      : '书籍主页'}
                </span>
              </nav>
            </div>

            <div className="reader-stub-topbar-actions">
              <button
                type="button"
                className={`reader-stub-topbar-action-btn${isSyncingNotes ? ' is-syncing' : ''}`}
                onClick={handleSyncWeReadNotes}
                disabled={isSyncingNotes}
                aria-busy={isSyncingNotes}
                title={
                  isSyncingNotes
                    ? '正在同步微信读书笔记...'
                    : '同步本书微信读书划线与想法'
                }
              >
                <CloudSyncIcon className="reader-stub-topbar-action-icon" />
                <span>{isSyncingNotes ? '同步中...' : '同步笔记'}</span>
              </button>
            </div>
          </header>

          {isMindmapView ? (
            <Suspense
              fallback={
                <div className="reader-stub-mindmap-loading">
                  正在加载思维导图画布...
                </div>
              }
            >
              <BookMindmapCanvas book={book} />
            </Suspense>
          ) : activeFolder ? (
            <FolderFragmentsWorkspace
              book={book}
              folder={activeFolder}
              refreshToken={folderContentRefreshToken}
              sidebarCollapsed={sidebarCollapsed}
              onToggleSidebar={handleToggleSidebar}
              onFolderDeleted={() => navigate(`/reading/${book.id}`)}
            />
          ) : (
            <div className="reader-stub-scroll">
              <section className="reader-stub-main" aria-label="书籍主页">
                <header className="reader-stub-hero-card">
                  <div
                    className={`reader-stub-hero-showcase is-tone-${book.coverTone}`}
                  >
                    <BookCover
                      title={book.title}
                      cover={book.cover}
                      tone={book.coverTone}
                      size="lg"
                    />
                    {book.genre && (
                      <div className="reader-stub-hero-genre">
                        <span
                          className="reader-stub-hero-genre-line"
                          aria-hidden="true"
                        />
                        <span>{book.genre}</span>
                        <span
                          className="reader-stub-hero-genre-line"
                          aria-hidden="true"
                        />
                      </div>
                    )}
                  </div>

                  <div className="reader-stub-hero-info">
                    <div className="reader-stub-hero-top">
                      <div className="reader-stub-hero-eyebrow">
                        <span className="reader-stub-hero-eyebrow-en">
                          READING JOURNAL
                        </span>
                        <span
                          className="reader-stub-hero-eyebrow-line"
                          aria-hidden="true"
                        />
                        <span>阅读档案</span>
                      </div>

                      <button
                        type="button"
                        className={`reader-stub-status-btn${isCompleted ? ' is-completed' : ''}`}
                        disabled={isUpdatingStatus}
                        onClick={() => {
                          void handleToggleStatus();
                        }}
                        title={
                          isCompleted
                            ? `微信读书进度 ${progress}% · 点击移回在读`
                            : `微信读书进度 ${progress}% · 点击标记为已完成`
                        }
                      >
                        <span
                          className="reader-stub-status-dot"
                          aria-hidden="true"
                        />
                        <span>
                          {isUpdatingStatus
                            ? '更新中...'
                            : isCompleted
                              ? '已完成'
                              : '在读'}
                        </span>
                      </button>
                    </div>

                    <div className="reader-stub-hero-heading">
                      <h1 className="reader-stub-hero-title">{book.title}</h1>
                      <p className="reader-stub-hero-meta">
                        <span>{book.author}</span>
                        {book.genre && (
                          <>
                            <span
                              className="reader-stub-meta-sep"
                              aria-hidden="true"
                            >
                              ·
                            </span>
                            <span>{book.genre}</span>
                          </>
                        )}
                        {startedDate && (
                          <>
                            <span
                              className="reader-stub-meta-sep"
                              aria-hidden="true"
                            >
                              ·
                            </span>
                            <span className="reader-stub-meta-date">
                              {startedDate} 开读
                            </span>
                          </>
                        )}
                      </p>
                    </div>

                    <div className="reader-stub-hero-footer">
                      <div className="reader-stub-progress-box">
                        <div className="reader-stub-progress-head">
                          <span className="reader-stub-progress-label">
                            阅读进度
                          </span>
                          <span className="reader-stub-progress-value">
                            {progress}%
                          </span>
                        </div>
                        <span
                          className="reader-stub-progress-track"
                          role="progressbar"
                          aria-label={`微信读书进度 ${progress}%`}
                          aria-valuemin={0}
                          aria-valuemax={100}
                          aria-valuenow={progress}
                        >
                          <span
                            className={`reader-stub-progress-fill${isCompleted ? ' is-completed' : ''}`}
                            style={{ transform: `scaleX(${progress / 100})` }}
                          />
                        </span>
                      </div>

                      <a
                        href={book.wereadUrl}
                        target="_blank"
                        rel="noopener noreferrer"
                        className="reader-stub-weread-btn"
                        title="在微信读书中打开本书"
                      >
                        <BookOpenIcon
                          className="reader-stub-weread-icon"
                          strokeWidth={1.65}
                        />
                        <span>
                          {isCompleted
                            ? '重温本书'
                            : progress > 0
                              ? '继续阅读'
                              : '开始阅读'}
                        </span>
                      </a>
                    </div>
                  </div>
                </header>

                <section
                  className="reader-stub-goal-block"
                  aria-label="阅读目标"
                >
                  {isEditingGoal ? (
                    <div className="reader-stub-goal-editor">
                      <textarea
                        ref={goalTextareaRef}
                        rows={3}
                        className="reader-stub-textarea"
                        maxLength={MAX_READING_GOAL_LENGTH}
                        disabled={isSavingGoal}
                        value={goalDraft}
                        onChange={(event) => setGoalDraft(event.target.value)}
                        onKeyDown={(event) => {
                          if (event.nativeEvent.isComposing) {
                            return;
                          }
                          if (event.key === 'Escape' && !isSavingGoal) {
                            event.preventDefault();
                            setIsEditingGoal(false);
                          } else if (
                            (event.metaKey || event.ctrlKey) &&
                            event.key === 'Enter'
                          ) {
                            event.preventDefault();
                            void handleSaveGoal();
                          }
                        }}
                        placeholder={
                          '什么吸引了你？为什么是这本书，而不是其他？\n期待从中带走什么？'
                        }
                      />
                      <div className="reader-stub-editor-footer">
                        <span className="reader-stub-editor-hint">
                          {trimmedGoalDraft.length}/{MAX_READING_GOAL_LENGTH} ·
                          Cmd/Ctrl + Enter 保存
                        </span>
                        <div className="reader-stub-editor-actions">
                          <button
                            type="button"
                            className="reader-stub-editor-btn"
                            disabled={isSavingGoal}
                            onClick={() => setIsEditingGoal(false)}
                          >
                            取消
                          </button>
                          <button
                            type="button"
                            className="reader-stub-editor-btn is-primary"
                            disabled={!canSaveGoal}
                            onClick={() => {
                              void handleSaveGoal();
                            }}
                          >
                            {isSavingGoal ? '保存中...' : '保存'}
                          </button>
                        </div>
                      </div>
                    </div>
                  ) : (
                    <div
                      className={`reader-stub-goal-card${book.readingGoal ? '' : ' is-empty'}`}
                    >
                      <span
                        className="reader-stub-goal-watermark"
                        aria-hidden="true"
                      >
                        <TargetIcon
                          className="reader-stub-goal-watermark-icon"
                          strokeWidth={0.95}
                        />
                      </span>

                      <div className="reader-stub-goal-content">
                        <span className="reader-stub-goal-label">阅读目标</span>
                        <p className="reader-stub-goal-body">
                          {book.readingGoal ||
                            '尚未填写阅读目标，点击右侧按钮即可补充。'}
                        </p>
                      </div>

                      <button
                        type="button"
                        className="reader-stub-goal-edit-btn"
                        aria-label="编辑阅读目标"
                        title="编辑阅读目标"
                        onClick={() => {
                          setGoalDraft(book.readingGoal);
                          setIsEditingGoal(true);
                        }}
                      >
                        <EditIcon className="reader-stub-goal-edit-icon" />
                      </button>
                    </div>
                  )}
                </section>

                <BookConceptsSection
                  bookId={book.id}
                  concepts={book.initialConcepts}
                />
              </section>
            </div>
          )}
        </div>
      </div>
    </main>
  );
};
