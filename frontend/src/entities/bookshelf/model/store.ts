import { useSyncExternalStore } from 'react';
import type { MindElixirData } from 'mind-elixir';
import type {
  AddShelfBookInput,
  BookConcept,
  BookConceptInput,
  BookCoverTone,
  BookFolder,
  BookStatus,
  BookshelfSnapshot,
  ShelfBook,
  ShelfTag,
  ShelfTagTone,
  WeReadCatalogBook,
} from './types';

const STORAGE_KEY = 'wasteland.bookshelf.v2';

const VALID_TONES: readonly BookCoverTone[] = [
  'ocean',
  'slate',
  'indigo',
  'amber',
  'teal',
];

const SHELF_TAG_TONES: readonly ShelfTagTone[] = [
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
    initialConcepts: [
      {
        id: 'concept-tax-sharing',
        name: '分税制',
        description:
          '1994 年实施的央地财政分配制度改革，显著提高中央财政收入比重，同时重塑了地方政府的财政激励结构。',
      },
      {
        id: 'concept-land-finance',
        name: '土地财政',
        description:
          '地方政府依托土地出让金及相关税费筹集建设资金的发展模式，支撑了大规模城镇化与基础设施建设。',
      },
      {
        id: 'concept-lgfv',
        name: '城投债',
        description:
          '由地方政府融资平台发行、用于市政与基建项目融资的债务工具，本质上与政府隐性信用和土地抵押深度绑定。',
      },
      {
        id: 'concept-incentive-compatibility',
        name: '激励相容',
        description:
          '制度设计使参与者在追求自身目标的同时，自然达成整体预期结果，是理解央地博弈与官员考核的核心视角。',
      },
    ],
    tagIds: ['tag-economics', 'tag-policy'],
    folders: [
      {
        id: 'folder-zssn-1',
        name: '第1章 地方政府的权力与事务',
        fragmentCount: 4,
        latestPreview: '事权划分的核心不在条文，而在信息复杂度与外部性边界。',
      },
      {
        id: 'folder-zssn-2',
        name: '第2章 财税与政府行为',
        fragmentCount: 4,
        latestPreview: '分税制重塑央地财权格局，也直接塑造了地方政府的招商激励。',
      },
      {
        id: 'folder-zssn-3',
        name: '第3章 政府投融资与债务',
        fragmentCount: 3,
        latestPreview: '土地金融与城投平台如何共同撬动早期基础设施建设。',
      },
      {
        id: 'folder-zssn-4',
        name: '第4章 工业化中的政府角色',
        fragmentCount: 2,
        latestPreview: '产业投资不仅是补贴，更关键在于股权退出与产业链配套。',
      },
      {
        id: 'folder-zssn-5',
        name: '上篇读后随感',
        fragmentCount: 1,
        latestPreview: '抽象的宏观现象背后，都是具体组织在约束条件下的理性选择。',
      },
    ],
    mindmap: {
      direction: 1,
      nodeData: {
        id: 'mm-zssn-root',
        topic: '置身事内：底层运行架构',
        children: [
          {
            id: 'mm-zssn-1',
            topic: '作者目的：从约束与激励理解真实治理',
            children: [
              { id: 'mm-zssn-1-1', topic: '条块分割与信息不对称' },
              { id: 'mm-zssn-1-2', topic: '分税制重塑财权事权格局' },
            ],
          },
          {
            id: 'mm-zssn-2',
            topic: '上篇：微观机制（招商与融资）',
            children: [
              { id: 'mm-zssn-2-1', topic: '低价工业用地 + 产业资本招商' },
              { id: 'mm-zssn-2-2', topic: '土地金融与城投债务扩张' },
            ],
          },
          {
            id: 'mm-zssn-3',
            topic: '下篇：宏观转型（从投资转向消费）',
            children: [
              { id: 'mm-zssn-3-1', topic: '要素市场化与人口流动' },
              { id: 'mm-zssn-3-2', topic: '债务化解与公共服务均等化' },
            ],
          },
        ],
      },
    },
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
    initialConcepts: [
      {
        id: 'concept-dual-system',
        name: '系统 1 与系统 2',
        description:
          '系统 1 依赖直觉、运行迅速且自动；系统 2 负责审慎分析、消耗注意力，常在不知不觉中采纳系统 1 的判断。',
      },
      {
        id: 'concept-anchoring',
        name: '锚定效应',
        description:
          '人们在做数值估算或决策时，会过度受限于最初接触到的参考值，即便该信息本身与判断毫无关联。',
      },
      {
        id: 'concept-prospect-theory',
        name: '前景理论',
        description:
          '人对收益与损失的感受并非基于绝对财富，而是相对参考点；面对等量损失的痛苦远大于获得的愉悦（损失厌恶）。',
      },
      {
        id: 'concept-availability',
        name: '可得性启发',
        description:
          '大脑倾向于根据事例在记忆中浮现的难易程度，而非真实统计概率，来评估某类事件发生的可能性。',
      },
    ],
    tagIds: ['tag-cognition', 'tag-growth'],
    folders: [
      {
        id: 'folder-tfs-1',
        name: '第一部分 系统 1 与系统 2',
        fragmentCount: 5,
        latestPreview: '系统 2 天生懒惰，常常只是在替系统 1 的直觉寻找合理化借口。',
      },
      {
        id: 'folder-tfs-2',
        name: '第二部分 启发法与偏见',
        fragmentCount: 4,
        latestPreview: '锚定效应与可得性启发如何无意识地拉偏日常决策估值。',
      },
    ],
    mindmap: {
      direction: 1,
      nodeData: {
        id: 'mm-tfs-root',
        topic: '思考，快与慢',
        children: [
          {
            id: 'mm-tfs-1',
            topic: '双系统协作机制',
            children: [
              { id: 'mm-tfs-1-1', topic: '系统 1：快速直觉、自动运行' },
              { id: 'mm-tfs-1-2', topic: '系统 2：审慎分析、天生懒惰' },
            ],
          },
          {
            id: 'mm-tfs-2',
            topic: '典型认知偏误与纠偏',
            children: [
              { id: 'mm-tfs-2-1', topic: '锚定效应与可得性启发' },
              { id: 'mm-tfs-2-2', topic: '前景理论与损失厌恶' },
            ],
          },
        ],
      },
    },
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
    initialConcepts: [
      {
        id: 'concept-stock-flow',
        name: '存量与流量',
        description:
          '存量是系统在某一时刻可见的积累状态，流量是改变存量的流入与流出速率；存量变化具有滞后性与缓冲作用。',
      },
      {
        id: 'concept-balancing-loop',
        name: '调节回路',
        description:
          '致力于缩小现状与目标差距的负反馈机制，使系统趋向稳定状态，类似恒温器的自动纠偏作用。',
      },
      {
        id: 'concept-reinforcing-loop',
        name: '增强回路',
        description:
          '不断放大初始变化方向的正反馈机制，既可能驱动复利式增长，也可能引发失控的恶性循环。',
      },
      {
        id: 'concept-leverage-points',
        name: '杠杆点',
        description:
          '复杂系统中只需微小干预便能引发显著结构变化的关键位置，改变目标与心智模式往往比微调参数更具威力。',
      },
    ],
    tagIds: ['tag-systems'],
    folders: [
      {
        id: 'folder-tis-1',
        name: '第1章 系统之基础',
        fragmentCount: 3,
        latestPreview: '存量是系统可见的积累状态，也是应对波动的天然缓冲器。',
      },
      {
        id: 'folder-tis-2',
        name: '第6章 系统的杠杆点',
        fragmentCount: 2,
        latestPreview: '改变系统目标与心智模式，往往比微调参数更具长期威力。',
      },
    ],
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
    initialConcepts: [
      {
        id: 'concept-specific-knowledge',
        name: '专长',
        description:
          '无法通过标准化培训快速复制的独特知识与技能，往往根植于个人真实好奇心、天赋与长期实践积累。',
      },
      {
        id: 'concept-permissionless-leverage',
        name: '无许可杠杆',
        description:
          '以代码与内容媒体为代表的新型杠杆，无需他人批准即可零边际成本地大规模复制和放大个人产出。',
      },
      {
        id: 'concept-long-termism',
        name: '长期主义',
        description:
          '和长期主义者一起玩长期游戏，让财富、声誉与人际信任在时间维度上产生复利效应。',
      },
      {
        id: 'concept-judgment',
        name: '判断力',
        description:
          '在高度杠杆化的时代，决定产出上限的不再是单纯的勤奋时长，而是看清事物长期后果的决策准确度。',
      },
    ],
    tagIds: ['tag-growth', 'tag-systems'],
    folders: [
      {
        id: 'folder-naval-1',
        name: '第一部分 财富与杠杆',
        fragmentCount: 11,
        latestPreview: '寻找无法通过标准化培训复制的专长，并用代码和媒体放大产出。',
      },
      {
        id: 'folder-naval-2',
        name: '第二部分 判断力与幸福',
        fragmentCount: 10,
        latestPreview: '在高度杠杆化的时代，判断力远比单纯的勤奋时长更重要。',
      },
    ],
    fragmentCount: 21,
    addedAt: '2026-12-01T10:00:00Z',
    updatedAt: '2026-12-19T21:00:00Z',
  },
];

function cloneMindmap(data?: MindElixirData): MindElixirData | undefined {
  if (!data) {
    return undefined;
  }
  const cloned = JSON.parse(JSON.stringify(data)) as MindElixirData;
  delete cloned.theme;
  return cloned;
}

function isValidMindmap(value: unknown): value is MindElixirData {
  if (!value || typeof value !== 'object') {
    return false;
  }
  const item = value as Record<string, unknown>;
  if (!item.nodeData || typeof item.nodeData !== 'object') {
    return false;
  }
  const root = item.nodeData as Record<string, unknown>;
  return typeof root.id === 'string' && typeof root.topic === 'string';
}

function createDefaultSnapshot(): BookshelfSnapshot {
  return {
    books: INITIAL_BOOKS.map((book) => ({
      ...book,
      initialConcepts: book.initialConcepts.map((concept) => ({ ...concept })),
      folders: book.folders.map((folder) => ({ ...folder })),
      mindmap: cloneMindmap(book.mindmap),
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

function isValidConcept(value: unknown): value is BookConcept {
  if (!value || typeof value !== 'object') {
    return false;
  }
  const item = value as Record<string, unknown>;
  return (
    typeof item.id === 'string' &&
    item.id.length > 0 &&
    typeof item.name === 'string' &&
    item.name.trim().length > 0 &&
    typeof item.description === 'string'
  );
}

function isValidFolder(value: unknown): value is BookFolder {
  if (!value || typeof value !== 'object') {
    return false;
  }
  const item = value as Record<string, unknown>;
  return (
    typeof item.id === 'string' &&
    item.id.length > 0 &&
    typeof item.name === 'string' &&
    item.name.trim().length > 0 &&
    typeof item.fragmentCount === 'number' &&
    (item.latestPreview === undefined || typeof item.latestPreview === 'string')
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
    Array.isArray(item.folders) &&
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
    const defaultMindmapById = new Map(
      INITIAL_BOOKS.filter((item) => item.mindmap).map((item) => [
        item.id,
        item.mindmap,
      ]),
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
        initialConcepts: book.initialConcepts
          .filter(isValidConcept)
          .map((concept) => ({
            id: concept.id,
            name: concept.name.trim(),
            description: concept.description.trim(),
          })),
        folders: book.folders.filter(isValidFolder).map((folder) => ({
          id: folder.id,
          name: folder.name.trim(),
          fragmentCount: folder.fragmentCount,
          latestPreview: folder.latestPreview?.trim() || undefined,
        })),
        mindmap: isValidMindmap(book.mindmap)
          ? cloneMindmap(book.mindmap)
          : cloneMindmap(defaultMindmapById.get(book.id)),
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
    initialConcepts: (input.initialConcepts ?? []).map((concept) => ({
      ...concept,
    })),
    folders: [],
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

export interface ConceptMutationResult {
  concept?: BookConcept;
  error?: string;
}

export const MAX_CONCEPT_NAME_LENGTH = 30;
export const MAX_CONCEPT_DESCRIPTION_LENGTH = 300;

function validateConceptInput(
  input: BookConceptInput,
): { name: string; description: string } | { error: string } {
  const name = input.name.trim();
  const description = input.description.trim();
  if (!name) {
    return { error: '请输入概念名称' };
  }
  if (name.length > MAX_CONCEPT_NAME_LENGTH) {
    return { error: `概念名称请控制在 ${MAX_CONCEPT_NAME_LENGTH} 个字以内` };
  }
  if (description.length > MAX_CONCEPT_DESCRIPTION_LENGTH) {
    return {
      error: `概念说明请控制在 ${MAX_CONCEPT_DESCRIPTION_LENGTH} 个字以内`,
    };
  }
  return { name, description };
}

export function addBookConcept(
  bookId: string,
  input: BookConceptInput,
): ConceptMutationResult {
  const target = snapshotCache.books.find((book) => book.id === bookId);
  if (!target) {
    return { error: '未找到该书籍' };
  }
  const validated = validateConceptInput(input);
  if ('error' in validated) {
    return { error: validated.error };
  }
  const duplicate = target.initialConcepts.some(
    (concept) => concept.name.toLowerCase() === validated.name.toLowerCase(),
  );
  if (duplicate) {
    return { error: '已存在同名核心概念' };
  }
  const created: BookConcept = {
    id: createId('concept'),
    name: validated.name,
    description: validated.description,
  };
  const now = new Date().toISOString();
  updateSnapshot({
    ...snapshotCache,
    books: snapshotCache.books.map((book) =>
      book.id === bookId
        ? {
            ...book,
            initialConcepts: [...book.initialConcepts, created],
            updatedAt: now,
          }
        : book,
    ),
  });
  return { concept: created };
}

export function updateBookConcept(
  bookId: string,
  conceptId: string,
  input: BookConceptInput,
): ConceptMutationResult {
  const target = snapshotCache.books.find((book) => book.id === bookId);
  if (!target) {
    return { error: '未找到该书籍' };
  }
  const existing = target.initialConcepts.find(
    (concept) => concept.id === conceptId,
  );
  if (!existing) {
    return { error: '未找到该核心概念' };
  }
  const validated = validateConceptInput(input);
  if ('error' in validated) {
    return { error: validated.error };
  }
  const duplicate = target.initialConcepts.some(
    (concept) =>
      concept.id !== conceptId &&
      concept.name.toLowerCase() === validated.name.toLowerCase(),
  );
  if (duplicate) {
    return { error: '已存在同名核心概念' };
  }
  const updated: BookConcept = {
    ...existing,
    name: validated.name,
    description: validated.description,
  };
  const now = new Date().toISOString();
  updateSnapshot({
    ...snapshotCache,
    books: snapshotCache.books.map((book) =>
      book.id === bookId
        ? {
            ...book,
            initialConcepts: book.initialConcepts.map((concept) =>
              concept.id === conceptId ? updated : concept,
            ),
            updatedAt: now,
          }
        : book,
    ),
  });
  return { concept: updated };
}

export function deleteBookConcept(bookId: string, conceptId: string): void {
  const target = snapshotCache.books.find((book) => book.id === bookId);
  if (!target) {
    return;
  }
  const exists = target.initialConcepts.some(
    (concept) => concept.id === conceptId,
  );
  if (!exists) {
    return;
  }
  const now = new Date().toISOString();
  updateSnapshot({
    ...snapshotCache,
    books: snapshotCache.books.map((book) =>
      book.id === bookId
        ? {
            ...book,
            initialConcepts: book.initialConcepts.filter(
              (concept) => concept.id !== conceptId,
            ),
            updatedAt: now,
          }
        : book,
    ),
  });
}

export interface FolderMutationResult {
  folder?: BookFolder;
  error?: string;
}

export const MAX_FOLDER_NAME_LENGTH = 40;

export function addBookFolder(
  bookId: string,
  rawName: string,
): FolderMutationResult {
  const target = snapshotCache.books.find((book) => book.id === bookId);
  if (!target) {
    return { error: '未找到该书籍' };
  }
  const name = rawName.trim();
  if (!name) {
    return { error: '请输入子目录名称' };
  }
  if (name.length > MAX_FOLDER_NAME_LENGTH) {
    return { error: `子目录名称请控制在 ${MAX_FOLDER_NAME_LENGTH} 个字以内` };
  }
  const duplicate = target.folders.some(
    (folder) => folder.name.toLowerCase() === name.toLowerCase(),
  );
  if (duplicate) {
    return { error: '已存在同名子目录' };
  }
  const created: BookFolder = {
    id: createId('folder'),
    name,
    fragmentCount: 0,
  };
  const now = new Date().toISOString();
  updateSnapshot({
    ...snapshotCache,
    books: snapshotCache.books.map((book) =>
      book.id === bookId
        ? {
            ...book,
            folders: [...book.folders, created],
            updatedAt: now,
          }
        : book,
    ),
  });
  return { folder: created };
}

export function updateBookMindmap(
  bookId: string,
  mindmap: MindElixirData,
): void {
  const target = snapshotCache.books.find((book) => book.id === bookId);
  if (!target) {
    return;
  }
  const now = new Date().toISOString();
  updateSnapshot({
    ...snapshotCache,
    books: snapshotCache.books.map((book) =>
      book.id === bookId
        ? {
            ...book,
            mindmap: cloneMindmap(mindmap),
            updatedAt: now,
          }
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
