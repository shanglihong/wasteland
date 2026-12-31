import React, { useEffect, useId, useMemo, useRef, useState } from 'react';
import {
  EMOTION_MOODS,
  EmotionMoodIcon,
  MAX_NOTE_ANSWER_LENGTH,
  MAX_NOTE_CONTENT_LENGTH,
  MAX_NOTE_QUOTE_LENGTH,
  NOTE_TYPES,
  NoteTypeIcon,
  createBookNoteApi,
  updateBookNoteApi,
  upsertBookNote,
  type BookFolder,
  type BookNote,
  type EmotionMood,
  type NoteType,
  type ShelfBook,
} from '@/entities/bookshelf';
import { useBookshelfErrorHandler } from '@/features/bookshelf-manage';
import {
  Modal,
  PlusIcon,
  RichTextEditor,
  Select,
  toast,
  type RichTextEditorHandle,
} from '@/shared/ui';
import { buildHeadingOptions, getHeadingTitle } from '../lib/mindmapNodes';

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
  const quoteTextareaRef = useRef<HTMLTextAreaElement>(null);
  const richEditorRef = useRef<RichTextEditorHandle>(null);
  const answerEditorRef = useRef<RichTextEditorHandle>(null);
  const handleBookshelfError = useBookshelfErrorHandler();
  const [isSubmitting, setIsSubmitting] = useState(false);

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
  const [showSourceQuote, setShowSourceQuote] = useState(
    Boolean(isEdit && editingNote.sourceQuote),
  );
  const [showAnswer, setShowAnswer] = useState(
    Boolean(isEdit && editingNote.answer),
  );
  const [answerAutoFocus, setAnswerAutoFocus] = useState(false);
  const [showLocationPicker, setShowLocationPicker] = useState(false);

  const focusContentInput = () => {
    if (type === 'quote') {
      textareaRef.current?.focus();
    } else {
      richEditorRef.current?.focus();
    }
  };

  useEffect(() => {
    if (type !== 'quote') {
      return;
    }
    const id = window.requestAnimationFrame(() => {
      textareaRef.current?.focus();
    });
    return () => window.cancelAnimationFrame(id);
  }, [type]);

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

  const handleSubmit = async () => {
    if (isSubmitting) {
      return;
    }
    const trimmedContent = content.trim();
    if (!trimmedContent) {
      toast.error('碎片正文不能为空');
      focusContentInput();
      return;
    }
    if (trimmedContent.length > MAX_NOTE_CONTENT_LENGTH) {
      toast.error(`碎片正文请控制在 ${MAX_NOTE_CONTENT_LENGTH} 字以内`);
      focusContentInput();
      return;
    }
    const trimmedAnswer = answer.trim();
    if (type === 'question' && trimmedAnswer.length > MAX_NOTE_ANSWER_LENGTH) {
      toast.error(`疑问解答请控制在 ${MAX_NOTE_ANSWER_LENGTH} 字以内`);
      answerEditorRef.current?.focus();
      return;
    }

    setIsSubmitting(true);
    try {
      if (isEdit && editingNote) {
        const updated = await updateBookNoteApi(book.id, editingNote.id, {
          folderId: targetFolder.id,
          headingId: validHeadingId,
          type,
          content: trimmedContent,
          sourceQuote: type === 'quote' ? '' : sourceQuote.trim(),
          answer: type === 'question' ? answer.trim() : undefined,
          emotionMood: type === 'emotion' ? (emotionMood ?? '') : '',
          location: editingNote.location,
          conceptId: editingNote.conceptId,
        });
        upsertBookNote(book.id, updated);
        toast.success('已保存修改');
        onClose();
        return;
      }

      const created = await createBookNoteApi(book.id, {
        folderId: targetFolder.id,
        headingId: validHeadingId,
        type,
        content: trimmedContent,
        sourceQuote: type === 'quote' ? '' : sourceQuote.trim(),
        answer: type === 'question' ? answer.trim() : undefined,
        emotionMood: type === 'emotion' ? emotionMood : undefined,
      });
      upsertBookNote(book.id, created);
      const headingTitle = getHeadingTitle(
        targetFolder.headings,
        validHeadingId,
      );
      toast.success(
        `已记录至「${targetFolder.name}${headingTitle ? ` · ${headingTitle}` : ''}」`,
      );
      onClose();
    } catch (error) {
      handleBookshelfError(error, isEdit ? '保存修改失败，请稍后重试' : '保存碎片失败，请稍后重试');
      focusContentInput();
    } finally {
      setIsSubmitting(false);
    }
  };

  const handleTextareaKeyDown = (
    event: React.KeyboardEvent<HTMLTextAreaElement>,
  ) => {
    if (event.nativeEvent.isComposing) {
      return;
    }
    if ((event.metaKey || event.ctrlKey) && event.key === 'Enter') {
      event.preventDefault();
      void handleSubmit();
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
              disabled={isSubmitting}
              onClick={() => {
                void handleSubmit();
              }}
            >
              {isSubmitting ? '保存中...' : isEdit ? '保存修改' : '保存碎片'}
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
                  <EmotionMoodIcon mood={item.id} />
                  <span>{item.label}</span>
                </button>
              );
            })}
          </div>
        </div>
      )}

      <div className="frag-modal-field">
        {type === 'quote' ? (
          <label htmlFor={`${formId}-content`} className="frag-modal-label">
            <span>金句摘录</span>
          </label>
        ) : (
          <span
            className="frag-modal-label"
            onClick={() => richEditorRef.current?.focus()}
          >
            <span>笔记正文</span>
          </span>
        )}
        {type === 'quote' ? (
          <textarea
            id={`${formId}-content`}
            ref={textareaRef}
            rows={4}
            className="ui-modal-textarea"
            value={content}
            maxLength={MAX_NOTE_CONTENT_LENGTH}
            onChange={(event) => setContent(event.target.value)}
            onKeyDown={handleTextareaKeyDown}
            placeholder="摘录或粘贴让你触动的金句原文..."
          />
        ) : (
          <RichTextEditor
            ref={richEditorRef}
            id={`${formId}-content`}
            value={content}
            onChange={setContent}
            maxLength={MAX_NOTE_CONTENT_LENGTH}
            minHeight={124}
            autoFocus
            toolbarMode="focus"
            ariaLabel="笔记正文"
            placeholder={
              type === 'question'
                ? '写下你在阅读中遇到的疑问...'
                : '记下此刻的想法、案例或灵感...'
            }
            onSubmit={() => {
              void handleSubmit();
            }}
          />
        )}
      </div>

      {type !== 'quote' && showSourceQuote && (
        <div className="frag-modal-field">
          <label htmlFor={`${formId}-quote`} className="frag-modal-label">
            <span>所引原文</span>
          </label>
          <textarea
            id={`${formId}-quote`}
            ref={quoteTextareaRef}
            rows={3}
            className="ui-modal-textarea"
            value={sourceQuote}
            maxLength={MAX_NOTE_QUOTE_LENGTH}
            onChange={(event) => setSourceQuote(event.target.value)}
            onKeyDown={handleTextareaKeyDown}
            placeholder="摘录或粘贴触发这条笔记的原文..."
          />
        </div>
      )}

      {type === 'question' && showAnswer && (
        <div className="frag-modal-field">
          <span
            className="frag-modal-label"
            onClick={() => answerEditorRef.current?.focus()}
          >
            <span>解答</span>
            <span className="frag-modal-label-optional">填写后自动标为已解</span>
          </span>
          <RichTextEditor
            ref={answerEditorRef}
            id={`${formId}-answer`}
            value={answer}
            onChange={setAnswer}
            maxLength={MAX_NOTE_ANSWER_LENGTH}
            minHeight={84}
            autoFocus={answerAutoFocus}
            toolbarMode="focus"
            ariaLabel="疑问解答"
            placeholder="写下你的解答..."
            onSubmit={() => {
              void handleSubmit();
            }}
          />
        </div>
      )}

      {isEdit && showLocationPicker && (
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

      {((type !== 'quote' && !showSourceQuote) ||
        (type === 'question' && !showAnswer) ||
        (isEdit && !showLocationPicker)) && (
        <div className="frag-modal-optional-bar">
          {type !== 'quote' && !showSourceQuote && (
            <button
              type="button"
              className="frag-modal-optional-btn"
              onClick={() => {
                setShowSourceQuote(true);
                window.requestAnimationFrame(() => {
                  quoteTextareaRef.current?.focus();
                });
              }}
            >
              <PlusIcon className="frag-modal-optional-icon" />
              <span>添加所引原文</span>
            </button>
          )}
          {type === 'question' && !showAnswer && (
            <button
              type="button"
              className="frag-modal-optional-btn"
              onClick={() => {
                setAnswerAutoFocus(true);
                setShowAnswer(true);
              }}
            >
              <PlusIcon className="frag-modal-optional-icon" />
              <span>补充解答</span>
            </button>
          )}
          {isEdit && !showLocationPicker && (
            <button
              type="button"
              className="frag-modal-optional-btn"
              onClick={() => setShowLocationPicker(true)}
            >
              <PlusIcon className="frag-modal-optional-icon" />
              <span>调整归属位置</span>
            </button>
          )}
        </div>
      )}
    </Modal>
  );
};
