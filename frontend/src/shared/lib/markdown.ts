const SAFE_HREF_PROTOCOL_RE = /^(https?:|mailto:)/i;

/**
 * 校验外链协议是否安全（仅允许 http / https / mailto）。
 */
export function isSafeHref(rawHref: string | undefined | null): boolean {
  if (!rawHref) {
    return false;
  }
  const trimmed = rawHref.trim();
  if (!trimmed) {
    return false;
  }
  return SAFE_HREF_PROTOCOL_RE.test(trimmed);
}

/**
 * 规范化用户输入的链接地址：缺少协议头时自动补全 https://，并校验安全性。
 */
export function normalizeLinkHref(rawHref: string): string | null {
  const trimmed = rawHref.trim();
  if (!trimmed) {
    return null;
  }
  const withProtocol = /^[a-zA-Z][a-zA-Z0-9+.-]*:/.test(trimmed)
    ? trimmed
    : `https://${trimmed}`;
  return isSafeHref(withProtocol) ? withProtocol : null;
}

/**
 * 将轻量 Markdown 文本剥离为纯文本，用于紧凑预览摘要与关键词匹配。
 */
export function stripMarkdown(raw: string): string {
  if (!raw) {
    return '';
  }
  return raw
    .replace(/\r\n?/g, '\n')
    // 链接与图片：[text](url) -> text
    .replace(/!?\[([^\]]*)\]\([^)]*\)/g, '$1')
    // 行内代码：`code` -> code
    .replace(/`([^`]+)`/g, '$1')
    // 粗体 / 斜体 / 删除线 / 高亮
    .replace(/(\*\*|__)(.*?)\1/g, '$2')
    .replace(/~~(.*?)~~/g, '$1')
    .replace(/==([^=\n]+?)==/g, '$1')
    .replace(/(\*|_)(.*?)\1/g, '$2')
    // 行首引用、标题、无序/有序列表标记
    .replace(/^\s{0,3}(?:>\s?)+/gm, '')
    .replace(/^\s{0,3}#{1,6}\s+/gm, '')
    .replace(/^\s*[-*+]\s+/gm, '')
    .replace(/^\s*\d+\.\s+/gm, '')
    // 常见转义反斜杠
    .replace(/\\([\\`*_{}[\]()#+\-.!>~])/g, '$1')
    .replace(/\n{2,}/g, '\n')
    .trim();
}

interface MdastNodeLike {
  type: string;
  value?: string;
  children?: MdastNodeLike[];
  data?: {
    hName?: string;
  };
}

const HIGHLIGHT_RE = /==([^=\n](?:[^=\n]|=(?!=))*?)==/g;

function splitHighlightText(text: string): MdastNodeLike[] | null {
  HIGHLIGHT_RE.lastIndex = 0;
  let match = HIGHLIGHT_RE.exec(text);
  if (!match) {
    return null;
  }

  const nodes: MdastNodeLike[] = [];
  let cursor = 0;
  while (match) {
    const start = match.index;
    const end = start + match[0].length;
    if (start > cursor) {
      nodes.push({ type: 'text', value: text.slice(cursor, start) });
    }
    nodes.push({
      type: 'highlight',
      data: { hName: 'mark' },
      children: [{ type: 'text', value: match[1] }],
    });
    cursor = end;
    match = HIGHLIGHT_RE.exec(text);
  }
  if (cursor < text.length) {
    nodes.push({ type: 'text', value: text.slice(cursor) });
  }
  return nodes;
}

function transformHighlightChildren(node: MdastNodeLike): void {
  if (
    !Array.isArray(node.children) ||
    node.type === 'code' ||
    node.type === 'inlineCode'
  ) {
    return;
  }

  const nextChildren: MdastNodeLike[] = [];
  let mutated = false;

  for (const child of node.children) {
    if (child.type === 'text' && typeof child.value === 'string') {
      const replacement = splitHighlightText(child.value);
      if (replacement) {
        nextChildren.push(...replacement);
        mutated = true;
        continue;
      }
    } else {
      transformHighlightChildren(child);
    }
    nextChildren.push(child);
  }

  if (mutated) {
    node.children = nextChildren;
  }
}

/**
 * 轻量 remark 插件：将 ==高亮文案== 解析为 <mark> 节点（跳过代码块与行内代码）。
 */
export function remarkHighlight() {
  return (tree: MdastNodeLike) => {
    transformHighlightChildren(tree);
  };
}
