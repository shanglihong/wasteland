import React, { useEffect, useId, useMemo, useRef, useState } from 'react';
import {
  EMOTION_MOODS,
  MAX_NOTE_ANSWER_LENGTH,
  MAX_NOTE_CONTENT_LENGTH,
  MAX_NOTE_QUOTE_LENGTH,
  NOTE_TYPES,
  addBookNote,
  updateBookNote,
  type BookFolder,
  type BookNote,
  type EmotionMood,
  type NoteType,
  type ShelfBook,
} from '@/entities/bookshelf';
import { Modal, Select, toast } from '@/shared/ui';
import { buildHeadingOptions, getHeadingTitle } from '../lib/mindmapNodes';
import { EmotionMoodIcon, NoteTypeIcon } from './NoteTypeIcon';

export interface FragmentNoteModalProps {
  book: ShelfBook;
  currentFolder: BookFolder;
  mode: 'create' | 'edit';
  initialHeadingId?: string;
  editingNote?: BookNote | null;
  onClose: () => void;
}

export const FragmentNoteModal: React.FC<FragmentNoteModalProps> = ({
  book,
  currentFolder,
  mode,
  initialHeadingId = '',
  editingNote = null,
  onClose,
}) => {
  const isEdit = mode === 'edit' && editingNote !== null;
  const formId = useId();
  const textareaRef = useRef<HTMLTextAreaElement>(null);

  const [type, setType] = useState<NoteType>(
    isEdit ? editingNote.type : 'insight',
  );
  const [content, setContent] = useState(isEdit ? editingNote.content : '');
  const [sourceQuote, setSourceQuote] = useState(
    isEdit ? (editingNote.sourceQuote ?? '') : '',
  );
  const [answer, setAnswer] = useState(
    isEdit ? (editingNote.answer ?? '') : '',
  );
  const [emotionMood, setEmotionMood] = useState<EmotionMood | undefined>(
    isEdit ? editingNote.emotionMood : undefined,
  );
  const [folderId, setFolderId] = useState(
    isEdit ? editingNote.folderId : currentFolder.id,
  );
  const [headingId, setHeadingId] = useState(
    isEdit ? editingNote.headingId : initialHeadingId,
  );

  useEffect(() => {
    const id = window.requestAnimationFrame(() => {
      textareaRef.current?.focus();
    });
    return () => window.cancelAnimationFrame(id);
  }, []);

  const targetFolder = useMemo(
    () =>
      book.folders.find((item) => item.id === folderId) ?? currentFolder,
    [book.folders, currentFolder, folderId],
  );

  const validHeadingId = targetFolder.headings.some(
    (heading) => heading.id === headingId,
  )
    ? headingId
    : '';

  const noteTypeOptions = useMemo(
    () =>
      NOTE_TYPES.map((item) => ({
        value: item.id,
        label: item.label,
        icon: <NoteTypeIcon type={item.id} />,
      })),
    [],
  );

  const folderSelectOptions = useMemo(
    () =>
      book.folders.map((folder) => ({
        value: folder.id,
        label: folder.name,
      })),
    [book.folders],
  );

  const headingSelectOptions = useMemo(
    () => [
      { value: '', label: '不归小节标题（章顶默认区）' },
      ...buildHeadingOptions(targetFolder).map((option) => ({
        value: option.id,
        label: option.label,
      })),
    ],
    [targetFolder],
  );

  const handleSubmit = () => {
    if (isEdit && editingNote) {
      const result = updateBookNote(book.id, editingNote.id, {
        folderId: targetFolder.id,
        headingId: validHeadingId,
        type,
        content,
        sourceQuote: type === 'quote' ? '' : sourceQuote,
        answer: type === 'question' ? answer : undefined,
        emotionMood: type === 'emotion' ? emotionMood : undefined,
        location: editingNote.location,
        conceptId: editingNote.conceptId,
        mindmapNodeIds: editingNote.mindmapNodeIds,
      });
      if (result.error) {
        toast.error(result.error);
        textareaRef.current?.focus();
        return;
      }
      toast.success('已保存修改');
      onClose();
      return;
    }

    const result = addBookNote(book.id, {
      folderId: targetFolder.id,
      headingId: validHeadingId,
      type,
      content,
      sourceQuote: type === 'quote' ? '' : sourceQuote,
      answer: type === 'question' ? answer : undefined,
      emotionMood: type === 'emotion' ? emotionMood : undefined,
    });
    if (result.error) {
      toast.error(result.error);
      textareaRef.current?.focus();
      return;
    }
    const headingTitle = getHeadingTitle(targetFolder.headings, validHeadingId);
    toast.success(
      `已记录至「${targetFolder.name}${headingTitle ? ` · ${headingTitle}` : ''}」`,
    );
    onClose();
  };

  const handleTextareaKeyDown = (
    event: React.KeyboardEvent<HTMLTextAreaElement>,
  ) => {
    if (event.nativeEvent.isComposing) {
      return;
    }
    if ((event.metaKey || event.ctrlKey) && event.key === 'Enter') {
      event.preventDefault();
      handleSubmit();
    }
  };

  return (
    <Modal
      isOpen
      size="lg"
      title={isEdit ? '编辑碎片笔记' : '记录碎片笔记'}
      subtitle={targetFolder.name}
      bodyClassName="frag-modal-body"
      footer={
        <>
          <span className="frag-composer-shortcut">Cmd/Ctrl + Enter 提交</span>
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
              onClick={handleSubmit}
            >
              {isEdit ? '保存修改' : '保存碎片'}
            </button>
          </div>
        </>
      }
      onClose={onClose}
    >
      {isEdit ? (
        <div className="frag-modal-field">
          <span className="frag-modal-label">碎片类型</span>
          <Select
            value={type}
            options={noteTypeOptions}
            onChange={(nextType) => setType(nextType as NoteType)}
            ariaLabel="碎片笔记类型"
          />
        </div>
      ) : (
        <div className="frag-modal-select-grid">
          <div className="frag-modal-field">
            <span className="frag-modal-label">碎片类型</span>
            <Select
              value={type}
              options={noteTypeOptions}
              onChange={(nextType) => setType(nextType as NoteType)}
              ariaLabel="碎片笔记类型"
            />
          </div>
          <div className="frag-modal-field">
            <span className="frag-modal-label">归属小节</span>
            <Select
              value={validHeadingId}
              options={headingSelectOptions}
              onChange={setHeadingId}
              ariaLabel="归属章内标题"
              title="归属章内一级或二级标题（可选）"
            />
          </div>
        </div>
      )}

      {type === 'emotion' && (
        <div className="frag-modal-field">
          <span className="frag-modal-label">
            <span>情绪倾向</span>
            <span className="frag-modal-label-optional">选填</span>
          </span>
          <div
            className="frag-mood-picker"
            role="radiogroup"
            aria-label="选择情绪倾向"
          >
            {EMOTION_MOODS.map((item) => {
              const isSelected = emotionMood === item.id;
              return (
                <button
                  key={item.id}
                  type="button"
                  role="radio"
                  aria-checked={isSelected}
                  className={`frag-mood-btn frag-mood-btn--${item.id}${isSelected ? ' is-selected' : ''}`}
                  onClick={() =>
                    setEmotionMood((prev) =>
                      prev === item.id ? undefined : item.id,
                    )
                  }
                >
                  <EmotionMoodIcon
                    mood={item.id}
                    className="frag-mood-icon"
                  />
                  <span>{item.label}</span>
                </button>
              );
            })}
          </div>
        </div>
      )}

      <div className="frag-modal-field">
        <label htmlFor={`${formId}-content`} className="frag-modal-label">
          {type === 'quote' ? '金句摘录' : '笔记正文'}
        </label>
        <textarea
          id={`${formId}-content`}
          ref={textareaRef}
          rows={4}
          className="ui-modal-textarea"
          value={content}
          maxLength={MAX_NOTE_CONTENT_LENGTH}
          onChange={(event) => setContent(event.target.value)}
          onKeyDown={handleTextareaKeyDown}
          placeholder={
            type === 'quote'
              ? '摘录或粘贴让你触动的金句原文...'
              : type === 'question'
                ? '写下你在阅读中遇到的疑问...'
                : '记下此刻的想法、案例或灵感...'
          }
        />
      </div>

      {type !== 'quote' && (
        <div className="frag-modal-field">
          <label htmlFor={`${formId}-quote`} className="frag-modal-label">
            <span>所引原文</span>
            <span className="frag-modal-label-optional">选填</span>
          </label>
          <textarea
            id={`${formId}-quote`}
            rows={4}
            className="ui-modal-textarea"
            value={sourceQuote}
            maxLength={MAX_NOTE_QUOTE_LENGTH}
            onChange={(event) => setSourceQuote(event.target.value)}
            onKeyDown={handleTextareaKeyDown}
            placeholder="摘录或粘贴触发这条笔记的原文..."
          />
        </div>
      )}

      {type === 'question' && (
        <div className="frag-modal-field">
          <label htmlFor={`${formId}-answer`} className="frag-modal-label">
            <span>解答</span>
            <span className="frag-modal-label-optional">
              选填 · 填写后自动标为已解
            </span>
          </label>
          <textarea
            id={`${formId}-answer`}
            rows={2}
            className="ui-modal-textarea"
            value={answer}
            maxLength={MAX_NOTE_ANSWER_LENGTH}
            onChange={(event) => setAnswer(event.target.value)}
            onKeyDown={handleTextareaKeyDown}
            placeholder="写下你的解答..."
          />
        </div>
      )}

      {isEdit && (
        <div className="frag-modal-field">
          <span className="frag-modal-label">归属位置</span>
          <div className="frag-modal-select-grid">
            <Select
              value={targetFolder.id}
              options={folderSelectOptions}
              onChange={(nextFolderId) => {
                setFolderId(nextFolderId);
                setHeadingId('');
              }}
              ariaLabel="所属子目录"
              title="所属子目录"
            />
            <Select
              value={validHeadingId}
              options={headingSelectOptions}
              onChange={setHeadingId}
              ariaLabel="归属章内标题"
              title="归属章内一级或二级标题（可选）"
            />
          </div>
        </div>
      )}
    </Modal>
  );
};
