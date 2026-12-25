import { useSyncExternalStore } from 'react';
import type {
  AddShelfBookInput,
  BookCoverTone,
  BookStatus,
  BookshelfSnapshot,
  ShelfBook,
  ShelfTag,
  ShelfTagTone,
  WeReadCatalogBook,
} from './types';

const STORAGE_KEY = 'wasteland.bookshelf.v1';

const VALID_TONES: readonly BookCoverTone[] = [
  'ocean',
  'slate',
  'indigo',
  'amber',
  'teal',
];

export const SHELF_TAG_TONES: readonly ShelfTagTone[] = [
  'ocean',
  'amber',
  'indigo',
  'emerald',
  'rose',
  'cyan',
];

export const WEREAD_CATALOG_BOOKS: readonly WeReadCatalogBook[] = [
  {
    wereadBookId: '40055543',
    title: '置身事内：中国政府与经济发展',
    author: '兰小欢',
    cover:
      'https://cdn.weread.qq.com/weread/cover/52/YueWen_40055543/t6_YueWen_40055543.jpg',
    coverTone: 'ocean',
    genre: '经济学',
    progress: 68,
    wereadUrl:
      'https://weread.qq.com/web/search/books?keyword=%E7%BD%AE%E8%BA%AB%E4%BA%8B%E5%86%85',
  },
  {
    wereadBookId: '3300143092',
    title: '思考，快与慢',
    author: '[美] 丹尼尔·卡尼曼',
    cover:
      'https://cdn.weread.qq.com/weread/cover/33/cpplatform_wr55yrqcgu1th4myjwezqj/t6_cpplatform_wr55yrqcgu1th4myjwezqj1745822239.jpg',
    coverTone: 'indigo',
    genre: '心理学',
    progress: 34,
    wereadUrl:
      'https://weread.qq.com/web/search/books?keyword=%E6%80%9D%E8%80%83%E5%BF%AB%E4%B8%8E%E6%85%A2',
  },
  {
    wereadBookId: '3300081407',
    title: '系统之美：决策者的系统思考',
    author: '[美] 德内拉·梅多斯',
    cover:
      'https://cdn.weread.qq.com/weread/cover/43/cpplatform_4ssdshesskpsd8jw6hleyw/t6_cpplatform_4ssdshesskpsd8jw6hleyw1702455686.jpg',
    coverTone: 'teal',
    genre: '方法论',
    progress: 19,
    wereadUrl:
      'https://weread.qq.com/web/search/books?keyword=%E7%B3%BB%E7%BB%9F%E4%B9%8B%E7%BE%8E',
  },
  {
    wereadBookId: '44026191',
    title: '纳瓦尔宝典',
    author: '[美] 埃里克·乔根森',
    cover:
      'https://cdn.weread.qq.com/weread/cover/89/YueWen_44026191/t6_YueWen_44026191.jpg',
    coverTone: 'amber',
    genre: '个人成长',
    progress: 100,
    wereadUrl:
      'https://weread.qq.com/web/search/books?keyword=%E7%BA%B3%E7%93%A6%E5%B0%94%E5%AE%9D%E5%85%B8',
  },
  {
    wereadBookId: '909893',
    title: '深度工作：如何有效使用每一点脑力',
    author: '[美] 卡尔·纽波特',
    cover:
      'https://cdn.weread.qq.com/weread/cover/16/yuewen_909893/t6_yuewen_9098931775031546.jpg',
    coverTone: 'slate',
    genre: '效率管理',
    progress: 12,
    wereadUrl:
      'https://weread.qq.com/web/search/books?keyword=%E6%B7%B1%E5%BA%A6%E5%B7%A5%E4%BD%9C',
  },
  {
    wereadBookId: '3300187091',
    title: '贫穷的本质：我们为什么摆脱不了贫穷',
    author: '[印] 阿比吉特·班纳吉 / [法] 埃斯特·迪弗洛',
    cover:
      'https://cdn.weread.qq.com/weread/cover/86/cpplatform_tpwc2cvkdspkkb5bjpe66r/t6_cpplatform_tpwc2cvkdspkkb5bjpe66r1766029213.jpg',
    coverTone: 'ocean',
    genre: '经济学',
    progress: 45,
    wereadUrl:
      'https://weread.qq.com/web/search/books?keyword=%E8%B4%AB%E7%A9%B7%E7%9A%84%E6%9C%AC%E8%B4%A8',
  },
  {
    wereadBookId: '921568',
    title: '原则',
    author: '[美] 瑞·达利欧',
    cover:
      'https://cdn.weread.qq.com/weread/cover/23/YueWen_921568/t6_YueWen_921568.jpg',
    coverTone: 'amber',
    genre: '经管方法',
    progress: 27,
    wereadUrl:
      'https://weread.qq.com/web/search/books?keyword=%E5%8E%9F%E5%88%99',
  },
  {
    wereadBookId: '855812',
    title: '人类简史：从动物到上帝',
    author: '[以] 尤瓦尔·赫拉利',
    cover:
      'https://cdn.weread.qq.com/weread/cover/37/YueWen_855812/t6_YueWen_855812.jpg',
    coverTone: 'indigo',
    genre: '历史社科',
    progress: 8,
    wereadUrl:
      'https://weread.qq.com/web/search/books?keyword=%E4%BA%BA%E7%B1%BB%E7%AE%80%E5%8F%B2',
  },
];

const INITIAL_TAGS: ShelfTag[] = [
  {
    id: 'tag-economics',
    name: '经济学',
    tone: 'ocean',
    createdAt: '2026-12-10T08:00:00Z',
  },
  {
    id: 'tag-policy',
    name: '公共政策',
    tone: 'amber',
    createdAt: '2026-12-10T08:01:00Z',
  },
  {
    id: 'tag-cognition',
    name: '认知科学',
    tone: 'indigo',
    createdAt: '2026-12-11T09:00:00Z',
  },
  {
    id: 'tag-systems',
    name: '系统思维',
    tone: 'emerald',
    createdAt: '2026-12-12T10:00:00Z',
  },
  {
    id: 'tag-growth',
    name: '个人成长',
    tone: 'rose',
    createdAt: '2026-12-13T11:00:00Z',
  },
];

const INITIAL_BOOKS: ShelfBook[] = [
  {
    id: 'book-zhishenshinei',
    wereadBookId: WEREAD_CATALOG_BOOKS[0].wereadBookId,
    title: WEREAD_CATALOG_BOOKS[0].title,
    author: WEREAD_CATALOG_BOOKS[0].author,
    cover: WEREAD_CATALOG_BOOKS[0].cover,
    coverTone: 'ocean',
    genre: '经济学',
    progress: 68,
    wereadUrl: WEREAD_CATALOG_BOOKS[0].wereadUrl,
    status: 'reading',
    readingGoal:
      '理清央地事权财权划分与地方政府投融资激励机制，建立理解宏观政策新闻的底层框架。',
    initialConcepts: ['分税制', '土地财政', '城投债', '激励相容'],
    tagIds: ['tag-economics', 'tag-policy'],
    fragmentCount: 14,
    addedAt: '2026-12-10T08:30:00Z',
    updatedAt: '2026-12-24T13:20:00Z',
  },
  {
    id: 'book-thinking-fast-slow',
    wereadBookId: WEREAD_CATALOG_BOOKS[1].wereadBookId,
    title: WEREAD_CATALOG_BOOKS[1].title,
    author: WEREAD_CATALOG_BOOKS[1].author,
    cover: WEREAD_CATALOG_BOOKS[1].cover,
    coverTone: 'indigo',
    genre: '心理学',
    progress: 34,
    wereadUrl: WEREAD_CATALOG_BOOKS[1].wereadUrl,
    status: 'reading',
    readingGoal:
      '识别日常判断与工程决策中系统 1 触发的典型认知偏误，沉淀可落地的纠偏检查清单。',
    initialConcepts: ['系统 1 与系统 2', '锚定效应', '前景理论', '可得性启发'],
    tagIds: ['tag-cognition', 'tag-growth'],
    fragmentCount: 9,
    addedAt: '2026-12-14T11:00:00Z',
    updatedAt: '2026-12-23T09:45:00Z',
  },
  {
    id: 'book-thinking-in-systems',
    wereadBookId: WEREAD_CATALOG_BOOKS[2].wereadBookId,
    title: WEREAD_CATALOG_BOOKS[2].title,
    author: WEREAD_CATALOG_BOOKS[2].author,
    cover: WEREAD_CATALOG_BOOKS[2].cover,
    coverTone: 'teal',
    genre: '方法论',
    progress: 19,
    wereadUrl: WEREAD_CATALOG_BOOKS[2].wereadUrl,
    status: 'reading',
    readingGoal:
      '学会用存量、流量和反馈回路拆解复杂业务问题，找到真正有效的系统杠杆点。',
    initialConcepts: ['存量与流量', '调节回路', '增强回路', '杠杆点'],
    tagIds: ['tag-systems'],
    fragmentCount: 5,
    addedAt: '2026-12-18T14:15:00Z',
    updatedAt: '2026-12-22T18:10:00Z',
  },
  {
    id: 'book-naval',
    wereadBookId: WEREAD_CATALOG_BOOKS[3].wereadBookId,
    title: WEREAD_CATALOG_BOOKS[3].title,
    author: WEREAD_CATALOG_BOOKS[3].author,
    cover: WEREAD_CATALOG_BOOKS[3].cover,
    coverTone: 'amber',
    genre: '个人成长',
    progress: 100,
    wereadUrl: WEREAD_CATALOG_BOOKS[3].wereadUrl,
    status: 'completed',
    readingGoal:
      '提炼可长期复用的个人专长、杠杆与复利心法，反思当下职业投入的时间配比。',
    initialConcepts: ['专长', '无许可杠杆', '长期主义', '判断力'],
    tagIds: ['tag-growth', 'tag-systems'],
    fragmentCount: 21,
    addedAt: '2026-12-01T10:00:00Z',
    updatedAt: '2026-12-19T21:00:00Z',
  },
];

function createDefaultSnapshot(): BookshelfSnapshot {
  return {
    books: INITIAL_BOOKS.map((book) => ({
      ...book,
      initialConcepts: [...book.initialConcepts],
      tagIds: [...book.tagIds],
    })),
    tags: INITIAL_TAGS.map((tag) => ({ ...tag })),
  };
}

function isValidTagTone(value: unknown): value is ShelfTagTone {
  return (
    typeof value === 'string' &&
    SHELF_TAG_TONES.includes(value as ShelfTagTone)
  );
}

function isValidTagCandidate(
  value: unknown,
): value is { id: string; name: string; createdAt: string; tone?: unknown } {
  if (!value || typeof value !== 'object') {
    return false;
  }
  const item = value as Record<string, unknown>;
  return (
    typeof item.id === 'string' &&
    item.id.length > 0 &&
    typeof item.name === 'string' &&
    item.name.trim().length > 0 &&
    typeof item.createdAt === 'string'
  );
}

function isValidBook(value: unknown): value is ShelfBook {
  if (!value || typeof value !== 'object') {
    return false;
  }
  const item = value as Record<string, unknown>;
  const statusValid = item.status === 'reading' || item.status === 'completed';
  const toneValid =
    typeof item.coverTone === 'string' &&
    VALID_TONES.includes(item.coverTone as BookCoverTone);
  return (
    typeof item.id === 'string' &&
    item.id.length > 0 &&
    typeof item.wereadBookId === 'string' &&
    typeof item.title === 'string' &&
    item.title.trim().length > 0 &&
    typeof item.author === 'string' &&
    typeof item.progress === 'number' &&
    typeof item.wereadUrl === 'string' &&
    statusValid &&
    toneValid &&
    typeof item.readingGoal === 'string' &&
    Array.isArray(item.initialConcepts) &&
    Array.isArray(item.tagIds) &&
    typeof item.fragmentCount === 'number' &&
    typeof item.addedAt === 'string' &&
    typeof item.updatedAt === 'string'
  );
}

function readSnapshotFromStorage(): BookshelfSnapshot {
  if (typeof window === 'undefined') {
    return createDefaultSnapshot();
  }
  try {
    const raw = window.localStorage.getItem(STORAGE_KEY);
    if (!raw) {
      return createDefaultSnapshot();
    }
    const parsed: unknown = JSON.parse(raw);
    if (!parsed || typeof parsed !== 'object') {
      return createDefaultSnapshot();
    }
    const candidate = parsed as Record<string, unknown>;
    if (!Array.isArray(candidate.books) || !Array.isArray(candidate.tags)) {
      return createDefaultSnapshot();
    }
    const defaultTagTones = new Map(
      INITIAL_TAGS.map((tag) => [tag.id, tag.tone]),
    );
    const tags: ShelfTag[] = candidate.tags
      .filter(isValidTagCandidate)
      .map((tag, index) => ({
        id: tag.id,
        name: tag.name,
        tone: isValidTagTone(tag.tone)
          ? tag.tone
          : (defaultTagTones.get(tag.id) ??
            SHELF_TAG_TONES[index % SHELF_TAG_TONES.length]),
        createdAt: tag.createdAt,
      }));
    const validTagIds = new Set(tags.map((tag) => tag.id));
    const catalogByTitle = new Map(
      WEREAD_CATALOG_BOOKS.map((item) => [item.title, item]),
    );
    const catalogById = new Map(
      WEREAD_CATALOG_BOOKS.map((item) => [item.wereadBookId, item]),
    );
    const books = candidate.books.filter(isValidBook).map((book) => {
      const matchedCatalog =
        catalogById.get(book.wereadBookId) ?? catalogByTitle.get(book.title);
      return {
        ...book,
        wereadBookId: matchedCatalog?.wereadBookId ?? book.wereadBookId,
        cover: book.cover || matchedCatalog?.cover,
        tagIds: book.tagIds.filter(
          (tagId): tagId is string =>
            typeof tagId === 'string' && validTagIds.has(tagId),
        ),
        initialConcepts: book.initialConcepts.filter(
          (concept): concept is string =>
            typeof concept === 'string' && concept.trim().length > 0,
        ),
      };
    });
    return { books, tags };
  } catch {
    return createDefaultSnapshot();
  }
}

function writeSnapshotToStorage(snapshot: BookshelfSnapshot): void {
  if (typeof window === 'undefined') {
    return;
  }
  try {
    window.localStorage.setItem(STORAGE_KEY, JSON.stringify(snapshot));
  } catch {
    // 忽略隐私模式或配额不足时的存储异常
  }
}

function createId(prefix: string): string {
  if (typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function') {
    return `${prefix}-${crypto.randomUUID().slice(0, 8)}`;
  }
  return `${prefix}-${Date.now().toString(36)}-${Math.random().toString(36).slice(2, 6)}`;
}

let snapshotCache: BookshelfSnapshot = readSnapshotFromStorage();
const listeners = new Set<() => void>();
let storageListenerAttached = false;

function emitChange(): void {
  for (const listener of listeners) {
    listener();
  }
}

function updateSnapshot(next: BookshelfSnapshot): void {
  snapshotCache = next;
  writeSnapshotToStorage(next);
  emitChange();
}

function ensureStorageListener(): void {
  if (storageListenerAttached || typeof window === 'undefined') {
    return;
  }
  storageListenerAttached = true;
  window.addEventListener('storage', (event: StorageEvent) => {
    if (event.key !== STORAGE_KEY) {
      return;
    }
    snapshotCache = readSnapshotFromStorage();
    emitChange();
  });
}

function subscribe(listener: () => void): () => void {
  ensureStorageListener();
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

function getSnapshot(): BookshelfSnapshot {
  return snapshotCache;
}

export function useBookshelf(): BookshelfSnapshot {
  return useSyncExternalStore(subscribe, getSnapshot, getSnapshot);
}

export function addBookFromWeRead(input: AddShelfBookInput): ShelfBook | null {
  const exists = snapshotCache.books.some(
    (book) => book.wereadBookId === input.catalogBook.wereadBookId,
  );
  if (exists) {
    return null;
  }

  const now = new Date().toISOString();
  const validTagIds = new Set(snapshotCache.tags.map((tag) => tag.id));
  const filteredTagIds = Array.from(
    new Set((input.tagIds ?? []).filter((tagId) => validTagIds.has(tagId))),
  );

  const created: ShelfBook = {
    id: createId('book'),
    wereadBookId: input.catalogBook.wereadBookId,
    title: input.catalogBook.title,
    author: input.catalogBook.author,
    cover: input.catalogBook.cover,
    coverTone: input.catalogBook.coverTone,
    genre: input.catalogBook.genre,
    progress: Math.min(100, Math.max(0, Math.round(input.catalogBook.progress))),
    wereadUrl: input.catalogBook.wereadUrl,
    status: 'reading',
    readingGoal: input.readingGoal.trim(),
    initialConcepts: input.initialConcepts ?? [],
    tagIds: filteredTagIds,
    fragmentCount: 0,
    addedAt: now,
    updatedAt: now,
  };

  updateSnapshot({
    ...snapshotCache,
    books: [created, ...snapshotCache.books],
  });
  return created;
}

export function setBookStatus(bookId: string, status: BookStatus): void {
  const target = snapshotCache.books.find((book) => book.id === bookId);
  if (!target || target.status === status) {
    return;
  }
  const now = new Date().toISOString();
  updateSnapshot({
    ...snapshotCache,
    books: snapshotCache.books.map((book) =>
      book.id === bookId ? { ...book, status, updatedAt: now } : book,
    ),
  });
}

export function updateBookTags(bookId: string, tagIds: string[]): void {
  const target = snapshotCache.books.find((book) => book.id === bookId);
  if (!target) {
    return;
  }
  const validTagIds = new Set(snapshotCache.tags.map((tag) => tag.id));
  const nextTagIds = Array.from(
    new Set(tagIds.filter((tagId) => validTagIds.has(tagId))),
  );
  const now = new Date().toISOString();
  updateSnapshot({
    ...snapshotCache,
    books: snapshotCache.books.map((book) =>
      book.id === bookId ? { ...book, tagIds: nextTagIds, updatedAt: now } : book,
    ),
  });
}

export function updateBookReadingGoal(
  bookId: string,
  readingGoal: string,
): void {
  const target = snapshotCache.books.find((book) => book.id === bookId);
  if (!target) {
    return;
  }
  const normalized = readingGoal.trim();
  if (target.readingGoal === normalized) {
    return;
  }
  const now = new Date().toISOString();
  updateSnapshot({
    ...snapshotCache,
    books: snapshotCache.books.map((book) =>
      book.id === bookId
        ? { ...book, readingGoal: normalized, updatedAt: now }
        : book,
    ),
  });
}

export function removeBookFromShelf(bookId: string): void {
  const exists = snapshotCache.books.some((book) => book.id === bookId);
  if (!exists) {
    return;
  }
  updateSnapshot({
    ...snapshotCache,
    books: snapshotCache.books.filter((book) => book.id !== bookId),
  });
}

export interface TagMutationResult {
  tag?: ShelfTag;
  error?: string;
}

export function createShelfTag(rawName: string): TagMutationResult {
  const name = rawName.trim();
  if (!name) {
    return { error: '请输入标签名称' };
  }
  if (name.length > 20) {
    return { error: '标签名称请控制在 20 个字以内' };
  }
  const duplicate = snapshotCache.tags.find(
    (tag) => tag.name.toLowerCase() === name.toLowerCase(),
  );
  if (duplicate) {
    return { tag: duplicate, error: '已存在同名标签' };
  }
  const created: ShelfTag = {
    id: createId('tag'),
    name,
    tone: SHELF_TAG_TONES[snapshotCache.tags.length % SHELF_TAG_TONES.length],
    createdAt: new Date().toISOString(),
  };
  updateSnapshot({
    ...snapshotCache,
    tags: [...snapshotCache.tags, created],
  });
  return { tag: created };
}

export function renameShelfTag(
  tagId: string,
  rawName: string,
): TagMutationResult {
  const name = rawName.trim();
  if (!name) {
    return { error: '标签名称不能为空' };
  }
  if (name.length > 20) {
    return { error: '标签名称请控制在 20 个字以内' };
  }
  const target = snapshotCache.tags.find((tag) => tag.id === tagId);
  if (!target) {
    return { error: '未找到该标签' };
  }
  const duplicate = snapshotCache.tags.find(
    (tag) => tag.id !== tagId && tag.name.toLowerCase() === name.toLowerCase(),
  );
  if (duplicate) {
    return { error: '已存在同名标签' };
  }
  const updated: ShelfTag = { ...target, name };
  updateSnapshot({
    ...snapshotCache,
    tags: snapshotCache.tags.map((tag) => (tag.id === tagId ? updated : tag)),
  });
  return { tag: updated };
}

export function deleteShelfTag(tagId: string): void {
  const exists = snapshotCache.tags.some((tag) => tag.id === tagId);
  if (!exists) {
    return;
  }
  updateSnapshot({
    tags: snapshotCache.tags.filter((tag) => tag.id !== tagId),
    books: snapshotCache.books.map((book) =>
      book.tagIds.includes(tagId)
        ? { ...book, tagIds: book.tagIds.filter((id) => id !== tagId) }
        : book,
    ),
  });
}
