import React, { useEffect, useMemo, useState } from 'react';
import { Link } from 'react-router-dom';
import {
  NOTE_TYPE_LABELS,
  NoteTypeIcon,
  linkBookNoteMindmapNodeApi,
  unlinkBookNoteMindmapNodeApi,
  upsertBookNote,
  type BookNote,
  type ShelfBook,
} from '@/entities/bookshelf';
import { useBookshelfErrorHandler } from '@/features/bookshelf-manage';
import { stripMarkdown } from '@/shared/lib';
import {
  CheckIcon,
  CloseIcon,
  ExternalLinkIcon,
  PlusIcon,
  Select,
  toast,
} from '@/shared/ui';
import './MindmapNodeNotesPanel.css';

export interface MindmapNodeNotesPanelProps {
  book: ShelfBook;
  selectedNode: { id: string; topic: string; isRoot?: boolean } | null;
  onBeforeLink?: () => void;
  onClose: () => void;
}

type PanelTab = 'linked' | 'picker';

export const MindmapNodeNotesPanel: React.FC<MindmapNodeNotesPanelProps> = ({
  book,
  selectedNode,
  onBeforeLink,
  onClose,
}) => {
  const [activeTab, setActiveTab] = useState<PanelTab>('linked');
  const [query, setQuery] = useState('');
  const [folderFilter, setFolderFilter] = useState('');
  const [pendingNoteIds, setPendingNoteIds] = useState<ReadonlySet<string>>(
    () => new Set(),
  );
  const handleBookshelfError = useBookshelfErrorHandler();

  const folderNameMap = useMemo(
    () => new Map(book.folders.map((folder) => [folder.id, folder.name])),
    [book.folders],
  );

  const linkedNotes = useMemo(() => {
    if (!selectedNode) {
      return [];
    }
    return book.notes.filter((note) =>
      note.mindmapNodeIds.includes(selectedNode.id),
    );
  }, [book.notes, selectedNode]);

  useEffect(() => {
    setQuery('');
    setFolderFilter('');
    setActiveTab('linked');
  }, [selectedNode?.id]);

  const folderOptions = useMemo(
    () => [
      { value: '', label: '全部子目录' },
      ...book.folders.map((folder) => ({
        value: folder.id,
        label: folder.name,
      })),
    ],
    [book.folders],
  );

  const filteredNotes = useMemo(() => {
    const keyword = query.trim().toLowerCase();
    return book.notes.filter((note) => {
      if (folderFilter && note.folderId !== folderFilter) {
        return false;
      }
      if (!keyword) {
        return true;
      }
      const folderName = folderNameMap.get(note.folderId) ?? '';
      const plainContent =
        note.type === 'quote' ? note.content : stripMarkdown(note.content);
      return (
        plainContent.toLowerCase().includes(keyword) ||
        note.content.toLowerCase().includes(keyword) ||
        (note.sourceQuote?.toLowerCase().includes(keyword) ?? false) ||
        folderName.toLowerCase().includes(keyword)
      );
    });
  }, [book.notes, folderFilter, folderNameMap, query]);

  const handleToggleLink = async (note: BookNote) => {
    if (!selectedNode || selectedNode.isRoot || pendingNoteIds.has(note.id)) {
      return;
    }
    const currentlyLinked = note.mindmapNodeIds.includes(selectedNode.id);
    if (!currentlyLinked) {
      onBeforeLink?.();
    }
    setPendingNoteIds((prev) => {
      const next = new Set(prev);
      next.add(note.id);
      return next;
    });
    try {
      const updated = currentlyLinked
        ? await unlinkBookNoteMindmapNodeApi(book.id, note.id, selectedNode.id)
        : await linkBookNoteMindmapNodeApi(book.id, note.id, selectedNode.id);
      upsertBookNote(book.id, updated);
      toast.info(currentlyLinked ? '已取消挂载' : '已挂载至当前节点');
    } catch (error) {
      handleBookshelfError(
        error,
        currentlyLinked ? '取消挂载失败，请稍后重试' : '挂载碎片失败，请稍后重试',
      );
    } finally {
      setPendingNoteIds((prev) => {
        if (!prev.has(note.id)) {
          return prev;
        }
        const next = new Set(prev);
        next.delete(note.id);
        return next;
      });
    }
  };

  const renderNoteMeta = (note: BookNote) => {
    const folderName = folderNameMap.get(note.folderId) ?? '';
    return (
      <span className="mindmap-note-item-meta">
        <span className="mindmap-note-item-type-pill">
          <NoteTypeIcon
            type={note.type}
            emotionMood={note.emotionMood}
            className="mindmap-note-item-icon"
          />
          <span>{NOTE_TYPE_LABELS[note.type]}</span>
        </span>
        {folderName && (
          <span className="mindmap-note-item-folder" title={folderName}>
            {folderName}
          </span>
        )}
      </span>
    );
  };

  return (
    <aside className="book-mindmap-notes-panel" aria-label="节点挂载碎片">
      <div className="book-mindmap-style-head">
        <span className="book-mindmap-style-title" title={selectedNode?.topic}>
          {selectedNode ? `挂载碎片 · ${selectedNode.topic}` : '挂载碎片'}
        </span>
        <button
          type="button"
          className="book-mindmap-style-close"
          onClick={onClose}
          aria-label="关闭挂载碎片面板"
        >
          <CloseIcon className="mindmap-note-item-icon" />
        </button>
      </div>

      {!selectedNode ? (
        <p className="book-mindmap-style-empty">
          请在画布中点击选中一个节点以查看或挂载碎片。
        </p>
      ) : selectedNode.isRoot ? (
        <p className="book-mindmap-style-empty">
          根节点为书名本身，暂不支持挂载碎片。请先选中分支节点，或按 Tab 为根节点新建子节点。
        </p>
      ) : (
        <>
          <div className="mindmap-notes-tabs" role="tablist">
            <button
              type="button"
              role="tab"
              aria-selected={activeTab === 'linked'}
              className={`mindmap-notes-tab${activeTab === 'linked' ? ' is-active' : ''}`}
              onClick={() => setActiveTab('linked')}
            >
              <span>已挂载</span>
              <span className="mindmap-notes-tab-count">
                {linkedNotes.length}
              </span>
            </button>
            <button
              type="button"
              role="tab"
              aria-selected={activeTab === 'picker'}
              className={`mindmap-notes-tab${activeTab === 'picker' ? ' is-active' : ''}`}
              onClick={() => setActiveTab('picker')}
            >
              <span>挂载管理</span>
              <span className="mindmap-notes-tab-count">
                {book.notes.length}
              </span>
            </button>
          </div>

          {activeTab === 'linked' ? (
            linkedNotes.length === 0 ? (
              <div className="mindmap-notes-empty">
                <p className="mindmap-notes-empty-text">
                  该节点暂未挂载碎片笔记。
                </p>
                <button
                  type="button"
                  className="mindmap-notes-empty-btn"
                  onClick={() => setActiveTab('picker')}
                >
                  <PlusIcon className="mindmap-note-item-icon" />
                  <span>选择碎片挂载</span>
                </button>
              </div>
            ) : (
              <div className="mindmap-notes-list">
                {linkedNotes.map((note) => (
                  <article key={note.id} className="mindmap-note-item">
                    <div className="mindmap-note-item-head">
                      {renderNoteMeta(note)}

                      <div className="mindmap-note-item-actions">
                        <Link
                          to={`/reading/${book.id}/folders/${encodeURIComponent(note.folderId)}`}
                          className="mindmap-note-icon-btn"
                          aria-label="前往所属子目录查看"
                          title="前往所属子目录查看"
                        >
                          <ExternalLinkIcon className="mindmap-note-item-icon" />
                        </Link>
                        <button
                          type="button"
                          className="mindmap-note-icon-btn is-danger-hover"
                          disabled={pendingNoteIds.has(note.id)}
                          onClick={() => {
                            void handleToggleLink(note);
                          }}
                          aria-label="取消挂载该碎片"
                          title="取消挂载"
                        >
                          <CloseIcon className="mindmap-note-item-icon" />
                        </button>
                      </div>
                    </div>

                    <p className="mindmap-note-item-body">
                      {note.type === 'quote'
                        ? note.content
                        : stripMarkdown(note.content)}
                    </p>
                  </article>
                ))}
              </div>
            )
          ) : (
            <div className="mindmap-notes-picker">
              <div className="mindmap-notes-filters">
                <input
                  type="search"
                  className="book-mindmap-tag-input"
                  value={query}
                  onChange={(event) => setQuery(event.target.value)}
                  placeholder="搜索碎片内容..."
                  aria-label="搜索碎片内容"
                />
                {book.folders.length > 1 && (
                  <Select
                    size="sm"
                    value={folderFilter}
                    options={folderOptions}
                    onChange={setFolderFilter}
                    ariaLabel="按子目录筛选碎片"
                  />
                )}
              </div>

              {filteredNotes.length === 0 ? (
                <p className="book-mindmap-style-empty">
                  {book.notes.length === 0
                    ? '本书暂无碎片笔记，请先在碎片目录中记录。'
                    : '未找到匹配的碎片笔记。'}
                </p>
              ) : (
                <div className="mindmap-notes-list">
                  {filteredNotes.map((note) => {
                    const isLinked = note.mindmapNodeIds.includes(
                      selectedNode.id,
                    );
                    return (
                      <button
                        key={note.id}
                        type="button"
                        className={`mindmap-note-pick-item${isLinked ? ' is-linked' : ''}`}
                        aria-pressed={isLinked}
                        disabled={pendingNoteIds.has(note.id)}
                        onClick={() => {
                          void handleToggleLink(note);
                        }}
                      >
                        <div className="mindmap-note-item-head">
                          {renderNoteMeta(note)}
                          <span
                            className={`mindmap-note-pick-badge${isLinked ? ' is-linked' : ''}`}
                            aria-hidden="true"
                          >
                            {isLinked ? (
                              <CheckIcon className="mindmap-note-item-icon" />
                            ) : (
                              <PlusIcon className="mindmap-note-item-icon" />
                            )}
                          </span>
                        </div>
                        <p className="mindmap-note-item-body is-clamped">
                          {note.type === 'quote'
                            ? note.content
                            : stripMarkdown(note.content)}
                        </p>
                      </button>
                    );
                  })}
                </div>
              )}
            </div>
          )}
        </>
      )}
    </aside>
  );
};
