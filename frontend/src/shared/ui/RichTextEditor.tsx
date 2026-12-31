import {
  forwardRef,
  useEffect,
  useImperativeHandle,
  useRef,
  useState,
} from 'react';
import Link from '@tiptap/extension-link';
import Placeholder from '@tiptap/extension-placeholder';
import StarterKit from '@tiptap/starter-kit';
import {
  EditorContent,
  Mark,
  markInputRule,
  markPasteRule,
  useEditor,
  type Editor,
} from '@tiptap/react';
import { Markdown } from 'tiptap-markdown';
import { normalizeLinkHref } from '@/shared/lib';
import './RichTextEditor.css';

export interface RichTextEditorHandle {
  focus: () => void;
}

export interface RichTextEditorProps {
  id?: string;
  value: string;
  onChange: (markdown: string) => void;
  placeholder?: string;
  maxLength?: number;
  minHeight?: number;
  autoFocus?: boolean;
  ariaLabel?: string;
  onSubmit?: () => void;
}

interface MarkdownStorageLike {
  markdown?: { getMarkdown?: () => string };
}

interface MarkdownItInlineStateLike {
  src: string;
  pos: number;
  posMax: number;
  md: {
    inline: {
      tokenize: (state: MarkdownItInlineStateLike) => void;
    };
  };
  push: (type: string, tag: string, nesting: number) => void;
}

interface MarkdownItLike {
  __wastelandRulesRegistered?: Record<string, boolean>;
  inline: {
    ruler: {
      before: (
        beforeName: string,
        ruleName: string,
        fn: (state: MarkdownItInlineStateLike, silent: boolean) => boolean,
      ) => void;
    };
  };
}

interface ToolbarItem {
  key: string;
  label: string;
  title: string;
  dividerBefore?: boolean;
  path: string;
  isActive: (editor: Editor | null) => boolean;
  run: (editor: Editor) => void;
}

interface DelimitedMarkConfig {
  name: string;
  tag: string;
  delimiter: string;
  shortcut: string;
}

function escapeRegExp(raw: string): string {
  return raw.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
}

function registerMarkdownDelimitedRule(
  md: MarkdownItLike,
  name: string,
  tag: string,
  delimiter: string,
): void {
  md.__wastelandRulesRegistered ??= {};
  if (md.__wastelandRulesRegistered[name]) {
    return;
  }
  md.__wastelandRulesRegistered[name] = true;

  const delimLen = delimiter.length;

  md.inline.ruler.before('emphasis', `wasteland_${name}`, (state, silent) => {
    const start = state.pos;
    if (
      start + delimLen * 2 > state.posMax ||
      !state.src.startsWith(delimiter, start)
    ) {
      return false;
    }

    const closingIndex = state.src.indexOf(delimiter, start + delimLen);
    if (closingIndex === -1 || closingIndex + delimLen > state.posMax) {
      return false;
    }

    if (closingIndex === start + delimLen) {
      return false;
    }

    if (!silent) {
      const prevPosMax = state.posMax;
      state.push(`${tag}_open`, tag, 1);
      state.pos = start + delimLen;
      state.posMax = closingIndex;
      state.md.inline.tokenize(state);
      state.posMax = prevPosMax;
      state.push(`${tag}_close`, tag, -1);
    }

    state.pos = closingIndex + delimLen;
    return true;
  });
}

function createDelimitedMark(config: DelimitedMarkConfig) {
  const escaped = escapeRegExp(config.delimiter);
  const firstCharEscaped = escapeRegExp(config.delimiter[0]);
  const pattern = `(${escaped}([^${firstCharEscaped}\\n]+?)${escaped})`;
  const inputRegex = new RegExp(`${pattern}$`);
  const pasteRegex = new RegExp(pattern, 'g');

  return Mark.create({
    name: config.name,
    parseHTML() {
      return [{ tag: config.tag }];
    },
    renderHTML({ HTMLAttributes }) {
      return [config.tag, HTMLAttributes, 0];
    },
    addKeyboardShortcuts() {
      return {
        [config.shortcut]: () => this.editor.commands.toggleMark(this.name),
      };
    },
    addInputRules() {
      return [markInputRule({ find: inputRegex, type: this.type })];
    },
    addPasteRules() {
      return [markPasteRule({ find: pasteRegex, type: this.type })];
    },
    addStorage() {
      return {
        markdown: {
          serialize: {
            open: config.delimiter,
            close: config.delimiter,
            mixable: true,
            expelEnclosingWhitespace: false,
          },
          parse: {
            setup(markdownit: MarkdownItLike) {
              registerMarkdownDelimitedRule(
                markdownit,
                config.name,
                config.tag,
                config.delimiter,
              );
            },
          },
        },
      };
    },
  });
}

const HighlightMark = createDelimitedMark({
  name: 'highlight',
  tag: 'mark',
  delimiter: '==',
  shortcut: 'Mod-Shift-h',
});

const UnderlineMark = createDelimitedMark({
  name: 'underline',
  tag: 'u',
  delimiter: '++',
  shortcut: 'Mod-u',
});

const FORMAT_TOOLBAR_ITEMS: readonly ToolbarItem[] = [
  {
    key: 'bold',
    label: '加粗',
    title: '加粗 (Cmd/Ctrl + B)',
    path: 'M7 5h6a3.5 3.5 0 0 1 0 7H7V5Zm0 7h7a3.5 3.5 0 0 1 0 7H7v-7Z',
    isActive: (e) => Boolean(e?.isActive('bold')),
    run: (e) => e.chain().focus().toggleBold().run(),
  },
  {
    key: 'italic',
    label: '斜体',
    title: '斜体 (Cmd/Ctrl + I)',
    path: 'M10 5h8M6 19h8M14 5l-4 14',
    isActive: (e) => Boolean(e?.isActive('italic')),
    run: (e) => e.chain().focus().toggleItalic().run(),
  },
  {
    key: 'underline',
    label: '下划线',
    title: '下划线 (Cmd/Ctrl + U 或 ++文字++)',
    path: 'M7 5v6a5 5 0 0 0 10 0V5M5 19h14',
    isActive: (e) => Boolean(e?.isActive('underline')),
    run: (e) => e.chain().focus().toggleMark('underline').run(),
  },
  {
    key: 'strike',
    label: '删除线',
    title: '删除线',
    path: 'M16 7.5c0-1.6-1.7-2.5-4-2.5s-4 .9-4 2.5c0 1.4 1.1 2.2 4 2.7m4.5 5.3c0 2-1.8 3.5-4.5 3.5s-4.5-1.1-4.5-2.8M4 12h16',
    isActive: (e) => Boolean(e?.isActive('strike')),
    run: (e) => e.chain().focus().toggleStrike().run(),
  },
  {
    key: 'highlight',
    label: '文案高亮',
    title: '高亮 (Cmd/Ctrl + Shift + H 或 ==文字==)',
    path: 'm14.8 4.5 4.7 4.7-7.8 7.8-4.7-4.7 7.8-7.8ZM7 12.3l-2.2 4.9 4.9-2.2M4 19.5h16',
    isActive: (e) => Boolean(e?.isActive('highlight')),
    run: (e) => e.chain().focus().toggleMark('highlight').run(),
  },
  {
    key: 'code',
    label: '行内代码',
    title: '行内代码',
    path: 'm8 8-4 4 4 4M16 8l4 4-4 4M13.5 6l-3 12',
    isActive: (e) => Boolean(e?.isActive('code')),
    run: (e) => e.chain().focus().toggleCode().run(),
  },
  {
    key: 'bulletList',
    label: '无序列表',
    title: '无序列表 (- )',
    dividerBefore: true,
    path: 'M5 7h.01M5 12h.01M5 17h.01M9.5 7H19M9.5 12H19M9.5 17H19',
    isActive: (e) => Boolean(e?.isActive('bulletList')),
    run: (e) => e.chain().focus().toggleBulletList().run(),
  },
  {
    key: 'orderedList',
    label: '有序列表',
    title: '有序列表 (1. )',
    path: 'M4.5 6.5h1v4M4 10.5h2M4 14.5c.3-.5.8-.7 1.3-.7.8 0 1.3.4 1.3 1.1 0 .6-.4 1-1.1 1.4L4 17.5h2.7M10 7h9M10 12h9M10 17h9',
    isActive: (e) => Boolean(e?.isActive('orderedList')),
    run: (e) => e.chain().focus().toggleOrderedList().run(),
  },
  {
    key: 'blockquote',
    label: '引用块',
    title: '引用 (> )',
    path: 'M5 6v12M9.5 8h9.5M9.5 12h7.5M9.5 16h8.5',
    isActive: (e) => Boolean(e?.isActive('blockquote')),
    run: (e) => e.chain().focus().toggleBlockquote().run(),
  },
];

function getEditorMarkdown(editor: Editor | null): string {
  if (!editor) {
    return '';
  }
  const storage = editor.storage as MarkdownStorageLike;
  return typeof storage.markdown?.getMarkdown === 'function'
    ? storage.markdown.getMarkdown()
    : editor.getText();
}

export const RichTextEditor = forwardRef<
  RichTextEditorHandle,
  RichTextEditorProps
>(
  (
    {
      id,
      value,
      onChange,
      placeholder = '',
      maxLength,
      minHeight = 112,
      autoFocus = false,
      ariaLabel,
      onSubmit,
    },
    ref,
  ) => {
    const onChangeRef = useRef(onChange);
    const onSubmitRef = useRef(onSubmit);
    const lastEmittedRef = useRef(value);
    const linkInputRef = useRef<HTMLInputElement>(null);

    const [isLinkBarOpen, setIsLinkBarOpen] = useState(false);
    const [linkDraft, setLinkDraft] = useState('');
    const [linkError, setLinkError] = useState('');
    const [, setSelectionTick] = useState(0);

    onChangeRef.current = onChange;
    onSubmitRef.current = onSubmit;

    const editor = useEditor({
      extensions: [
        StarterKit.configure({
          heading: false,
          codeBlock: false,
          horizontalRule: false,
        }),
        HighlightMark,
        UnderlineMark,
        Link.configure({
          openOnClick: false,
          autolink: true,
          linkOnPaste: true,
          protocols: ['http', 'https', 'mailto'],
          HTMLAttributes: {
            rel: 'noopener noreferrer',
            target: '_blank',
          },
        }),
        Placeholder.configure({ placeholder }),
        Markdown.configure({
          html: false,
          tightLists: true,
          breaks: true,
          transformPastedText: true,
          transformCopiedText: true,
        }),
      ],
      content: value,
      editorProps: {
        attributes: {
          ...(id ? { id } : {}),
          class: 'ui-rte-prose ui-richtext',
          ...(ariaLabel ? { 'aria-label': ariaLabel } : {}),
          spellcheck: 'false',
        },
        handleKeyDown: (_view, event) => {
          if (event.isComposing) {
            return false;
          }
          if (
            (event.metaKey || event.ctrlKey) &&
            event.key === 'Enter' &&
            onSubmitRef.current
          ) {
            event.preventDefault();
            onSubmitRef.current();
            return true;
          }
          return false;
        },
      },
      onUpdate: ({ editor: currentEditor }) => {
        const nextMarkdown = getEditorMarkdown(currentEditor);
        lastEmittedRef.current = nextMarkdown;
        onChangeRef.current(nextMarkdown);
      },
      onTransaction: () => {
        setSelectionTick((prev) => prev + 1);
      },
    });

    useEffect(() => {
      if (!editor) {
        return;
      }
      const ext = editor.extensionManager.extensions.find(
        (item) => item.name === 'placeholder',
      );
      if (ext?.options) {
        ext.options.placeholder = placeholder;
        editor.view.dispatch(editor.state.tr);
      }
    }, [editor, placeholder]);

    useEffect(() => {
      if (!editor || value === lastEmittedRef.current) {
        return;
      }
      lastEmittedRef.current = value;
      editor.commands.setContent(value, false);
    }, [editor, value]);

    useEffect(() => {
      if (!autoFocus || !editor) {
        return;
      }
      const frameId = window.requestAnimationFrame(() => {
        editor.commands.focus('end');
      });
      return () => window.cancelAnimationFrame(frameId);
    }, [autoFocus, editor]);

    useEffect(() => {
      if (!isLinkBarOpen) {
        return;
      }
      const frameId = window.requestAnimationFrame(() => {
        linkInputRef.current?.focus();
        linkInputRef.current?.select();
      });
      return () => window.cancelAnimationFrame(frameId);
    }, [isLinkBarOpen]);

    useImperativeHandle(
      ref,
      () => ({
        focus: () => editor?.commands.focus('end'),
      }),
      [editor],
    );

    const closeLinkBar = () => {
      setIsLinkBarOpen(false);
      setLinkError('');
      editor?.commands.focus();
    };

    const toggleLinkBar = () => {
      if (!editor) {
        return;
      }
      setLinkDraft(
        (editor.getAttributes('link').href as string | undefined) ?? '',
      );
      setLinkError('');
      setIsLinkBarOpen((prev) => !prev);
    };

    const applyLink = () => {
      if (!editor) {
        return;
      }
      const trimmed = linkDraft.trim();
      if (!trimmed) {
        editor.chain().focus().extendMarkRange('link').unsetLink().run();
        closeLinkBar();
        return;
      }
      const normalized = normalizeLinkHref(trimmed);
      if (!normalized) {
        setLinkError('仅支持 http://、https:// 或 mailto: 链接');
        return;
      }
      if (editor.state.selection.empty && !editor.isActive('link')) {
        editor
          .chain()
          .focus()
          .insertContent({
            type: 'text',
            text: trimmed,
            marks: [{ type: 'link', attrs: { href: normalized } }],
          })
          .run();
      } else {
        editor
          .chain()
          .focus()
          .extendMarkRange('link')
          .setLink({ href: normalized })
          .run();
      }
      closeLinkBar();
    };

    const removeLink = () => {
      editor?.chain().focus().extendMarkRange('link').unsetLink().run();
      setLinkDraft('');
      closeLinkBar();
    };

    const currentLength = value.trim().length;
    const isOverLimit =
      typeof maxLength === 'number' && currentLength > maxLength;
    const isNearLimit =
      typeof maxLength === 'number' &&
      !isOverLimit &&
      currentLength >= Math.floor(maxLength * 0.9);
    const isLinkActive = Boolean(editor?.isActive('link') || isLinkBarOpen);

    return (
      <div className={`ui-rte${isOverLimit ? ' is-over-limit' : ''}`}>
        <div
          className="ui-rte-toolbar"
          role="toolbar"
          aria-label="富文本格式工具栏"
        >
          <div className="ui-rte-toolbar-group">
            {FORMAT_TOOLBAR_ITEMS.map((item) => {
              const active = item.isActive(editor);
              return (
                <span key={item.key} className="ui-rte-tool-slot">
                  {item.dividerBefore && (
                    <span className="ui-rte-divider" aria-hidden="true" />
                  )}
                  <button
                    type="button"
                    className={`ui-rte-tool-btn${active ? ' is-active' : ''}`}
                    onMouseDown={(event) => event.preventDefault()}
                    onClick={() => {
                      if (editor) {
                        item.run(editor);
                      }
                    }}
                    aria-label={item.label}
                    aria-pressed={active}
                    title={item.title}
                  >
                    <svg viewBox="0 0 24 24" aria-hidden="true">
                      <path
                        d={item.path}
                        fill="none"
                        stroke="currentColor"
                        strokeWidth="1.85"
                        strokeLinecap="round"
                        strokeLinejoin="round"
                      />
                    </svg>
                  </button>
                </span>
              );
            })}

            <button
              type="button"
              className={`ui-rte-tool-btn${isLinkActive ? ' is-active' : ''}`}
              onMouseDown={(event) => event.preventDefault()}
              onClick={toggleLinkBar}
              aria-label="插入或编辑链接"
              aria-pressed={isLinkActive}
              title="链接"
            >
              <svg viewBox="0 0 24 24" aria-hidden="true">
                <path
                  d="M10 13a4.2 4.2 0 0 0 6 0l2.2-2.2a4.2 4.2 0 0 0-6-6L10.8 6M14 11a4.2 4.2 0 0 0-6 0l-2.2 2.2a4.2 4.2 0 0 0 6 6L13.2 18"
                  fill="none"
                  stroke="currentColor"
                  strokeWidth="1.85"
                  strokeLinecap="round"
                  strokeLinejoin="round"
                />
              </svg>
            </button>
          </div>

          {typeof maxLength === 'number' && (
            <span
              className={`ui-rte-counter${isOverLimit ? ' is-over' : isNearLimit ? ' is-near' : ''}`}
              title="按 Markdown 文本长度统计"
            >
              {currentLength}/{maxLength}
            </span>
          )}
        </div>

        {isLinkBarOpen && (
          <div className="ui-rte-link-bar">
            <input
              ref={linkInputRef}
              type="url"
              className="ui-rte-link-input"
              value={linkDraft}
              onChange={(event) => {
                setLinkDraft(event.target.value);
                if (linkError) {
                  setLinkError('');
                }
              }}
              onKeyDown={(event) => {
                if (event.nativeEvent.isComposing) {
                  return;
                }
                if (event.key === 'Enter') {
                  event.preventDefault();
                  applyLink();
                } else if (event.key === 'Escape') {
                  event.preventDefault();
                  closeLinkBar();
                }
              }}
              placeholder="输入链接地址，如 https://example.com"
              aria-label="链接地址"
            />
            <button
              type="button"
              className="ui-rte-link-action is-primary"
              onClick={applyLink}
            >
              确定
            </button>
            {editor?.isActive('link') && (
              <button
                type="button"
                className="ui-rte-link-action is-danger"
                onClick={removeLink}
              >
                移除
              </button>
            )}
            <button
              type="button"
              className="ui-rte-link-action"
              onClick={closeLinkBar}
            >
              取消
            </button>
            {linkError && (
              <span className="ui-rte-link-error" role="alert">
                {linkError}
              </span>
            )}
          </div>
        )}

        <div
          className="ui-rte-body"
          style={{ minHeight }}
          onClick={(event) => {
            if (event.target === event.currentTarget) {
              editor?.commands.focus('end');
            }
          }}
        >
          <EditorContent editor={editor} />
        </div>
      </div>
    );
  },
);

RichTextEditor.displayName = 'RichTextEditor';
