import React, { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import {
  MAX_FOLDER_NAME_LENGTH,
  MAX_HEADING_TITLE_LENGTH,
  createBookFolderHeadingApi,
  deleteBookFolderApi,
  deleteBookFolderHeadingApi,
  fetchBookFolderContentApi,
  fetchBookMindmap,
  moveBookNotePositionApi,
  moveBookNoteToHeading,
  removeBookFolder,
  removeFolderHeading,
  renameBookFolderApi,
  renameBookFolderHeadingApi,
  syncBookFolderContent,
  updateBookMindmap,
  upsertBookFolder,
  upsertFolderHeading,
  type BookFolder,
  type BookNote,
  type MoveBookNoteOptions,
  type ShelfBook,
} from '@/entities/bookshelf';
import {
  ChevronLeftIcon,
  EditIcon,
  HeadingOneIcon,
  HeadingTwoIcon,
  OutlineIcon,
  PlusIcon,
  TrashIcon,
  toast,
} from '@/shared/ui';
import { flattenMindmapNodes, getHeadingTitle } from '../lib/mindmapNodes';
import { useNoteDragMove } from '../model/useNoteDragMove';
import { useBookshelfErrorHandler } from '@/features/bookshelf-manage';
import { FolderOutlineTree, type OutlineH1Node } from './FolderOutlineTree';
import { FragmentNoteCard } from './FragmentNoteCard';
import { FragmentNoteModal } from './FragmentNoteModal';
import './FolderFragmentsWorkspace.css';

export interface FolderFragmentsWorkspaceProps {
  book: ShelfBook;
  folder: BookFolder;
  refreshToken?: number;
  sidebarCollapsed?: boolean;
  onToggleSidebar?: () => void;
  onFolderDeleted: () => void;
}

const OUTLINE_SCROLL_OFFSET = 96;
const OUTLINE_TOP_SNAP_THRESHOLD = 8;

type HeadingInlineMode =
  | { kind: 'add-h1' }
  | { kind: 'add-h2'; parentId: string }
  | { kind: 'rename'; headingId: string }
  | null;

type NoteModalState =
  | { mode: 'create'; headingId: string }
  | { mode: 'edit'; note: BookNote }
  | null;

export const FolderFragmentsWorkspace: React.FC<
  FolderFragmentsWorkspaceProps
> = ({
  book,
  folder,
  refreshToken = 0,
  sidebarCollapsed = false,
  onToggleSidebar,
  onFolderDeleted,
}) => {
  const scrollContainerRef = useRef<HTMLDivElement>(null);
  const renameFolderInputRef = useRef<HTMLInputElement>(null);
  const headingInputRef = useRef<HTMLInputElement>(null);

  const [noteModal, setNoteModal] = useState<NoteModalState>(null);
  const [activeHeadingId, setActiveHeadingId] = useState<string | null>(null);
  const [contentStatus, setContentStatus] = useState<
    'loading' | 'ready' | 'error'
  >('loading');
  const [contentError, setContentError] = useState<string | null>(null);
  const [reloadSeq, setReloadSeq] = useState(0);
  const loadedFolderKeyRef = useRef<string | null>(null);
  const moveQueueRef = useRef<Promise<void>>(Promise.resolve());

  const handleBookshelfError = useBookshelfErrorHandler();
  const [isRenamingFolder, setIsRenamingFolder] = useState(false);
  const [isSubmittingFolder, setIsSubmittingFolder] = useState(false);
  const [folderNameDraft, setFolderNameDraft] = useState(folder.name);
  const [isConfirmingDeleteFolder, setIsConfirmingDeleteFolder] =
    useState(false);

  const [headingInlineMode, setHeadingInlineMode] =
    useState<HeadingInlineMode>(null);
  const [headingDraft, setHeadingDraft] = useState('');
  const [isSubmittingHeading, setIsSubmittingHeading] = useState(false);
  const [deletingHeadingId, setDeletingHeadingId] = useState<string | null>(
    null,
  );
  const [collapsedHeadingIds, setCollapsedHeadingIds] = useState<
    ReadonlySet<string>
  >(() => new Set());
  const [pendingScrollHeadingId, setPendingScrollHeadingId] = useState<
    string | null
  >(null);

  // 切换子目录时重置目录局部 UI 状态
  useEffect(() => {
    setNoteModal(null);
    setIsRenamingFolder(false);
    setFolderNameDraft(folder.name);
    setIsConfirmingDeleteFolder(false);
    setHeadingInlineMode(null);
    setHeadingDraft('');
    setDeletingHeadingId(null);
    setCollapsedHeadingIds(new Set());
    setPendingScrollHeadingId(null);
  }, [book.id, folder.id]);

  // 按目录维度拉取后端主体内容（目录标题树 + 可见碎片笔记）
  useEffect(() => {
    const controller = new AbortController();
    const folderKey = `${book.id}:${folder.id}`;
    const isInitialLoad = loadedFolderKeyRef.current !== folderKey;
    if (isInitialLoad) {
      setContentStatus('loading');
    }
    setContentError(null);

    void (async () => {
      try {
        const content = await fetchBookFolderContentApi(
          book.id,
          folder.id,
          controller.signal,
        );
        if (controller.signal.aborted) {
          return;
        }
        syncBookFolderContent(book.id, folder.id, content);
        loadedFolderKeyRef.current = folderKey;
        setContentStatus('ready');
      } catch (error) {
        if (controller.signal.aborted) {
          return;
        }
        const resolved = handleBookshelfError(
          error,
          '加载目录碎片内容失败，请稍后重试',
        );
        if (isInitialLoad) {
          setContentStatus('error');
          setContentError(resolved.message);
        }
      }
    })();

    return () => {
      controller.abort();
    };
  }, [book.id, folder.id, handleBookshelfError, refreshToken, reloadSeq]);

  useEffect(() => {
    setFolderNameDraft(folder.name);
  }, [folder.name]);

  useEffect(() => {
    if (!isRenamingFolder) {
      return;
    }
    const id = window.requestAnimationFrame(() => {
      renameFolderInputRef.current?.focus();
      renameFolderInputRef.current?.select();
    });
    return () => window.cancelAnimationFrame(id);
  }, [isRenamingFolder]);

  useEffect(() => {
    if (!headingInlineMode) {
      return;
    }
    const id = window.requestAnimationFrame(() => {
      headingInputRef.current?.focus();
      headingInputRef.current?.select();
    });
    return () => window.cancelAnimationFrame(id);
  }, [headingInlineMode]);

  useEffect(() => {
    const handleKeyDown = (event: KeyboardEvent) => {
      const target = event.target as HTMLElement | null;
      const tag = target?.tagName;
      const isTyping =
        tag === 'INPUT' ||
        tag === 'TEXTAREA' ||
        tag === 'SELECT' ||
        target?.isContentEditable;

      if (
        !isTyping &&
        !event.metaKey &&
        !event.ctrlKey &&
        !event.altKey &&
        (event.key === 'n' || event.key === 'N') &&
        !noteModal
      ) {
        event.preventDefault();
        setNoteModal({ mode: 'create', headingId: '' });
        return;
      }

      if (event.key === 'Escape' && !event.isComposing && !noteModal) {
        if (isConfirmingDeleteFolder) {
          setIsConfirmingDeleteFolder(false);
        } else if (deletingHeadingId) {
          setDeletingHeadingId(null);
        } else if (headingInlineMode) {
          setHeadingInlineMode(null);
        } else if (isRenamingFolder) {
          setIsRenamingFolder(false);
        }
      }
    };
    window.addEventListener('keydown', handleKeyDown);
    return () => window.removeEventListener('keydown', handleKeyDown);
  }, [
    deletingHeadingId,
    headingInlineMode,
    isConfirmingDeleteFolder,
    isRenamingFolder,
    noteModal,
  ]);

  const folderNotes = useMemo(
    () => book.notes.filter((note) => note.folderId === folder.id),
    [book.notes, folder.id],
  );

  const chapterCode = useMemo(() => {
    const idx = book.folders.findIndex((item) => item.id === folder.id);
    return String(idx >= 0 ? idx + 1 : 1).padStart(2, '0');
  }, [book.folders, folder.id]);

  const headings = folder.headings;
  const h1List = useMemo(
    () => headings.filter((heading) => heading.level === 1),
    [headings],
  );

  const outlineItems = useMemo<OutlineH1Node[]>(
    () =>
      h1List.map((h1) => ({
        heading: h1,
        children: headings.filter(
          (heading) => heading.level === 2 && heading.parentId === h1.id,
        ),
      })),
    [h1List, headings],
  );

  const orderedHeadingIds = useMemo(
    () =>
      outlineItems.flatMap((node) => [
        node.heading.id,
        ...node.children.map((child) => child.id),
      ]),
    [outlineItems],
  );

  const showFloatingOutline = sidebarCollapsed && outlineItems.length > 0;

  useEffect(() => {
    if (!showFloatingOutline || orderedHeadingIds.length === 0) {
      setActiveHeadingId(null);
      return;
    }
    const container = scrollContainerRef.current;
    if (!container) {
      return;
    }

    let frameId: number | null = null;
    const updateActiveHeading = () => {
      frameId = null;
      const containerRect = container.getBoundingClientRect();
      const threshold = containerRect.top + OUTLINE_SCROLL_OFFSET;
      let currentId = orderedHeadingIds[0] ?? null;

      if (container.scrollTop > OUTLINE_TOP_SNAP_THRESHOLD) {
        for (const id of orderedHeadingIds) {
          const element = document.getElementById(`frag-sec-${id}`);
          if (!element) {
            continue;
          }
          if (element.getBoundingClientRect().top <= threshold) {
            currentId = id;
          } else {
            break;
          }
        }
      }
      setActiveHeadingId((prev) => (prev === currentId ? prev : currentId));
    };

    const handleScroll = () => {
      if (frameId === null) {
        frameId = window.requestAnimationFrame(updateActiveHeading);
      }
    };

    updateActiveHeading();
    container.addEventListener('scroll', handleScroll, { passive: true });
    return () => {
      container.removeEventListener('scroll', handleScroll);
      if (frameId !== null) {
        window.cancelAnimationFrame(frameId);
      }
    };
  }, [orderedHeadingIds, showFloatingOutline]);

  const mindmapNodes = useMemo(
    () => flattenMindmapNodes(book.mindmap),
    [book.mindmap],
  );

  // 若目录内存在挂载了思维导图节点的碎片，且本地尚未加载该书导图树，按需静默拉取以渲染卡片上的节点挂载路径
  const hasLinkedMindmapNotes = useMemo(
    () => folderNotes.some((note) => note.mindmapNodeIds.length > 0),
    [folderNotes],
  );

  useEffect(() => {
    if (!hasLinkedMindmapNotes || book.mindmap) {
      return;
    }
    const controller = new AbortController();
    void fetchBookMindmap(book.id, controller.signal)
      .then((snapshot) => {
        if (!controller.signal.aborted && snapshot.data) {
          updateBookMindmap(book.id, snapshot.data);
        }
      })
      .catch(() => {
        // 静默忽略，不影响碎片目录主内容展示
      });
    return () => {
      controller.abort();
    };
  }, [book.id, book.mindmap, hasLinkedMindmapNotes]);

  const validHeadingIdSet = useMemo(
    () => new Set(headings.map((heading) => heading.id)),
    [headings],
  );

  const unassignedNotes = useMemo(
    () =>
      folderNotes.filter(
        (note) => !note.headingId || !validHeadingIdSet.has(note.headingId),
      ),
    [folderNotes, validHeadingIdSet],
  );

  const toggleHeadingCollapse = useCallback((headingId: string) => {
    setCollapsedHeadingIds((prev) => {
      const next = new Set(prev);
      if (next.has(headingId)) {
        next.delete(headingId);
      } else {
        next.add(headingId);
      }
      return next;
    });
  }, []);

  const expandHeadingWithAncestors = useCallback(
    (headingId: string) => {
      if (!headingId) {
        return;
      }
      const target = headings.find((item) => item.id === headingId);
      setCollapsedHeadingIds((prev) => {
        const hasSelf = prev.has(headingId);
        const parentId = target?.parentId ?? '';
        const hasParent = Boolean(parentId) && prev.has(parentId);
        if (!hasSelf && !hasParent) {
          return prev;
        }
        const next = new Set(prev);
        next.delete(headingId);
        if (parentId) {
          next.delete(parentId);
        }
        return next;
      });
    },
    [headings],
  );

  const handleOpenComposer = () => {
    setNoteModal({ mode: 'create', headingId: '' });
  };

  const handleComposeUnderHeading = (headingId: string) => {
    expandHeadingWithAncestors(headingId);
    setNoteModal({ mode: 'create', headingId });
  };

  const handleEditNote = (note: BookNote) => {
    setNoteModal({ mode: 'edit', note });
  };

  const handleMoveNote = useCallback(
    (
      noteId: string,
      targetHeadingId: string,
      options?: MoveBookNoteOptions,
    ) => {
      const sourceNote = folderNotes.find((item) => item.id === noteId);
      const prevHeadingId = sourceNote?.headingId ?? '';
      const moved = moveBookNoteToHeading(
        book.id,
        noteId,
        targetHeadingId,
        options,
      );
      if (!moved) {
        return;
      }
      expandHeadingWithAncestors(targetHeadingId);
      if (prevHeadingId !== targetHeadingId) {
        const headingTitle = getHeadingTitle(headings, targetHeadingId);
        toast.success(
          headingTitle ? `已移至「${headingTitle}」` : '已移至未分节',
        );
      }
      const activeFolderKey = `${book.id}:${folder.id}`;
      moveQueueRef.current = moveQueueRef.current.then(async () => {
        try {
          await moveBookNotePositionApi(book.id, noteId, {
            folderId: folder.id,
            headingId: targetHeadingId,
            targetNoteId: options?.targetNoteId,
            position: options?.position,
          });
        } catch (error) {
          handleBookshelfError(error, '保存碎片排序失败，已恢复原位置');
          if (loadedFolderKeyRef.current === activeFolderKey) {
            setReloadSeq((prev) => prev + 1);
          }
        }
      });
    },
    [
      book.id,
      expandHeadingWithAncestors,
      folder.id,
      folderNotes,
      handleBookshelfError,
      headings,
    ],
  );

  const {
    draggingNoteId,
    dropHeadingId,
    dropCard,
    handleCardDragStart,
    handleCardDragOver,
    handleCardDrop,
    handleHeadingDragOver,
    handleHeadingDrop,
    handleDragEnd,
  } = useNoteDragMove({ onMove: handleMoveNote });

  useEffect(() => {
    handleDragEnd();
  }, [book.id, folder.id, handleDragEnd]);

  const draggingNote = useMemo(
    () =>
      draggingNoteId
        ? (folderNotes.find((item) => item.id === draggingNoteId) ?? null)
        : null,
    [draggingNoteId, folderNotes],
  );

  const showUnassignedDropzone =
    Boolean(draggingNote?.headingId) && unassignedNotes.length === 0;

  const renderNoteCard = (note: BookNote, sectionHeadingId: string) => (
    <FragmentNoteCard
      key={note.id}
      book={book}
      note={note}
      mindmapNodes={mindmapNodes}
      onEdit={handleEditNote}
      isDragging={draggingNoteId === note.id}
      dropIndicator={dropCard?.noteId === note.id ? dropCard.position : null}
      onDragStart={(event) => handleCardDragStart(note.id, event)}
      onDragEnd={handleDragEnd}
      onDragOver={(event) => handleCardDragOver(note.id, event)}
      onDrop={(event) => handleCardDrop(note.id, sectionHeadingId, event)}
    />
  );

  const handleRenameFolderSubmit = async (event: React.FormEvent) => {
    event.preventDefault();
    if (isSubmittingFolder) {
      return;
    }
    const name = folderNameDraft.trim();
    if (!name) {
      toast.error('请输入子目录名称');
      renameFolderInputRef.current?.focus();
      return;
    }
    if (name.length > MAX_FOLDER_NAME_LENGTH) {
      toast.error(`子目录名称请控制在 ${MAX_FOLDER_NAME_LENGTH} 个字以内`);
      renameFolderInputRef.current?.focus();
      return;
    }
    setIsSubmittingFolder(true);
    try {
      const updated = await renameBookFolderApi(book.id, folder.id, name);
      upsertBookFolder(book.id, updated);
      setIsRenamingFolder(false);
      toast.success('已重命名子目录');
    } catch (error) {
      handleBookshelfError(error, '重命名子目录失败，请稍后重试');
      renameFolderInputRef.current?.focus();
    } finally {
      setIsSubmittingFolder(false);
    }
  };

  const handleRequestDeleteFolder = () => {
    const noteCount = Math.max(folder.noteCount ?? 0, folderNotes.length);
    if (noteCount > 0) {
      toast.info(
        `该子目录下仍有 ${noteCount} 条碎片，请先迁移或删除后再移除目录`,
      );
      return;
    }
    setIsConfirmingDeleteFolder(true);
  };

  const handleConfirmDeleteFolder = async () => {
    if (isSubmittingFolder) {
      return;
    }
    setIsSubmittingFolder(true);
    try {
      await deleteBookFolderApi(book.id, folder.id);
      removeBookFolder(book.id, folder.id);
      setIsConfirmingDeleteFolder(false);
      toast.info(`已删除空子目录「${folder.name}」`);
      onFolderDeleted();
    } catch (error) {
      setIsConfirmingDeleteFolder(false);
      handleBookshelfError(error, '删除子目录失败，请稍后重试');
    } finally {
      setIsSubmittingFolder(false);
    }
  };

  const openAddH1 = () => {
    setDeletingHeadingId(null);
    setHeadingDraft('');
    setHeadingInlineMode({ kind: 'add-h1' });
  };

  const openAddH2 = (parentId: string) => {
    expandHeadingWithAncestors(parentId);
    setDeletingHeadingId(null);
    setHeadingDraft('');
    setHeadingInlineMode({ kind: 'add-h2', parentId });
  };

  const openRenameHeading = (headingId: string, currentTitle: string) => {
    setDeletingHeadingId(null);
    setHeadingDraft(currentTitle);
    setHeadingInlineMode({ kind: 'rename', headingId });
  };

  const handleHeadingSubmit = async (event: React.FormEvent) => {
    event.preventDefault();
    if (!headingInlineMode || isSubmittingHeading) {
      return;
    }
    const title = headingDraft.trim();
    if (!title) {
      toast.error('请输入标题名称');
      headingInputRef.current?.focus();
      return;
    }
    if (title.length > MAX_HEADING_TITLE_LENGTH) {
      toast.error(`标题名称请控制在 ${MAX_HEADING_TITLE_LENGTH} 个字以内`);
      headingInputRef.current?.focus();
      return;
    }

    setIsSubmittingHeading(true);
    try {
      if (headingInlineMode.kind === 'add-h1') {
        const created = await createBookFolderHeadingApi(book.id, folder.id, {
          level: 1,
          title,
        });
        upsertFolderHeading(book.id, folder.id, created);
        toast.success(`已添加一级标题「${created.title}」`);
      } else if (headingInlineMode.kind === 'add-h2') {
        const created = await createBookFolderHeadingApi(book.id, folder.id, {
          level: 2,
          parentId: headingInlineMode.parentId,
          title,
        });
        upsertFolderHeading(book.id, folder.id, created);
        toast.success(`已添加二级标题「${created.title}」`);
      } else {
        const updated = await renameBookFolderHeadingApi(
          book.id,
          folder.id,
          headingInlineMode.headingId,
          title,
        );
        upsertFolderHeading(book.id, folder.id, updated);
        toast.success('已重命名标题');
      }
      setHeadingInlineMode(null);
      setHeadingDraft('');
    } catch (error) {
      handleBookshelfError(error, '保存标题失败，请稍后重试');
      headingInputRef.current?.focus();
    } finally {
      setIsSubmittingHeading(false);
    }
  };

  const handleConfirmDeleteHeading = async (
    headingId: string,
    keepNotesHint = true,
  ) => {
    if (isSubmittingHeading) {
      return;
    }
    setIsSubmittingHeading(true);
    try {
      await deleteBookFolderHeadingApi(book.id, folder.id, headingId);
      const removedIds = new Set<string>([headingId]);
      for (const item of headings) {
        if (item.parentId === headingId) {
          removedIds.add(item.id);
        }
      }
      removeFolderHeading(book.id, folder.id, headingId);
      setCollapsedHeadingIds((prev) => {
        let changed = false;
        const next = new Set(prev);
        for (const id of removedIds) {
          if (next.delete(id)) {
            changed = true;
          }
        }
        return changed ? next : prev;
      });
      setDeletingHeadingId(null);
      toast.info(keepNotesHint ? '已删除标题（碎片已安全保留）' : '已删除标题');
    } catch (error) {
      setDeletingHeadingId(null);
      handleBookshelfError(error, '删除标题失败，请稍后重试');
    } finally {
      setIsSubmittingHeading(false);
    }
  };

  const handleRequestDeleteHeading = (headingId: string) => {
    const target = headings.find((h) => h.id === headingId);
    if (!target) {
      return;
    }
    const childH2Ids =
      target.level === 1
        ? headings.filter((h) => h.parentId === headingId).map((h) => h.id)
        : [];
    const removeSet = new Set([headingId, ...childH2Ids]);
    const affectedCount = folderNotes.filter((n) =>
      removeSet.has(n.headingId),
    ).length;

    if (affectedCount === 0 && childH2Ids.length === 0) {
      void handleConfirmDeleteHeading(headingId, false);
      return;
    }
    setHeadingInlineMode(null);
    setDeletingHeadingId(headingId);
  };

  const scrollHeadingIntoView = useCallback((headingId: string) => {
    const target = document.getElementById(`frag-sec-${headingId}`);
    if (!target) {
      return false;
    }
    const reducedMotion = window.matchMedia?.(
      '(prefers-reduced-motion: reduce)',
    ).matches;
    target.scrollIntoView({
      behavior: reducedMotion ? 'auto' : 'smooth',
      block: 'start',
    });
    return true;
  }, []);

  useEffect(() => {
    if (!pendingScrollHeadingId) {
      return;
    }
    scrollHeadingIntoView(pendingScrollHeadingId);
    setPendingScrollHeadingId(null);
  }, [collapsedHeadingIds, pendingScrollHeadingId, scrollHeadingIntoView]);

  const handleScrollToHeading = (headingId: string) => {
    expandHeadingWithAncestors(headingId);
    setActiveHeadingId(headingId);
    if (!scrollHeadingIntoView(headingId)) {
      setPendingScrollHeadingId(headingId);
    }
  };

  const renderHeadingRenameForm = (ariaLabel: string) => (
    <form className="frag-inline-form is-full" onSubmit={handleHeadingSubmit}>
      <input
        ref={headingInputRef}
        type="text"
        className="frag-input"
        value={headingDraft}
        maxLength={MAX_HEADING_TITLE_LENGTH}
        onChange={(event) => setHeadingDraft(event.target.value)}
        aria-label={ariaLabel}
      />
      <button
        type="submit"
        className="frag-btn frag-btn--primary"
        disabled={isSubmittingHeading}
      >
        保存
      </button>
      <button
        type="button"
        className="frag-btn frag-btn--ghost"
        onClick={() => setHeadingInlineMode(null)}
      >
        取消
      </button>
    </form>
  );

  const renderHeadingDeleteConfirm = (headingId: string, hint: string) => (
    <div className="frag-confirm-bar">
      <span className="frag-delete-hint">{hint}</span>
      <button
        type="button"
        className="frag-action-btn is-danger"
        disabled={isSubmittingHeading}
        onClick={() => {
          void handleConfirmDeleteHeading(headingId);
        }}
      >
        删除
      </button>
      <button
        type="button"
        className="frag-action-btn"
        onClick={() => setDeletingHeadingId(null)}
      >
        取消
      </button>
    </div>
  );

  return (
    <div className="frag-workspace-shell">
      {showFloatingOutline && (
        <FolderOutlineTree
          items={outlineItems}
          activeHeadingId={activeHeadingId}
          dropHeadingId={dropHeadingId}
          onSelect={handleScrollToHeading}
          onHeadingDragOver={handleHeadingDragOver}
          onHeadingDrop={handleHeadingDrop}
        />
      )}

      <div ref={scrollContainerRef} className="frag-workspace-scroll">
        <section className="frag-workspace-main" aria-label={folder.name}>
        <header className={`frag-folder-header is-tone-${book.coverTone}`}>
          <div className="frag-folder-hero-main">
            <div className="frag-folder-eyebrow">
              <span className="frag-folder-eyebrow-line" aria-hidden="true" />
              <span>CHAPTER {chapterCode}</span>
            </div>

            {isRenamingFolder ? (
              <form
                className="frag-inline-form"
                onSubmit={handleRenameFolderSubmit}
              >
                <input
                  ref={renameFolderInputRef}
                  type="text"
                  className="frag-input frag-folder-rename-input"
                  value={folderNameDraft}
                  maxLength={MAX_FOLDER_NAME_LENGTH}
                  onChange={(event) => setFolderNameDraft(event.target.value)}
                  onKeyDown={(event) => {
                    if (event.nativeEvent.isComposing) {
                      return;
                    }
                    if (event.key === 'Escape') {
                      event.preventDefault();
                      setIsRenamingFolder(false);
                    }
                  }}
                  aria-label="重命名子目录"
                />
                <button
                  type="submit"
                  className="frag-btn frag-btn--primary"
                  disabled={isSubmittingFolder}
                >
                  保存
                </button>
                <button
                  type="button"
                  className="frag-btn frag-btn--ghost"
                  onClick={() => setIsRenamingFolder(false)}
                >
                  取消
                </button>
              </form>
            ) : (
              <h1 className="frag-folder-title">{folder.name}</h1>
            )}

            <div className="frag-folder-hero-actions">
              {isConfirmingDeleteFolder ? (
                <div className="frag-confirm-bar">
                  <span className="frag-delete-hint">删除空子目录？</span>
                  <button
                    type="button"
                    className="frag-btn frag-btn--danger"
                    disabled={isSubmittingFolder}
                    onClick={() => {
                      void handleConfirmDeleteFolder();
                    }}
                  >
                    确认删除
                  </button>
                  <button
                    type="button"
                    className="frag-btn frag-btn--ghost"
                    onClick={() => setIsConfirmingDeleteFolder(false)}
                  >
                    取消
                  </button>
                </div>
              ) : (
                <>
                  <button
                    type="button"
                    className="frag-btn frag-btn--primary"
                    onClick={handleOpenComposer}
                    title="记录碎片（快捷键 N）"
                  >
                    <PlusIcon className="frag-toolbar-icon" />
                    <span>新增碎片</span>
                  </button>

                  {onToggleSidebar && outlineItems.length > 0 && (
                    <button
                      type="button"
                      className="frag-btn"
                      onClick={onToggleSidebar}
                      aria-pressed={sidebarCollapsed}
                      title={
                        sidebarCollapsed
                          ? '展开左侧导航栏'
                          : '收起侧边栏查看本章目录'
                      }
                    >
                      <OutlineIcon className="frag-toolbar-icon" />
                      <span>目录</span>
                    </button>
                  )}

                  <span className="frag-folder-count">
                    {h1List.length > 0 ? `${h1List.length} 个小节 · ` : ''}
                    {contentStatus === 'loading'
                      ? (folder.noteCount ?? folderNotes.length)
                      : folderNotes.length}{' '}
                    条碎片
                  </span>

                  <div className="frag-folder-toolbar">
                    <button
                      type="button"
                      className="frag-btn frag-btn--ghost frag-icon-btn"
                      onClick={openAddH1}
                      aria-label="添加一级标题"
                      title="添加一级标题"
                    >
                      <HeadingOneIcon className="frag-toolbar-icon" />
                    </button>
                    <button
                      type="button"
                      className="frag-btn frag-btn--ghost frag-icon-btn"
                      onClick={() => {
                        setFolderNameDraft(folder.name);
                        setIsRenamingFolder(true);
                      }}
                      aria-label="重命名子目录"
                      title="重命名子目录"
                    >
                      <EditIcon className="frag-toolbar-icon" />
                    </button>
                    <button
                      type="button"
                      className="frag-btn frag-btn--ghost frag-icon-btn frag-btn--danger-hover"
                      onClick={handleRequestDeleteFolder}
                      aria-label="删除子目录"
                      title="删除空子目录"
                    >
                      <TrashIcon className="frag-toolbar-icon" />
                    </button>
                  </div>
                </>
              )}
            </div>
          </div>

          <div className="frag-folder-emblem" aria-hidden="true">
            <span className="frag-folder-emblem-ring is-outer" />
            <span className="frag-folder-emblem-ring is-inner" />
            <span className="frag-folder-emblem-num">{chapterCode}</span>
          </div>
        </header>

        {headingInlineMode?.kind === 'add-h1' && (
          <form
            className="frag-heading-creator-panel"
            onSubmit={handleHeadingSubmit}
          >
            <input
              ref={headingInputRef}
              type="text"
              className="frag-input"
              value={headingDraft}
              maxLength={MAX_HEADING_TITLE_LENGTH}
              onChange={(event) => setHeadingDraft(event.target.value)}
              placeholder="输入一级标题名称（例如：事权划分的三条原则），回车创建"
              aria-label="一级标题名称"
            />
            <button
              type="submit"
              className="frag-btn frag-btn--primary"
              disabled={isSubmittingHeading}
            >
              添加
            </button>
            <button
              type="button"
              className="frag-btn frag-btn--ghost"
              onClick={() => setHeadingInlineMode(null)}
            >
              取消
            </button>
          </form>
        )}

        <div className="frag-notes-flow">
          {contentStatus === 'loading' ? (
            <div className="frag-empty-state" role="status" aria-live="polite">
              正在加载该目录的碎片内容...
            </div>
          ) : contentStatus === 'error' ? (
            <div className="frag-empty-state" role="status">
              <p>{contentError || '加载目录碎片内容失败，请稍后重试'}</p>
              <button
                type="button"
                className="frag-btn frag-btn--primary"
                onClick={() => setReloadSeq((prev) => prev + 1)}
              >
                重新加载
              </button>
            </div>
          ) : folderNotes.length === 0 && h1List.length === 0 ? (
            <div className="frag-empty-state">
              该子目录尚无碎片笔记，可点击上方新增碎片或先添加一级标题梳理章内小节。
            </div>
          ) : (
            <>
              {showUnassignedDropzone && (
                <div
                  className={`frag-unassigned-dropzone${dropHeadingId === '' ? ' is-drop-target' : ''}`}
                  onDragOver={(event) => handleHeadingDragOver('', event)}
                  onDrop={(event) => handleHeadingDrop('', event)}
                >
                  拖至此处移出小节（归入未分节）
                </div>
              )}

              {unassignedNotes.length > 0 && (
                <div
                  className={`frag-note-group${dropHeadingId === '' ? ' is-drop-target' : ''}`}
                  onDragOver={(event) => handleHeadingDragOver('', event)}
                  onDrop={(event) => handleHeadingDrop('', event)}
                >
                  {h1List.length > 0 && (
                    <div className="frag-unassigned-label">
                      未分节碎片 · {unassignedNotes.length} 条
                    </div>
                  )}
                  {unassignedNotes.map((note) => renderNoteCard(note, ''))}
                </div>
              )}

              {outlineItems.map(({ heading: h1, children: h2List }, h1Index) => {
                const h1DirectNotes = folderNotes.filter(
                  (note) => note.headingId === h1.id,
                );
                const h2NotesMap = new Map(
                  h2List.map((h2) => [
                    h2.id,
                    folderNotes.filter((note) => note.headingId === h2.id),
                  ]),
                );

                const isRenamingH1 =
                  headingInlineMode?.kind === 'rename' &&
                  headingInlineMode.headingId === h1.id;
                const isDeletingH1 = deletingHeadingId === h1.id;
                const isH1Collapsed = collapsedHeadingIds.has(h1.id);
                const h1TotalNotes =
                  h1DirectNotes.length +
                  h2List.reduce(
                    (sum, h2) => sum + (h2NotesMap.get(h2.id)?.length ?? 0),
                    0,
                  );

                return (
                  <section
                    key={h1.id}
                    id={`frag-sec-${h1.id}`}
                    className={`frag-h1-section${dropHeadingId === h1.id ? ' is-drop-target' : ''}`}
                    onDragOver={(event) => handleHeadingDragOver(h1.id, event)}
                    onDrop={(event) => handleHeadingDrop(h1.id, event)}
                  >
                    <div className="frag-h1-header">
                      {isRenamingH1 ? (
                        renderHeadingRenameForm('重命名一级标题')
                      ) : (
                        <>
                          <h2 className="frag-h1-title">
                            <button
                              type="button"
                              className={`frag-heading-toggle${isH1Collapsed ? ' is-collapsed' : ''}`}
                              aria-expanded={!isH1Collapsed}
                              onClick={() => toggleHeadingCollapse(h1.id)}
                              title={isH1Collapsed ? '展开一级标题' : '收起一级标题'}
                            >
                              <ChevronLeftIcon className="frag-heading-chevron" />
                              <span className="frag-h1-index">
                                {String(h1Index + 1).padStart(2, '0')}
                              </span>
                              <span className="frag-heading-title-text">
                                {h1.title}
                              </span>
                              {isH1Collapsed && (
                                <span className="frag-heading-collapsed-meta">
                                  {h2List.length > 0
                                    ? `${h2List.length} 小节 · ${h1TotalNotes} 条`
                                    : `${h1TotalNotes} 条`}
                                </span>
                              )}
                            </button>
                          </h2>

                          {isDeletingH1 ? (
                            renderHeadingDeleteConfirm(
                              h1.id,
                              '确认删除？（碎片自动退回，不删除笔记）',
                            )
                          ) : (
                            <div className="frag-heading-actions">
                              <button
                                type="button"
                                className="frag-action-btn frag-action-icon-btn is-accent"
                                onClick={() =>
                                  handleComposeUnderHeading(h1.id)
                                }
                                aria-label="在此小节记录碎片"
                                title="在此小节记录碎片"
                              >
                                <PlusIcon className="frag-action-icon" />
                              </button>
                              <button
                                type="button"
                                className="frag-action-btn frag-action-icon-btn"
                                onClick={() => openAddH2(h1.id)}
                                aria-label="添加二级标题"
                                title="添加二级标题"
                              >
                                <HeadingTwoIcon className="frag-action-icon" />
                              </button>
                              <button
                                type="button"
                                className="frag-action-btn frag-action-icon-btn"
                                onClick={() =>
                                  openRenameHeading(h1.id, h1.title)
                                }
                                aria-label="重命名一级标题"
                                title="重命名一级标题"
                              >
                                <EditIcon className="frag-action-icon" />
                              </button>
                              <button
                                type="button"
                                className="frag-action-btn frag-action-icon-btn is-danger-hover"
                                onClick={() =>
                                  handleRequestDeleteHeading(h1.id)
                                }
                                aria-label="删除一级标题"
                                title="删除一级标题"
                              >
                                <TrashIcon className="frag-action-icon" />
                              </button>
                            </div>
                          )}
                        </>
                      )}
                    </div>

                    {!isH1Collapsed &&
                      headingInlineMode?.kind === 'add-h2' &&
                      headingInlineMode.parentId === h1.id && (
                        <form
                          className="frag-heading-creator-panel is-nested"
                          onSubmit={handleHeadingSubmit}
                        >
                          <input
                            ref={headingInputRef}
                            type="text"
                            className="frag-input"
                            value={headingDraft}
                            maxLength={MAX_HEADING_TITLE_LENGTH}
                            onChange={(event) =>
                              setHeadingDraft(event.target.value)
                            }
                            placeholder={`在「${h1.title}」下添加二级标题，回车创建`}
                            aria-label="二级标题名称"
                          />
                          <button
                            type="submit"
                            className="frag-btn frag-btn--primary"
                            disabled={isSubmittingHeading}
                          >
                            添加
                          </button>
                          <button
                            type="button"
                            className="frag-btn frag-btn--ghost"
                            onClick={() => setHeadingInlineMode(null)}
                          >
                            取消
                          </button>
                        </form>
                      )}

                    {!isH1Collapsed && h1DirectNotes.length > 0 && (
                      <div className="frag-note-group">
                        {h1DirectNotes.map((note) =>
                          renderNoteCard(note, h1.id),
                        )}
                      </div>
                    )}

                    {!isH1Collapsed &&
                      h2List.map((h2, h2Index) => {
                        const h2Notes = h2NotesMap.get(h2.id) ?? [];
                        const isRenamingH2 =
                          headingInlineMode?.kind === 'rename' &&
                          headingInlineMode.headingId === h2.id;
                        const isDeletingH2 = deletingHeadingId === h2.id;
                        const isH2Collapsed = collapsedHeadingIds.has(h2.id);

                        return (
                          <div
                            key={h2.id}
                            id={`frag-sec-${h2.id}`}
                            className={`frag-h2-section${dropHeadingId === h2.id ? ' is-drop-target' : ''}`}
                            onDragOver={(event) =>
                              handleHeadingDragOver(h2.id, event)
                            }
                            onDrop={(event) => handleHeadingDrop(h2.id, event)}
                          >
                            <div className="frag-h2-header">
                              {isRenamingH2 ? (
                                renderHeadingRenameForm('重命名二级标题')
                              ) : (
                                <>
                                  <h3 className="frag-h2-title">
                                    <button
                                      type="button"
                                      className={`frag-heading-toggle${isH2Collapsed ? ' is-collapsed' : ''}`}
                                      aria-expanded={!isH2Collapsed}
                                      onClick={() =>
                                        toggleHeadingCollapse(h2.id)
                                      }
                                      title={
                                        isH2Collapsed
                                          ? '展开二级标题'
                                          : '收起二级标题'
                                      }
                                    >
                                      <ChevronLeftIcon className="frag-heading-chevron" />
                                      <span className="frag-h2-index">
                                        {`${String(h1Index + 1).padStart(2, '0')}.${h2Index + 1}`}
                                      </span>
                                      <span className="frag-heading-title-text">
                                        {h2.title}
                                      </span>
                                      {isH2Collapsed && (
                                        <span className="frag-heading-collapsed-meta">
                                          {h2Notes.length} 条
                                        </span>
                                      )}
                                    </button>
                                  </h3>
                                  {isDeletingH2 ? (
                                    renderHeadingDeleteConfirm(
                                      h2.id,
                                      '确认删除？（碎片退回一级标题）',
                                    )
                                  ) : (
                                    <div className="frag-heading-actions">
                                      <button
                                        type="button"
                                        className="frag-action-btn frag-action-icon-btn is-accent"
                                        onClick={() =>
                                          handleComposeUnderHeading(h2.id)
                                        }
                                        aria-label="在此小节记录碎片"
                                        title="在此小节记录碎片"
                                      >
                                        <PlusIcon className="frag-action-icon" />
                                      </button>
                                      <button
                                        type="button"
                                        className="frag-action-btn frag-action-icon-btn"
                                        onClick={() =>
                                          openRenameHeading(h2.id, h2.title)
                                        }
                                        aria-label="重命名二级标题"
                                        title="重命名二级标题"
                                      >
                                        <EditIcon className="frag-action-icon" />
                                      </button>
                                      <button
                                        type="button"
                                        className="frag-action-btn frag-action-icon-btn is-danger-hover"
                                        onClick={() =>
                                          handleRequestDeleteHeading(h2.id)
                                        }
                                        aria-label="删除二级标题"
                                        title="删除二级标题"
                                      >
                                        <TrashIcon className="frag-action-icon" />
                                      </button>
                                    </div>
                                  )}
                                </>
                              )}
                            </div>

                            {!isH2Collapsed &&
                              (h2Notes.length > 0 ? (
                                <div className="frag-note-group">
                                  {h2Notes.map((note) =>
                                    renderNoteCard(note, h2.id),
                                  )}
                                </div>
                              ) : (
                                <div className="frag-section-empty">
                                  暂无碎片，悬停标题可点击「+ 记碎片」归入此小节
                                </div>
                              ))}
                          </div>
                        );
                      })}

                    {!isH1Collapsed &&
                      h1DirectNotes.length === 0 &&
                      h2List.length === 0 && (
                        <div className="frag-section-empty">
                          暂无碎片，悬停标题可新增碎片或添加二级标题
                        </div>
                      )}
                  </section>
                );
              })}
            </>
          )}
        </div>
      </section>
      </div>

      {noteModal && (
        <FragmentNoteModal
          book={book}
          currentFolder={folder}
          mode={noteModal.mode}
          initialHeadingId={
            noteModal.mode === 'create' ? noteModal.headingId : undefined
          }
          editingNote={noteModal.mode === 'edit' ? noteModal.note : null}
          onClose={() => setNoteModal(null)}
        />
      )}
    </div>
  );
};
