import React, { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { useSearchParams } from 'react-router-dom';
import MindElixir, {
  DARK_THEME,
  type MindElixirData,
  type NodeObj,
  type Theme,
} from 'mind-elixir';
import { zh_CN } from 'mind-elixir/i18n';
import 'mind-elixir/style.css';
import { CloseIcon, HelpCircleIcon, toast } from '@/shared/ui';
import {
  updateBookMindmap,
  type ShelfBook,
} from '@/entities/bookshelf';
import {
  AddChildNodeIcon,
  AddSiblingNodeIcon,
  AttachNoteIcon,
  MindmapLayoutIcon,
  NodeStyleIcon,
} from './MindmapIcons';
import { MindmapNodeNotesPanel } from './MindmapNodeNotesPanel';
import './BookMindmapCanvas.css';

export interface BookMindmapCanvasProps {
  book: ShelfBook;
}

type LayoutDirection = typeof MindElixir.RIGHT | typeof MindElixir.SIDE;
type SidePanelType = 'style' | 'notes' | null;

interface SelectedNodeSnapshot {
  id: string;
  topic: string;
  background?: string;
  color?: string;
  fontWeight?: string;
  fontSize?: string;
  textDecoration?: string;
  branchColor?: string;
  tags: string[];
}

const NODE_BG_SWATCHES: readonly { label: string; value: string }[] = [
  { label: '冰海蓝', value: 'rgba(14, 116, 144, 0.42)' },
  { label: '暖琥珀', value: 'rgba(180, 83, 9, 0.42)' },
  { label: '柔翠绿', value: 'rgba(6, 95, 70, 0.48)' },
  { label: '柔靛紫', value: 'rgba(67, 56, 202, 0.42)' },
  { label: '柔玫粉', value: 'rgba(159, 18, 57, 0.42)' },
  { label: '深石板', value: 'rgba(51, 65, 85, 0.72)' },
];

const ACCENT_COLOR_SWATCHES: readonly { label: string; value: string }[] = [
  { label: '冰海蓝', value: '#7dd3fc' },
  { label: '暖琥珀', value: '#fcd34d' },
  { label: '柔翠绿', value: '#6ee7b7' },
  { label: '柔靛紫', value: '#a5b4fc' },
  { label: '柔玫粉', value: '#fda4af' },
  { label: '清青蓝', value: '#67e8f9' },
];

const NODE_TEXT_SWATCHES: readonly { label: string; value: string }[] = [
  { label: '柔白', value: '#f8fafc' },
  ...ACCENT_COLOR_SWATCHES.slice(0, 5),
];

const NODE_FONT_SIZES: readonly { label: string; value: string }[] = [
  { label: '小', value: '12px' },
  { label: '中', value: '14px' },
  { label: '大', value: '17px' },
];

const WASTELAND_MINDMAP_THEME: Theme = {
  ...DARK_THEME,
  name: 'wasteland-study',
  type: 'dark',
  palette: ACCENT_COLOR_SWATCHES.map((item) => item.value),
  cssVar: {
    ...DARK_THEME.cssVar,
    '--main-gap-x': '44px',
    '--main-gap-y': '12px',
    '--node-gap-x': '24px',
    '--node-gap-y': '6px',
    '--topic-padding': '4px 8px',
    '--map-padding': '64px',
    '--bgcolor': 'transparent',
    '--color': 'var(--text-on-glass-secondary)',
    '--main-color': 'var(--text-on-glass)',
    '--main-bgcolor': 'var(--mindmap-node-bg)',
    '--main-bgcolor-transparent': 'var(--glass-panel-bg)',
    '--main-border': '1px solid var(--glass-subtle-border)',
    '--root-color': 'var(--text-on-glass)',
    '--root-bgcolor': 'var(--mindmap-root-bg)',
    '--root-border-color': 'var(--tag-amber-border-strong)',
    '--root-radius': 'var(--radius-md)',
    '--main-radius': 'var(--radius-sm)',
    '--selected': 'var(--accent-dot)',
    '--accent-color': 'var(--accent-dot)',
    '--panel-color': 'var(--text-on-glass-secondary)',
    '--panel-bgcolor': 'var(--mindmap-panel-bg)',
    '--panel-border-color': 'var(--glass-subtle-border)',
  },
};

function cloneMindmapData(data: MindElixirData): MindElixirData {
  const cloned = JSON.parse(JSON.stringify(data)) as MindElixirData;
  delete cloned.theme;
  return cloned;
}

function readNodeSnapshot(node: NodeObj): SelectedNodeSnapshot {
  const tags = (node.tags ?? [])
    .map((tag) => (typeof tag === 'string' ? tag : tag.text))
    .filter((text) => text.trim().length > 0);
  return {
    id: node.id,
    topic: node.topic,
    background: node.style?.background,
    color: node.style?.color,
    fontWeight: node.style?.fontWeight,
    fontSize: node.style?.fontSize,
    textDecoration: node.style?.textDecoration,
    branchColor: node.branchColor,
    tags,
  };
}

function createInitialMindmapData(book: ShelfBook): MindElixirData {
  if (book.mindmap) {
    return cloneMindmapData(book.mindmap);
  }
  const fresh = MindElixir.new(book.title);
  delete fresh.theme;
  fresh.direction = MindElixir.RIGHT;
  return fresh;
}

export const BookMindmapCanvas: React.FC<BookMindmapCanvasProps> = ({
  book,
}) => {
  const [searchParams] = useSearchParams();
  const focusNodeId = searchParams.get('node');
  const focusNodeIdRef = useRef<string | null>(focusNodeId);
  focusNodeIdRef.current = focusNodeId;
  const containerRef = useRef<HTMLDivElement>(null);
  const instanceRef = useRef<MindElixir | null>(null);
  const saveTimerRef = useRef<number | null>(null);
  const bookRef = useRef<ShelfBook>(book);
  bookRef.current = book;

  const nodeNoteCountMap = useMemo(() => {
    const map = new Map<string, number>();
    for (const note of book.notes) {
      for (const nodeId of note.mindmapNodeIds) {
        map.set(nodeId, (map.get(nodeId) ?? 0) + 1);
      }
    }
    return map;
  }, [book.notes]);

  const nodeNoteCountMapRef = useRef(nodeNoteCountMap);
  nodeNoteCountMapRef.current = nodeNoteCountMap;

  const [scalePercent, setScalePercent] = useState(100);
  const [direction, setDirection] = useState<LayoutDirection>(
    book.mindmap?.direction === MindElixir.SIDE
      ? MindElixir.SIDE
      : MindElixir.RIGHT,
  );
  const [saveState, setSaveState] = useState<'saved' | 'saving'>('saved');
  const [selectedNode, setSelectedNode] =
    useState<SelectedNodeSnapshot | null>(null);
  const [activePanel, setActivePanel] = useState<SidePanelType>(null);
  const [tagDraft, setTagDraft] = useState('');

  const syncNoteBadges = useCallback((me: MindElixir) => {
    const container = containerRef.current;
    if (!container) {
      return;
    }
    const counts = nodeNoteCountMapRef.current;
    container
      .querySelectorAll<HTMLButtonElement>('.book-mindmap-note-badge')
      .forEach((badge) => {
        const nodeId = badge.dataset.noteBadgeNode ?? '';
        const count = counts.get(nodeId) ?? 0;
        if (count <= 0) {
          badge.remove();
        }
      });

    counts.forEach((count, nodeId) => {
      if (count <= 0) {
        return;
      }
      let targetEle: HTMLElement | null = null;
      try {
        targetEle = me.findEle(nodeId);
      } catch {
        targetEle = null;
      }
      if (!targetEle) {
        return;
      }
      let badge = targetEle.querySelector<HTMLButtonElement>(
        ':scope > .book-mindmap-note-badge',
      );
      if (!badge) {
        badge = document.createElement('button');
        badge.type = 'button';
        badge.className = 'book-mindmap-note-badge';
        badge.dataset.noteBadgeNode = nodeId;
        const textEle = targetEle.querySelector(':scope > .text');
        if (textEle) {
          textEle.insertAdjacentElement('afterend', badge);
        } else {
          targetEle.appendChild(badge);
        }
      }
      badge.textContent = String(count);
      badge.title = `已挂载 ${count} 条碎片，点击查看`;
      badge.setAttribute('aria-label', `已挂载 ${count} 条碎片，点击查看`);
    });
  }, []);

  useEffect(() => {
    const el = containerRef.current;
    if (!el) {
      return;
    }

    const initialData = createInitialMindmapData(bookRef.current);
    const initialDir: LayoutDirection =
      initialData.direction === MindElixir.SIDE
        ? MindElixir.SIDE
        : MindElixir.RIGHT;
    setDirection(initialDir);
    setScalePercent(100);
    setSaveState('saved');
    setSelectedNode(null);
    setActivePanel(null);
    setTagDraft('');

    const me = new MindElixir({
      el,
      direction: initialDir,
      alignment: 'nodes',
      editable: true,
      contextMenu: {
        locale: zh_CN,
        focus: true,
        link: true,
      },
      toolBar: false,
      keypress: true,
      allowUndo: true,
      newTopicName: '新节点',
      theme: WASTELAND_MINDMAP_THEME,
      scaleMin: 0.4,
      scaleMax: 2.0,
    });

    instanceRef.current = me;

    const syncSelection = () => {
      const current = me.currentNode?.nodeObj ?? null;
      setSelectedNode(current ? readNodeSnapshot(current) : null);
    };

    const flushSave = () => {
      if (saveTimerRef.current !== null) {
        window.clearTimeout(saveTimerRef.current);
        saveTimerRef.current = null;
      }
      try {
        const snapshot = cloneMindmapData(me.getData());
        updateBookMindmap(bookRef.current.id, snapshot);
        setSaveState('saved');
      } catch {
        // 忽略销毁阶段读取异常
      }
    };

    const scheduleSave = () => {
      setSaveState('saving');
      if (saveTimerRef.current !== null) {
        window.clearTimeout(saveTimerRef.current);
      }
      saveTimerRef.current = window.setTimeout(flushSave, 300);
    };

    const handleOperation = () => {
      syncSelection();
      scheduleSave();
      window.requestAnimationFrame(() => syncNoteBadges(me));
    };

    const handleDirectionChange = (nextDir: number) => {
      setDirection(
        nextDir === MindElixir.SIDE ? MindElixir.SIDE : MindElixir.RIGHT,
      );
      scheduleSave();
      window.requestAnimationFrame(() => syncNoteBadges(me));
    };

    const handleScale = (nextScale: number) => {
      setScalePercent(Math.round(nextScale * 100));
    };

    const handleSelectNodes = (nodes: NodeObj[]) => {
      const first = nodes[0] ?? null;
      setSelectedNode(first ? readNodeSnapshot(first) : null);
    };

    const handleUnselectNodes = () => {
      syncSelection();
    };

    void me.init(initialData).then(() => {
      me.toCenter();
      syncNoteBadges(me);
      const initialFocusId = focusNodeIdRef.current;
      if (initialFocusId) {
        try {
          const targetEle = me.findEle(initialFocusId);
          me.selectNode(targetEle);
          setSelectedNode(readNodeSnapshot(targetEle.nodeObj));
          setActivePanel('notes');
        } catch {
          // 目标节点不存在时忽略
        }
      }
    });

    me.bus.addListener('operation', handleOperation);
    me.bus.addListener('changeDirection', handleDirectionChange);
    me.bus.addListener('scale', handleScale);
    me.bus.addListener('selectNodes', handleSelectNodes);
    me.bus.addListener('unselectNodes', handleUnselectNodes);

    return () => {
      me.bus.removeListener('operation', handleOperation);
      me.bus.removeListener('changeDirection', handleDirectionChange);
      me.bus.removeListener('scale', handleScale);
      me.bus.removeListener('selectNodes', handleSelectNodes);
      me.bus.removeListener('unselectNodes', handleUnselectNodes);
      if (saveTimerRef.current !== null) {
        flushSave();
      }
      me.destroy();
      if (instanceRef.current === me) {
        instanceRef.current = null;
      }
    };
  }, [book.id, syncNoteBadges]);

  useEffect(() => {
    const me = instanceRef.current;
    if (!me || !focusNodeId) {
      return;
    }
    try {
      const targetEle = me.findEle(focusNodeId);
      me.selectNode(targetEle);
      setSelectedNode(readNodeSnapshot(targetEle.nodeObj));
      setActivePanel('notes');
    } catch {
      // 目标节点不存在时忽略
    }
  }, [focusNodeId]);

  useEffect(() => {
    const me = instanceRef.current;
    if (!me) {
      return;
    }
    syncNoteBadges(me);
  }, [nodeNoteCountMap, syncNoteBadges]);

  const ensureSelectedNode = (me: MindElixir) => {
    if (me.currentNode) {
      return me.currentNode;
    }
    const rootEle = me.findEle(me.nodeData.id);
    me.selectNode(rootEle);
    setSelectedNode(readNodeSnapshot(rootEle.nodeObj));
    return rootEle;
  };

  const applyNodePatch = (patch: Partial<NodeObj>) => {
    const me = instanceRef.current;
    if (!me) {
      return;
    }
    const target = me.currentNode;
    if (!target) {
      toast.info('请先选中一个节点');
      return;
    }
    void me.reshapeNode(target, patch).then(() => {
      setSelectedNode(readNodeSnapshot(target.nodeObj));
    });
  };

  const applyStylePatch = (
    stylePatch: Partial<NonNullable<NodeObj['style']>>,
  ) => {
    const me = instanceRef.current;
    if (!me || !me.currentNode) {
      toast.info('请先选中一个节点');
      return;
    }
    const nextStyle: NonNullable<NodeObj['style']> = {
      ...(me.currentNode.nodeObj.style ?? {}),
      ...stylePatch,
    };
    (Object.keys(nextStyle) as Array<keyof typeof nextStyle>).forEach((key) => {
      if (nextStyle[key] === undefined || nextStyle[key] === '') {
        delete nextStyle[key];
      }
    });
    applyNodePatch({ style: nextStyle });
  };

  const handleTogglePanel = (panel: Exclude<SidePanelType, null>) => {
    const me = instanceRef.current;
    if (!me) {
      return;
    }
    if (activePanel !== panel && !me.currentNode) {
      ensureSelectedNode(me);
    }
    setActivePanel((prev) => (prev === panel ? null : panel));
  };

  const handleCanvasClick = (event: React.MouseEvent<HTMLDivElement>) => {
    const badge = (event.target as HTMLElement).closest<HTMLButtonElement>(
      '.book-mindmap-note-badge',
    );
    if (!badge) {
      return;
    }
    event.stopPropagation();
    const nodeId = badge.dataset.noteBadgeNode;
    const me = instanceRef.current;
    if (!nodeId || !me) {
      return;
    }
    try {
      const targetEle = me.findEle(nodeId);
      me.selectNode(targetEle);
      setSelectedNode(readNodeSnapshot(targetEle.nodeObj));
      setActivePanel('notes');
    } catch {
      // 忽略无效节点点击
    }
  };

  const handleAddTag = (event: React.FormEvent) => {
    event.preventDefault();
    const text = tagDraft.trim();
    if (!text || !selectedNode) {
      return;
    }
    if (selectedNode.tags.includes(text)) {
      setTagDraft('');
      return;
    }
    applyNodePatch({ tags: [...selectedNode.tags, text] });
    setTagDraft('');
  };

  const handleRemoveTag = (tagText: string) => {
    if (!selectedNode) {
      return;
    }
    applyNodePatch({
      tags: selectedNode.tags.filter((item) => item !== tagText),
    });
  };

  const handleResetNodeStyle = () => {
    applyNodePatch({
      style: {},
      branchColor: undefined,
    });
  };

  const handleAddChild = () => {
    const me = instanceRef.current;
    if (!me) {
      return;
    }
    const target = ensureSelectedNode(me);
    void me.addChild(target);
  };

  const handleAddSibling = () => {
    const me = instanceRef.current;
    if (!me) {
      return;
    }
    if (!me.currentNode || me.currentNode.nodeObj.id === me.nodeData.id) {
      toast.info('请先选中一个非根节点再添加同级节点');
      return;
    }
    void me.insertSibling('after', me.currentNode);
  };

  const handleToggleLayout = () => {
    const me = instanceRef.current;
    if (!me) {
      return;
    }
    if (direction === MindElixir.RIGHT) {
      me.initSide();
      setDirection(MindElixir.SIDE);
    } else {
      me.initRight();
      setDirection(MindElixir.RIGHT);
    }
    me.toCenter();
    updateBookMindmap(book.id, cloneMindmapData(me.getData()));
    setSaveState('saved');
  };

  const handleZoom = (delta: number) => {
    const me = instanceRef.current;
    if (!me) {
      return;
    }
    const next = Math.min(
      2.0,
      Math.max(0.4, Number((me.scaleVal + delta).toFixed(2))),
    );
    me.scale(next);
    setScalePercent(Math.round(next * 100));
  };

  const handleCenter = () => {
    const me = instanceRef.current;
    if (!me) {
      return;
    }
    me.scale(1);
    me.toCenter();
    setScalePercent(100);
  };

  const isBold = selectedNode?.fontWeight === 'bold';
  const isStrike = selectedNode?.textDecoration === 'line-through';
  const selectedNodeNoteCount = selectedNode
    ? (nodeNoteCountMap.get(selectedNode.id) ?? 0)
    : 0;
  const stylePanelOpen = activePanel === 'style';
  const notesPanelOpen = activePanel === 'notes';

  return (
    <div className="book-mindmap-stage">
      <div className="book-mindmap-top-bar">
        <div
          className="book-mindmap-dock"
          role="toolbar"
          aria-label="思维导图编辑操作"
        >
          <button
            type="button"
            className="book-mindmap-dock-btn book-mindmap-dock-icon-btn is-accent"
            onClick={handleAddChild}
            aria-label="添加子节点"
            title="添加子节点 (Tab)"
          >
            <AddChildNodeIcon className="book-mindmap-toolbar-icon" />
          </button>

          <button
            type="button"
            className="book-mindmap-dock-btn book-mindmap-dock-icon-btn"
            onClick={handleAddSibling}
            aria-label="添加同级节点"
            title="添加同级节点 (Enter)"
          >
            <AddSiblingNodeIcon className="book-mindmap-toolbar-icon" />
          </button>

          <span className="book-mindmap-dock-sep" aria-hidden="true" />

          <button
            type="button"
            className="book-mindmap-dock-btn book-mindmap-dock-icon-btn"
            onClick={handleToggleLayout}
            aria-label={
              direction === MindElixir.RIGHT
                ? '当前右侧逻辑图，点击切换为左右分布'
                : '当前左右分布，点击切换为右侧逻辑图'
            }
            title={
              direction === MindElixir.RIGHT
                ? '布局：右侧逻辑图（点击切换左右分布）'
                : '布局：左右分布（点击切换右侧逻辑图）'
            }
          >
            <MindmapLayoutIcon
              className="book-mindmap-toolbar-icon"
              isSide={direction === MindElixir.SIDE}
            />
          </button>

          <span className="book-mindmap-dock-sep" aria-hidden="true" />

          <button
            type="button"
            className={`book-mindmap-dock-btn book-mindmap-dock-icon-btn${stylePanelOpen ? ' is-accent' : ''}`}
            onClick={() => handleTogglePanel('style')}
            aria-expanded={stylePanelOpen}
            aria-label="节点样式"
            title="节点样式（颜色、字体与标签）"
          >
            <NodeStyleIcon className="book-mindmap-toolbar-icon" />
          </button>

          <button
            type="button"
            className={`book-mindmap-dock-btn book-mindmap-dock-icon-btn${selectedNodeNoteCount > 0 ? ' has-count' : ''}${notesPanelOpen ? ' is-accent' : ''}`}
            onClick={() => handleTogglePanel('notes')}
            aria-expanded={notesPanelOpen}
            aria-label={
              selectedNodeNoteCount > 0
                ? `挂载碎片（已挂载 ${selectedNodeNoteCount} 条）`
                : '挂载碎片'
            }
            title={
              selectedNodeNoteCount > 0
                ? `挂载碎片（已挂载 ${selectedNodeNoteCount} 条）`
                : '挂载碎片笔记'
            }
          >
            <AttachNoteIcon className="book-mindmap-toolbar-icon" />
            {selectedNodeNoteCount > 0 && (
              <span className="book-mindmap-dock-count">
                {selectedNodeNoteCount}
              </span>
            )}
          </button>
        </div>

        <div className="book-mindmap-dock book-mindmap-status-dock">
          <span className="book-mindmap-save-status">
            {saveState === 'saving' ? '保存中...' : '已保存'}
          </span>
        </div>
      </div>

      {stylePanelOpen && (
        <aside
          className="book-mindmap-style-panel"
          aria-label="节点样式设置"
        >
          <div className="book-mindmap-style-head">
            <span className="book-mindmap-style-title">
              {selectedNode ? `节点样式 · ${selectedNode.topic}` : '节点样式'}
            </span>
            <button
              type="button"
              className="book-mindmap-style-close"
              onClick={() => setActivePanel(null)}
              aria-label="关闭节点样式面板"
            >
              <CloseIcon className="book-mindmap-inline-icon" />
            </button>
          </div>

          {!selectedNode ? (
            <p className="book-mindmap-style-empty">
              请在画布中点击选中一个节点以调整样式。
            </p>
          ) : (
            <div className="book-mindmap-style-body">
              <div className="book-mindmap-style-group">
                <span className="book-mindmap-style-label">背景色</span>
                <div className="book-mindmap-swatch-row">
                  <button
                    type="button"
                    className={`book-mindmap-swatch is-clear${!selectedNode.background ? ' is-active' : ''}`}
                    onClick={() => applyStylePatch({ background: undefined })}
                    title="默认背景"
                    aria-label="默认背景"
                  />
                  {NODE_BG_SWATCHES.map((swatch) => (
                    <button
                      key={swatch.value}
                      type="button"
                      className={`book-mindmap-swatch${selectedNode.background === swatch.value ? ' is-active' : ''}`}
                      style={{ backgroundColor: swatch.value }}
                      onClick={() =>
                        applyStylePatch({ background: swatch.value })
                      }
                      title={swatch.label}
                      aria-label={`背景色 ${swatch.label}`}
                    />
                  ))}
                </div>
              </div>

              <div className="book-mindmap-style-group">
                <span className="book-mindmap-style-label">文字色</span>
                <div className="book-mindmap-swatch-row">
                  <button
                    type="button"
                    className={`book-mindmap-swatch is-clear${!selectedNode.color ? ' is-active' : ''}`}
                    onClick={() => applyStylePatch({ color: undefined })}
                    title="默认文字色"
                    aria-label="默认文字色"
                  />
                  {NODE_TEXT_SWATCHES.map((swatch) => (
                    <button
                      key={swatch.value}
                      type="button"
                      className={`book-mindmap-swatch${selectedNode.color === swatch.value ? ' is-active' : ''}`}
                      style={{ backgroundColor: swatch.value }}
                      onClick={() => applyStylePatch({ color: swatch.value })}
                      title={swatch.label}
                      aria-label={`文字色 ${swatch.label}`}
                    />
                  ))}
                </div>
              </div>

              <div className="book-mindmap-style-group">
                <span className="book-mindmap-style-label">分支线色</span>
                <div className="book-mindmap-swatch-row">
                  <button
                    type="button"
                    className={`book-mindmap-swatch is-clear${!selectedNode.branchColor ? ' is-active' : ''}`}
                    onClick={() => applyNodePatch({ branchColor: undefined })}
                    title="默认分支色"
                    aria-label="默认分支色"
                  />
                  {ACCENT_COLOR_SWATCHES.map((swatch) => (
                    <button
                      key={swatch.value}
                      type="button"
                      className={`book-mindmap-swatch${selectedNode.branchColor === swatch.value ? ' is-active' : ''}`}
                      style={{ backgroundColor: swatch.value }}
                      onClick={() =>
                        applyNodePatch({ branchColor: swatch.value })
                      }
                      title={swatch.label}
                      aria-label={`分支线色 ${swatch.label}`}
                    />
                  ))}
                </div>
              </div>

              <div className="book-mindmap-style-group">
                <span className="book-mindmap-style-label">文字格式</span>
                <div className="book-mindmap-format-row">
                  <button
                    type="button"
                    className={`book-mindmap-format-btn${isBold ? ' is-active' : ''}`}
                    aria-pressed={isBold}
                    onClick={() =>
                      applyStylePatch({
                        fontWeight: isBold ? undefined : 'bold',
                      })
                    }
                    title="加粗"
                  >
                    <strong>B</strong>
                  </button>
                  <button
                    type="button"
                    className={`book-mindmap-format-btn${isStrike ? ' is-active' : ''}`}
                    aria-pressed={isStrike}
                    onClick={() =>
                      applyStylePatch({
                        textDecoration: isStrike ? undefined : 'line-through',
                      })
                    }
                    title="删除线"
                  >
                    <span className="is-strike">S</span>
                  </button>
                  <span className="book-mindmap-dock-sep" aria-hidden="true" />
                  {NODE_FONT_SIZES.map((item) => {
                    const active = selectedNode.fontSize === item.value;
                    return (
                      <button
                        key={item.value}
                        type="button"
                        className={`book-mindmap-format-btn${active ? ' is-active' : ''}`}
                        aria-pressed={active}
                        onClick={() =>
                          applyStylePatch({
                            fontSize: active ? undefined : item.value,
                          })
                        }
                      >
                        {item.label}
                      </button>
                    );
                  })}
                </div>
              </div>

              <div className="book-mindmap-style-group">
                <span className="book-mindmap-style-label">节点标签</span>
                <form
                  className="book-mindmap-tag-form"
                  onSubmit={handleAddTag}
                >
                  <input
                    type="text"
                    className="book-mindmap-tag-input"
                    value={tagDraft}
                    onChange={(event) => setTagDraft(event.target.value)}
                    onKeyDown={(event) => {
                      if (event.nativeEvent.isComposing) {
                        return;
                      }
                      if (event.key === 'Escape') {
                        event.preventDefault();
                        setTagDraft('');
                      }
                    }}
                    maxLength={16}
                    placeholder="输入标签，回车添加..."
                    aria-label="添加节点标签"
                  />
                </form>
                {selectedNode.tags.length > 0 && (
                  <div className="book-mindmap-tag-list">
                    {selectedNode.tags.map((tag) => (
                      <button
                        key={tag}
                        type="button"
                        className="book-mindmap-tag-chip"
                        onClick={() => handleRemoveTag(tag)}
                        title="点击移除该标签"
                      >
                        <span>{tag}</span>
                        <CloseIcon className="book-mindmap-inline-icon" />
                      </button>
                    ))}
                  </div>
                )}
              </div>

              <button
                type="button"
                className="book-mindmap-style-reset"
                onClick={handleResetNodeStyle}
              >
                恢复默认样式
              </button>
            </div>
          )}
        </aside>
      )}

      {notesPanelOpen && (
        <MindmapNodeNotesPanel
          book={book}
          selectedNode={selectedNode}
          onClose={() => setActivePanel(null)}
        />
      )}

      <div
        ref={containerRef}
        className="book-mindmap-canvas"
        aria-label={`${book.title} 全局思维导图画布`}
        onClick={handleCanvasClick}
      />

      <div className="book-mindmap-bottom-bar">
        <div className="book-mindmap-help-wrap">
          <button
            type="button"
            className="book-mindmap-dock book-mindmap-help-btn"
            aria-label="查看思维导图快捷键"
          >
            <HelpCircleIcon className="book-mindmap-help-icon" />
          </button>
          <div className="book-mindmap-help-popover" role="tooltip">
            <div className="book-mindmap-help-row">
              <span>编辑节点</span>
              <kbd>双击</kbd>
            </div>
            <div className="book-mindmap-help-row">
              <span>插入子节点</span>
              <kbd>Tab</kbd>
            </div>
            <div className="book-mindmap-help-row">
              <span>插入同级节点</span>
              <kbd>Enter</kbd>
            </div>
            <div className="book-mindmap-help-row">
              <span>撤销 / 重做</span>
              <kbd>Cmd/Ctrl + Z</kbd>
            </div>
            <div className="book-mindmap-help-row">
              <span>更多操作</span>
              <kbd>右键节点</kbd>
            </div>
          </div>
        </div>

        <div
          className="book-mindmap-dock"
          role="group"
          aria-label="画布缩放与居中"
        >
          <button
            type="button"
            className="book-mindmap-zoom-btn"
            onClick={() => handleZoom(-0.15)}
            aria-label="缩小画布"
            title="缩小"
          >
            -
          </button>
          <span className="book-mindmap-zoom-label">{scalePercent}%</span>
          <button
            type="button"
            className="book-mindmap-zoom-btn"
            onClick={() => handleZoom(0.15)}
            aria-label="放大画布"
            title="放大"
          >
            +
          </button>
          <span className="book-mindmap-dock-sep" aria-hidden="true" />
          <button
            type="button"
            className="book-mindmap-dock-btn"
            onClick={handleCenter}
            title="恢复 100% 并居中画布"
          >
            居中
          </button>
        </div>
      </div>
    </div>
  );
};
