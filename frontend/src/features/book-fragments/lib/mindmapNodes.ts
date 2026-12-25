import type { MindElixirData, NodeObj } from 'mind-elixir';
import type { BookFolder, FolderHeading } from '@/entities/bookshelf';

export interface FlatMindmapNode {
  id: string;
  topic: string;
  depth: number;
  path: string[];
}

export function flattenMindmapNodes(
  mindmap?: MindElixirData,
): FlatMindmapNode[] {
  const root = mindmap?.nodeData;
  if (!root) {
    return [];
  }
  const result: FlatMindmapNode[] = [];
  const walk = (node: NodeObj, depth: number, ancestors: string[]) => {
    const topic = node.topic || '未命名节点';
    const nextPath = depth === 0 ? [] : [...ancestors, topic];
    result.push({
      id: node.id,
      topic,
      depth,
      path: nextPath,
    });
    if (Array.isArray(node.children)) {
      for (const child of node.children) {
        walk(child, depth + 1, nextPath);
      }
    }
  };
  walk(root, 0, []);
  return result;
}

export interface HeadingOption {
  id: string;
  label: string;
}

export function buildHeadingOptions(folder?: BookFolder): HeadingOption[] {
  if (!folder) {
    return [];
  }
  const headings = folder.headings;
  const h1List = headings.filter((h) => h.level === 1);
  const options: HeadingOption[] = [];
  h1List.forEach((h1, h1Index) => {
    options.push({
      id: h1.id,
      label: `${h1Index + 1}. ${h1.title}`,
    });
    headings
      .filter((h) => h.level === 2 && h.parentId === h1.id)
      .forEach((h2, h2Index) => {
        options.push({
          id: h2.id,
          label: `　${h1Index + 1}.${h2Index + 1} ${h2.title}`,
        });
      });
  });
  return options;
}

export function getHeadingTitle(
  headings: readonly FolderHeading[],
  headingId: string,
): string {
  if (!headingId) {
    return '';
  }
  return headings.find((h) => h.id === headingId)?.title ?? '';
}
