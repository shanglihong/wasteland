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
    // 粗体 / 斜体 / 删除线 / 高亮 / 下划线
    .replace(/(\*\*|__)(.*?)\1/g, '$2')
    .replace(/~~(.*?)~~/g, '$1')
    .replace(/==([\s\S]+?)==/g, '$1')
    .replace(/\+\+([\s\S]+?)\+\+/g, '$1')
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

type DelimitedToken =
  | { kind: 'marker' }
  | { kind: 'node'; node: MdastNodeLike };

function tokenizeDelimitedChildren(
  children: MdastNodeLike[],
  marker: string,
): DelimitedToken[] {
  const tokens: DelimitedToken[] = [];
  for (const child of children) {
    if (child.type === 'text' && typeof child.value === 'string') {
      const parts = child.value.split(marker);
      for (let i = 0; i < parts.length; i += 1) {
        if (parts[i]) {
          tokens.push({ kind: 'node', node: { type: 'text', value: parts[i] } });
        }
        if (i < parts.length - 1) {
          tokens.push({ kind: 'marker' });
        }
      }
    } else {
      tokens.push({ kind: 'node', node: child });
    }
  }
  return tokens;
}

function transformDelimitedChildren(
  node: MdastNodeLike,
  marker: string,
  nodeType: string,
  tagName: string,
): void {
  if (
    !Array.isArray(node.children) ||
    node.type === 'code' ||
    node.type === 'inlineCode' ||
    node.type === nodeType
  ) {
    return;
  }

  for (const child of node.children) {
    transformDelimitedChildren(child, marker, nodeType, tagName);
  }

  const hasMarker = node.children.some(
    (child) =>
      child.type === 'text' &&
      typeof child.value === 'string' &&
      child.value.includes(marker),
  );
  if (!hasMarker) {
    return;
  }

  const tokens = tokenizeDelimitedChildren(node.children, marker);
  const nextChildren: MdastNodeLike[] = [];
  let i = 0;

  while (i < tokens.length) {
    const token = tokens[i];
    if (token.kind === 'node') {
      nextChildren.push(token.node);
      i += 1;
      continue;
    }

    let closeIndex = -1;
    for (let j = i + 1; j < tokens.length; j += 1) {
      if (tokens[j].kind === 'marker') {
        closeIndex = j;
        break;
      }
    }

    if (closeIndex === -1 || closeIndex === i + 1) {
      nextChildren.push({ type: 'text', value: marker });
      i += 1;
      continue;
    }

    const innerNodes: MdastNodeLike[] = [];
    for (let k = i + 1; k < closeIndex; k += 1) {
      const inner = tokens[k];
      if (inner.kind === 'node') {
        innerNodes.push(inner.node);
      }
    }

    nextChildren.push({
      type: nodeType,
      data: { hName: tagName },
      children: innerNodes,
    });
    i = closeIndex + 1;
  }

  node.children = nextChildren;
}

/**
 * 轻量 remark 插件：将 ==高亮文案== 解析为 <mark> 节点（支持跨行内格式嵌套，跳过代码块与行内代码）。
 */
export function remarkHighlight() {
  return (tree: MdastNodeLike) => {
    transformDelimitedChildren(tree, '==', 'highlight', 'mark');
  };
}

/**
 * 轻量 remark 插件：将 ++下划线文案++ 解析为 <u> 节点（支持跨行内格式嵌套，跳过代码块与行内代码）。
 */
export function remarkUnderline() {
  return (tree: MdastNodeLike) => {
    transformDelimitedChildren(tree, '++', 'underline', 'u');
  };
}
