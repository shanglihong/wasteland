import React, { useEffect, useMemo, useRef, useState } from 'react';
import { isSafeHttpUrl } from '@/shared/api';
import { formatRelativeTime, useModalDialog } from '@/shared/lib';
import { CloseIcon, ScratchNoteIcon, toast } from '@/shared/ui';
import {
  addScratchNote,
  deleteScratchNote,
  togglePinScratchNote,
  useScratchNotes,
} from '@/entities/scratch-note';
import './ScratchNotesDrawer.css';

const URL_SPLIT_PATTERN = /(https?:\/\/[^\s<>"'，。！？；：、（）【】《》]+)/g;
const TRAILING_PUNCTUATION_PATTERN = /[.,;:!?)]+$/;

function renderRichContent(content: string): React.ReactNode {
  const parts = content.split(URL_SPLIT_PATTERN);
  return parts.map((part, index) => {
    if (part.startsWith('http://') || part.startsWith('https://')) {
      const cleanUrl = part.replace(TRAILING_PUNCTUATION_PATTERN, '');
      const suffix = part.slice(cleanUrl.length);
      if (isSafeHttpUrl(cleanUrl)) {
        return (
          <React.Fragment key={`${index}-${cleanUrl}`}>
            <a
              href={cleanUrl}
              target="_blank"
              rel="noopener noreferrer"
              className="scratch-note-link"
            >
              {cleanUrl}
            </a>
            {suffix}
          </React.Fragment>
        );
      }
    }
    return <React.Fragment key={index}>{part}</React.Fragment>;
  });
}

export interface ScratchNotesDrawerProps {
  id: string;
  isOpen: boolean;
  onClose: (restoreFocus?: boolean) => void;
}

export const ScratchNotesDrawer: React.FC<ScratchNotesDrawerProps> = ({
  id,
  isOpen,
  onClose,
}) => {
  const notes = useScratchNotes();
  const [composerOpen, setComposerOpen] = useState(false);
  const [draft, setDraft] = useState('');
  const panelRef = useRef<HTMLElement>(null);
  const draftInputRef = useRef<HTMLTextAreaElement>(null);
  const isComposingRef = useRef(false);

  const sortedNotes = useMemo(() => {
    return [...notes].sort((a, b) => {
      if (a.pinned !== b.pinned) {
        return a.pinned ? -1 : 1;
      }
      return Date.parse(b.createdAt) - Date.parse(a.createdAt);
    });
  }, [notes]);

  useModalDialog({
    isOpen,
    panelRef,
    onEscape: () => {
      if (composerOpen) {
        setComposerOpen(false);
        setDraft('');
        panelRef.current?.focus();
        return;
      }
      onClose(true);
    },
  });

  useEffect(() => {
    if (!isOpen) {
      setComposerOpen(false);
      setDraft('');
    }
  }, [isOpen]);

  useEffect(() => {
    if (composerOpen) {
      window.requestAnimationFrame(() => {
        draftInputRef.current?.focus();
      });
    }
  }, [composerOpen]);

  const handleSaveDraft = () => {
    if (isComposingRef.current) {
      return;
    }
    const created = addScratchNote(draft);
    if (!created) {
      draftInputRef.current?.focus();
      return;
    }
    setDraft('');
    setComposerOpen(false);
    toast.success('已存入');
    window.requestAnimationFrame(() => {
      panelRef.current?.focus();
    });
  };

  const handleDraftKeyDown = (
    event: React.KeyboardEvent<HTMLTextAreaElement>,
  ) => {
    if (event.key === 'Enter' && !event.shiftKey && !isComposingRef.current) {
      event.preventDefault();
      handleSaveDraft();
    }
  };

  const handleCopy = async (content: string) => {
    try {
      await navigator.clipboard.writeText(content);
      toast.success('已复制');
    } catch {
      toast.error('复制失败');
    }
  };

  const handleDelete = (noteId: string) => {
    deleteScratchNote(noteId);
    toast.info('已删除');
  };

  if (!isOpen) {
    return null;
  }

  return (
    <div className="scratch-drawer-root">
      <div
        className="scratch-drawer-backdrop"
        onClick={() => onClose(false)}
        aria-hidden="true"
      />
      <aside
        ref={panelRef}
        id={id}
        className="scratch-drawer-panel"
        role="dialog"
        aria-modal="true"
        aria-label="闪念盒"
        tabIndex={-1}
      >
        <header className="scratch-drawer-header">
          <div className="scratch-drawer-title-group">
            <ScratchNoteIcon className="scratch-drawer-title-icon" />
            <h2 className="scratch-drawer-title">闪念盒</h2>
            {notes.length > 0 && (
              <span className="scratch-drawer-count">{notes.length}</span>
            )}
          </div>
          <div className="scratch-drawer-actions">
            <button
              type="button"
              className={`scratch-drawer-icon-btn${composerOpen ? ' is-active' : ''}`}
              onClick={() => setComposerOpen((prev) => !prev)}
              aria-label={composerOpen ? '收起输入框' : '新增闪念'}
              title={composerOpen ? '收起' : '新增'}
            >
              <svg
                viewBox="0 0 16 16"
                fill="none"
                stroke="currentColor"
                strokeWidth="1.6"
                strokeLinecap="round"
                aria-hidden="true"
              >
                <path d="M8 3.2V12.8M3.2 8H12.8" />
              </svg>
            </button>
            <button
              type="button"
              className="scratch-drawer-icon-btn"
              onClick={() => onClose(true)}
              aria-label="关闭闪念盒"
              title="关闭"
            >
              <CloseIcon strokeWidth={1.6} />
            </button>
          </div>
        </header>

        {composerOpen && (
          <div className="scratch-drawer-composer">
            <textarea
              ref={draftInputRef}
              rows={2}
              className="scratch-composer-input"
              value={draft}
              onChange={(event) => setDraft(event.target.value)}
              onKeyDown={handleDraftKeyDown}
              onCompositionStart={() => {
                isComposingRef.current = true;
              }}
              onCompositionEnd={() => {
                isComposingRef.current = false;
              }}
              placeholder="记一条闪念..."
              aria-label="新增闪念"
            />
            <button
              type="button"
              className="scratch-composer-submit"
              onClick={handleSaveDraft}
              disabled={draft.trim().length === 0}
            >
              存入
            </button>
          </div>
        )}

        <div className="scratch-drawer-body">
          {sortedNotes.length === 0 ? (
            <div className="scratch-drawer-empty">
              <p className="scratch-drawer-empty-title">暂无闪念</p>
            </div>
          ) : (
            <ul className="scratch-notes-list">
              {sortedNotes.map((note) => (
                <li
                  key={note.id}
                  className={`scratch-note-item${note.pinned ? ' is-pinned' : ''}`}
                >
                  <div className="scratch-note-content">
                    {renderRichContent(note.content)}
                  </div>
                  <div className="scratch-note-meta">
                    <div className="scratch-note-time-group">
                      {note.pinned && (
                        <span className="scratch-note-pin-dot" aria-label="已置顶" />
                      )}
                      <span className="scratch-note-time">
                        {formatRelativeTime(note.createdAt) ?? '刚刚'}
                      </span>
                    </div>
                    <div className="scratch-note-actions">
                      <button
                        type="button"
                        className="scratch-note-action-btn"
                        onClick={() => handleCopy(note.content)}
                        aria-label="复制"
                      >
                        <svg
                          viewBox="0 0 16 16"
                          fill="none"
                          stroke="currentColor"
                          strokeWidth="1.45"
                          strokeLinecap="round"
                          strokeLinejoin="round"
                          aria-hidden="true"
                        >
                          <rect x="5.5" y="5.5" width="7.5" height="8" rx="1.5" />
                          <path d="M10.5 5.5V4A1.5 1.5 0 0 0 9 2.5H4.5A1.5 1.5 0 0 0 3 4v5.5A1.5 1.5 0 0 0 4.5 11h1" />
                        </svg>
                      </button>
                      <button
                        type="button"
                        className={`scratch-note-action-btn${note.pinned ? ' is-pinned' : ''}`}
                        onClick={() => togglePinScratchNote(note.id)}
                        aria-pressed={note.pinned}
                        aria-label={note.pinned ? '取消置顶' : '置顶'}
                      >
                        <svg
                          viewBox="0 0 16 16"
                          fill="none"
                          stroke="currentColor"
                          strokeWidth="1.45"
                          strokeLinecap="round"
                          strokeLinejoin="round"
                          aria-hidden="true"
                        >
                          <path d="M9.6 2.6L13.4 6.4L11.6 8.2L10.8 7.8L8.4 10.2L8.9 11.4L7.7 12.6L5.3 10.2L2.6 13.4L5.8 10.7L3.4 8.3L4.6 7.1L5.8 7.6L8.2 5.2L7.8 4.4L9.6 2.6Z" />
                        </svg>
                      </button>
                      <button
                        type="button"
                        className="scratch-note-action-btn is-danger"
                        onClick={() => handleDelete(note.id)}
                        aria-label="删除"
                      >
                        <svg
                          viewBox="0 0 16 16"
                          fill="none"
                          stroke="currentColor"
                          strokeWidth="1.45"
                          strokeLinecap="round"
                          strokeLinejoin="round"
                          aria-hidden="true"
                        >
                          <path d="M2.8 4.5H13.2" />
                          <path d="M6 4.5V3.3A1 1 0 0 1 7 2.3h2a1 1 0 0 1 1 1v1.2" />
                          <path d="M4.3 4.5L4.9 12.4A1.3 1.3 0 0 0 6.2 13.6h3.6a1.3 1.3 0 0 0 1.3-1.2l.6-7.9" />
                        </svg>
                      </button>
                    </div>
                  </div>
                </li>
              ))}
            </ul>
          )}
        </div>
      </aside>
    </div>
  );
};
