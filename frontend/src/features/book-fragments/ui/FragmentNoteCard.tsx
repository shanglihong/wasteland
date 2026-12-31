import React, { useEffect, useMemo, useRef, useState } from 'react';
import { Link } from 'react-router-dom';
import {
  EMOTION_MOOD_LABELS,
  MAX_NOTE_ANSWER_LENGTH,
  NOTE_TYPE_LABELS,
  NoteTypeIcon,
  deleteBookNoteApi,
  removeBookNote,
  updateBookNoteApi,
  upsertBookNote,
  type BookNote,
  type ShelfBook,
} from '@/entities/bookshelf';
import { useBookshelfErrorHandler } from '@/features/bookshelf-manage';
import {
  BookOpenIcon,
  CheckIcon,
  EditIcon,
  ExternalLinkIcon,
  MindMapIcon,
  RichTextContent,
  StarIcon,
  TrashIcon,
  toast,
} from '@/shared/ui';
import type { FlatMindmapNode } from '../lib/mindmapNodes';
import type { NoteDropPosition } from '../model/useNoteDragMove';

export interface FragmentNoteCardProps {
  book: ShelfBook;
  note: BookNote;
  mindmapNodes: readonly FlatMindmapNode[];
  onEdit: (note: BookNote) => void;
  isDragging?: boolean;
  dropIndicator?: NoteDropPosition | null;
  onDragStart?: (event: React.DragEvent<HTMLElement>) => void;
  onDragEnd?: () => void;
  onDragOver?: (event: React.DragEvent<HTMLElement>) => void;
  onDrop?: (event: React.DragEvent<HTMLElement>) => void;
}

export const FragmentNoteCard: React.FC<FragmentNoteCardProps> = ({
  book,
  note,
  mindmapNodes,
  onEdit,
  isDragging = false,
  dropIndicator = null,
  onDragStart,
  onDragEnd,
  onDragOver,
  onDrop,
}) => {
  const [isConfirmingDelete, setIsConfirmingDelete] = useState(false);
  const [isAnswering, setIsAnswering] = useState(false);
  const [isMutating, setIsMutating] = useState(false);
  const [answerDraft, setAnswerDraft] = useState(note.answer ?? '');
  const [isLinksHovered, setIsLinksHovered] = useState(false);
  const [isLinksPinned, setIsLinksPinned] = useState(false);
  const handleBookshelfError = useBookshelfErrorHandler();

  const answerInputRef = useRef<HTMLInputElement>(null);
  const linksWrapRef = useRef<HTMLDivElement>(null);
  const hoverCloseTimerRef = useRef<number | null>(null);

  const isLinksOpen = isLinksHovered || isLinksPinned;

  useEffect(() => {
    if (!isAnswering) {
      return;
    }
    const frameId = window.requestAnimationFrame(() => {
      answerInputRef.current?.focus();
    });
    return () => window.cancelAnimationFrame(frameId);
  }, [isAnswering]);

  useEffect(() => {
    return () => {
      if (hoverCloseTimerRef.current !== null) {
        window.clearTimeout(hoverCloseTimerRef.current);
      }
    };
  }, []);

  useEffect(() => {
    if (!isLinksPinned) {
      return;
    }
    const handlePointerDown = (event: MouseEvent) => {
      if (!linksWrapRef.current?.contains(event.target as Node)) {
        setIsLinksPinned(false);
        setIsLinksHovered(false);
      }
    };
    const handleKeyDown = (event: KeyboardEvent) => {
      if (event.key === 'Escape') {
        setIsLinksPinned(false);
        setIsLinksHovered(false);
      }
    };
    document.addEventListener('mousedown', handlePointerDown);
    window.addEventListener('keydown', handleKeyDown);
    return () => {
      document.removeEventListener('mousedown', handlePointerDown);
      window.removeEventListener('keydown', handleKeyDown);
    };
  }, [isLinksPinned]);

  const linkedNodes = useMemo(() => {
    if (note.mindmapNodeIds.length === 0) {
      return [];
    }
    const nodeMap = new Map(mindmapNodes.map((item) => [item.id, item]));
    return note.mindmapNodeIds
      .map((id) => nodeMap.get(id))
      .filter((item): item is FlatMindmapNode => Boolean(item));
  }, [mindmapNodes, note.mindmapNodeIds]);

  const handleLinksMouseEnter = () => {
    if (hoverCloseTimerRef.current !== null) {
      window.clearTimeout(hoverCloseTimerRef.current);
      hoverCloseTimerRef.current = null;
    }
    setIsLinksHovered(true);
  };

  const handleLinksMouseLeave = () => {
    hoverCloseTimerRef.current = window.setTimeout(() => {
      setIsLinksHovered(false);
      hoverCloseTimerRef.current = null;
    }, 140);
  };

  const handleConfirmDelete = async () => {
    if (isMutating) {
      return;
    }
    setIsMutating(true);
    try {
      await deleteBookNoteApi(book.id, note.id);
      removeBookNote(book.id, note.id);
      setIsConfirmingDelete(false);
      toast.info('已从工作台删除');
    } catch (error) {
      handleBookshelfError(error, '删除碎片失败，请稍后重试');
    } finally {
      setIsMutating(false);
    }
  };

  const handleSaveAnswer = async () => {
    if (isMutating) {
      return;
    }
    setIsMutating(true);
    try {
      const updated = await updateBookNoteApi(book.id, note.id, {
        answer: answerDraft.trim(),
      });
      upsertBookNote(book.id, updated);
      setIsAnswering(false);
      toast.success('已保存解答');
    } catch (error) {
      handleBookshelfError(error, '保存解答失败，请稍后重试');
    } finally {
      setIsMutating(false);
    }
  };

  const handleToggleResolved = async () => {
    if (isMutating) {
      return;
    }
    setIsMutating(true);
    try {
      const updated = await updateBookNoteApi(book.id, note.id, {
        resolved: !note.resolved,
      });
      upsertBookNote(book.id, updated);
    } catch (error) {
      handleBookshelfError(error, '更新疑问状态失败，请稍后重试');
    } finally {
      setIsMutating(false);
    }
  };

  const handleToggleStar = async () => {
    if (isMutating) {
      return;
    }
    setIsMutating(true);
    try {
      const updated = await updateBookNoteApi(book.id, note.id, {
        starred: !note.starred,
      });
      upsertBookNote(book.id, updated);
      toast.info(updated.starred ? '已收藏金句' : '已取消收藏');
    } catch (error) {
      handleBookshelfError(error, '更新收藏状态失败，请稍后重试');
    } finally {
      setIsMutating(false);
    }
  };

  const handleToggleDone = async () => {
    if (isMutating) {
      return;
    }
    setIsMutating(true);
    try {
      const updated = await updateBookNoteApi(book.id, note.id, {
        done: !note.done,
      });
      upsertBookNote(book.id, updated);
    } catch (error) {
      handleBookshelfError(error, '更新践行状态失败，请稍后重试');
    } finally {
      setIsMutating(false);
    }
  };

  const pinActions = isConfirmingDelete || isAnswering;

  const isActionDone = note.type === 'action' && Boolean(note.done);
  const moodClass =
    note.type === 'emotion' && note.emotionMood
      ? ` frag-note-card--mood-${note.emotionMood}`
      : '';
  const dragClass = `${isDragging ? ' is-dragging' : ''}${dropIndicator ? ` is-drop-${dropIndicator}` : ''}`;
  const isDraggable = Boolean(onDragStart) && !isAnswering && !isConfirmingDelete;
  const wereadHref = note.source === 'weread_sync' ? (note.sourceUrl || book.wereadUrl) : '';

  return (
    <article
      data-note-card={note.id}
      draggable={isDraggable}
      onDragStart={isDraggable ? onDragStart : undefined}
      onDragEnd={onDragEnd}
      onDragOver={onDragOver}
      onDrop={onDrop}
      className={`frag-note-card frag-note-card--${note.type}${moodClass}${isActionDone ? ' is-done' : ''}${dragClass}`}
    >
      <div className="frag-note-head">
        <div className="frag-note-eyebrow-group">
          <span className="frag-note-eyebrow">
            <NoteTypeIcon
              type={note.type}
              emotionMood={note.emotionMood}
              className="frag-note-eyebrow-icon"
            />
            <span>{NOTE_TYPE_LABELS[note.type]}</span>
          </span>

          {note.type === 'emotion' && note.emotionMood && (
            <>
              <span className="frag-meta-sep" aria-hidden="true">
                ·
              </span>
              <span
                className={`frag-emotion-mood frag-emotion-mood--${note.emotionMood}`}
              >
                {EMOTION_MOOD_LABELS[note.emotionMood]}
              </span>
            </>
          )}

          {note.type === 'question' && (
            <>
              <span className="frag-meta-sep" aria-hidden="true">
                ·
              </span>
              <span
                className={`frag-question-status${note.resolved ? ' is-resolved' : ''}`}
              >
                {note.resolved ? '已解' : '待解'}
              </span>
            </>
          )}

          {note.location && (
            <>
              <span className="frag-meta-sep" aria-hidden="true">
                ·
              </span>
              <span className="frag-note-location">{note.location}</span>
            </>
          )}

          <span className="frag-meta-sep" aria-hidden="true">
            ·
          </span>
          <span className="frag-note-time">{note.createdAt}</span>
        </div>

        <div className="frag-note-head-right">
          <div
            className={`frag-note-actions${pinActions ? ' is-pinned' : ''}`}
          >
            {note.type === 'question' && (
              <>
                <button
                  type="button"
                  className="frag-action-btn"
                  onClick={() => {
                    setAnswerDraft(note.answer ?? '');
                    setIsAnswering((prev) => !prev);
                  }}
                >
                  {note.answer ? '改答' : '补答'}
                </button>
                <button
                  type="button"
                  className="frag-action-btn is-accent"
                  disabled={isMutating}
                  onClick={() => {
                    void handleToggleResolved();
                  }}
                >
                  {note.resolved ? '标待解' : '标已解'}
                </button>
              </>
            )}

            {note.type === 'quote' && (
              <button
                type="button"
                className={`frag-action-btn frag-action-icon-btn${note.starred ? ' is-starred' : ''}`}
                disabled={isMutating}
                onClick={() => {
                  void handleToggleStar();
                }}
                aria-label={note.starred ? '取消收藏金句' : '收藏金句'}
                aria-pressed={Boolean(note.starred)}
                title={note.starred ? '已收藏 · 点击取消' : '收藏金句'}
              >
                <StarIcon
                  className="frag-action-icon"
                  filled={Boolean(note.starred)}
                />
              </button>
            )}

            {note.type === 'action' && (
              <button
                type="button"
                className={`frag-action-btn frag-action-icon-btn${note.done ? ' is-done-active' : ''}`}
                disabled={isMutating}
                onClick={() => {
                  void handleToggleDone();
                }}
                aria-label={note.done ? '取消已践行标记' : '标记为已践行'}
                aria-pressed={Boolean(note.done)}
                title={note.done ? '已践行 · 点击取消' : '标为已践行'}
              >
                <CheckIcon className="frag-action-icon" />
              </button>
            )}

            {isConfirmingDelete ? (
              <>
                <span className="frag-delete-hint">
                  {note.synced ? '仅删工作台' : '确认？'}
                </span>
                <button
                  type="button"
                  className="frag-action-btn is-danger"
                  disabled={isMutating}
                  onClick={() => {
                    void handleConfirmDelete();
                  }}
                >
                  删除
                </button>
                <button
                  type="button"
                  className="frag-action-btn"
                  onClick={() => setIsConfirmingDelete(false)}
                >
                  取消
                </button>
              </>
            ) : (
              <>
                <button
                  type="button"
                  className="frag-action-btn frag-action-icon-btn"
                  onClick={() => {
                    setIsConfirmingDelete(false);
                    setIsAnswering(false);
                    onEdit(note);
                  }}
                  aria-label="编辑碎片"
                  title="编辑碎片"
                >
                  <EditIcon className="frag-action-icon" />
                </button>
                <button
                  type="button"
                  className="frag-action-btn frag-action-icon-btn is-danger-hover"
                  onClick={() => setIsConfirmingDelete(true)}
                  aria-label="删除碎片"
                  title="删除碎片"
                >
                  <TrashIcon className="frag-action-icon" />
                </button>
              </>
            )}
          </div>
        </div>
      </div>

      <div
        className={`frag-note-body frag-note-body--${note.type}${isActionDone ? ' is-done' : ''}`}
      >
        {note.type === 'quote' ? (
          note.content
        ) : (
          <RichTextContent content={note.content} />
        )}
      </div>

      {note.type !== 'quote' && note.sourceQuote && (
        <div className="frag-note-quote-ref">原文：{note.sourceQuote}</div>
      )}

      {note.type === 'question' && (note.answer || isAnswering) && (
        <div className="frag-note-answer">
          {note.answer && !isAnswering && (
            <div className="frag-note-answer-text">
              <span className="frag-note-answer-label">解答</span>
              <RichTextContent
                content={note.answer}
                compact
                className="frag-note-answer-body"
              />
            </div>
          )}
          {isAnswering && (
            <div className="frag-note-answer-form">
              <input
                ref={answerInputRef}
                type="text"
                className="frag-input"
                value={answerDraft}
                maxLength={MAX_NOTE_ANSWER_LENGTH}
                onChange={(event) => setAnswerDraft(event.target.value)}
                onKeyDown={(event) => {
                  if (event.nativeEvent.isComposing) {
                    return;
                  }
                  if (event.key === 'Enter') {
                    event.preventDefault();
                    void handleSaveAnswer();
                  } else if (event.key === 'Escape') {
                    event.preventDefault();
                    setIsAnswering(false);
                  }
                }}
                placeholder="写下你的解答，回车保存..."
                aria-label="疑问解答"
              />
              <button
                type="button"
                className="frag-btn frag-btn--primary"
                disabled={isMutating}
                onClick={() => {
                  void handleSaveAnswer();
                }}
              >
                保存
              </button>
              <button
                type="button"
                className="frag-btn frag-btn--ghost"
                onClick={() => setIsAnswering(false)}
              >
                取消
              </button>
            </div>
          )}
        </div>
      )}

      {(linkedNodes.length > 0 || Boolean(wereadHref)) && (
        <div className="frag-note-foot">
          {linkedNodes.length > 0 && (
            <div
              ref={linksWrapRef}
              className="frag-mindmap-links-wrap"
              onMouseEnter={handleLinksMouseEnter}
              onMouseLeave={handleLinksMouseLeave}
            >
              <button
                type="button"
                className={`frag-mindmap-count-btn${isLinksOpen ? ' is-open' : ''}`}
                onClick={() => setIsLinksPinned((prev) => !prev)}
                aria-expanded={isLinksOpen}
                aria-label={`查看关联的 ${linkedNodes.length} 个导图节点`}
                title={`关联导图节点 · ${linkedNodes.length}`}
              >
                <MindMapIcon className="frag-mindmap-count-icon" />
                <span className="frag-mindmap-count-num">
                  {linkedNodes.length}
                </span>
              </button>

              {isLinksOpen && (
                <div
                  className="frag-mindmap-popover"
                  role="region"
                  aria-label="关联思维导图节点"
                >
                  <div className="frag-mindmap-popover-head">
                    关联导图节点 · {linkedNodes.length}
                  </div>
                  <div className="frag-mindmap-popover-list">
                    {linkedNodes.map((node) => (
                      <Link
                        key={node.id}
                        to={`/reading/${book.id}/mindmap?node=${encodeURIComponent(node.id)}`}
                        className="frag-mindmap-popover-item"
                        onClick={() => {
                          setIsLinksPinned(false);
                          setIsLinksHovered(false);
                        }}
                      >
                        <span className="frag-mindmap-popover-path">
                          {node.path.length > 0
                            ? node.path.join(' / ')
                            : node.topic}
                        </span>
                        <ExternalLinkIcon className="frag-meta-link-icon" />
                      </Link>
                    ))}
                  </div>
                </div>
              )}
            </div>
          )}

          {wereadHref && (
            <a
              href={wereadHref}
              target="_blank"
              rel="noopener noreferrer"
              className="frag-mindmap-count-btn frag-foot-link frag-foot-icon-only"
              aria-label="跳转至微信读书定位原文"
              title="微信读书 · 定位原文"
            >
              <BookOpenIcon
                className="frag-mindmap-count-icon"
                strokeWidth={1.65}
              />
            </a>
          )}
        </div>
      )}
    </article>
  );
};
