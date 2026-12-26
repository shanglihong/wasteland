import { useSyncExternalStore } from 'react';
import type { MindElixirData } from 'mind-elixir';
import type {
  AddShelfBookInput,
  BookConcept,
  BookConceptInput,
  BookCoverTone,
  BookFolder,
  BookNote,
  BookStatus,
  BookshelfSnapshot,
  CreateBookNoteInput,
  EmotionMood,
  FolderHeading,
  NoteSource,
  NoteType,
  ShelfBook,
  ShelfTag,
  ShelfTagTone,
  UpdateBookNoteInput,
  WeReadCatalogBook,
} from './types';

const STORAGE_KEY = 'wasteland.bookshelf.v4';

export interface NoteTypeMeta {
  id: NoteType;
  label: string;
}

export const NOTE_TYPES: readonly NoteTypeMeta[] = [
  { id: 'quote', label: '金句收藏' },
  { id: 'story', label: '故事案例' },
  { id: 'association', label: '联想发散' },
  { id: 'question', label: '疑问' },
  { id: 'insight', label: '洞见时刻' },
  { id: 'emotion', label: '情绪感受' },
  { id: 'action', label: '行动灵感' },
];

export interface EmotionMoodMeta {
  id: EmotionMood;
  label: string;
}

export const EMOTION_MOODS: readonly EmotionMoodMeta[] = [
  { id: 'joy', label: '喜' },
  { id: 'anger', label: '怒' },
  { id: 'sadness', label: '哀' },
  { id: 'delight', label: '乐' },
];

export const NOTE_TYPE_LABELS: Readonly<Record<NoteType, string>> =
  NOTE_TYPES.reduce(
    (acc, item) => {
      acc[item.id] = item.label;
      return acc;
    },
    {} as Record<NoteType, string>,
  );

export const EMOTION_MOOD_LABELS: Readonly<Record<EmotionMood, string>> =
  EMOTION_MOODS.reduce(
    (acc, item) => {
      acc[item.id] = item.label;
      return acc;
    },
    {} as Record<EmotionMood, string>,
  );

const VALID_EMOTION_MOODS: readonly EmotionMood[] = EMOTION_MOODS.map(
  (item) => item.id,
);

function normalizeEmotionMood(
  type: NoteType,
  mood: unknown,
): EmotionMood | undefined {
  return type === 'emotion' &&
    typeof mood === 'string' &&
    VALID_EMOTION_MOODS.includes(mood as EmotionMood)
    ? (mood as EmotionMood)
    : undefined;
}

const VALID_NOTE_TYPES: readonly NoteType[] = NOTE_TYPES.map((item) => item.id);

const VALID_NOTE_SOURCES: readonly NoteSource[] = ['manual', 'weread_sync'];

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
        headings: [
          {
            id: 'h-zssn-1-1',
            level: 1,
            parentId: null,
            title: '事权划分的底层逻辑',
          },
          {
            id: 'h-zssn-1-1-1',
            level: 2,
            parentId: 'h-zssn-1-1',
            title: '信息复杂度与一线实权',
          },
          {
            id: 'h-zssn-1-1-2',
            level: 2,
            parentId: 'h-zssn-1-1',
            title: '与企业组织的同构类比',
          },
          {
            id: 'h-zssn-1-2',
            level: 1,
            parentId: null,
            title: '激励相容与外部性边界',
          },
        ],
      },
      {
        id: 'folder-zssn-2',
        name: '第2章 财税与政府行为',
        headings: [
          {
            id: 'h-zssn-2-1',
            level: 1,
            parentId: null,
            title: '分税制与财政激励',
          },
        ],
      },
      {
        id: 'folder-zssn-3',
        name: '第3章 政府投融资与债务',
        headings: [],
      },
      {
        id: 'folder-zssn-4',
        name: '第4章 工业化中的政府角色',
        headings: [],
      },
      {
        id: 'folder-zssn-5',
        name: '上篇读后随感',
        headings: [],
      },
    ],
    notes: [
      {
        id: 'note-zssn-1',
        folderId: 'folder-zssn-1',
        headingId: 'h-zssn-1-1-1',
        source: 'weread_sync',
        sourceQuote:
          '“行政边界的划分从来不是静态最优，而是随交易成本与信息获取能力动态博弈的结果。”',
        sourceUrl: WEREAD_CATALOG_BOOKS[0].wereadUrl,
        type: 'insight',
        location: 'P.38',
        content:
          '事权划分的核心不在条文，而在“信息复杂度”与“外部性”：谁离现场近、谁掌握真实信息，实际执行权就会流向谁。',
        conceptId: 'concept-incentive-compatibility',
        mindmapNodeIds: ['mm-zssn-1-1', 'mm-zssn-1-2'],
        synced: true,
        createdAt: '昨天 21:15',
      },
      {
        id: 'note-zssn-2',
        folderId: 'folder-zssn-1',
        headingId: 'h-zssn-1-1-2',
        source: 'manual',
        type: 'association',
        location: 'P.45',
        content:
          '和大型互联网公司的“中台集权 vs 业务线自治”非常像：考核指标与资源审批权一旦错位，基层就会用各种变通方式应对。',
        conceptId: 'concept-incentive-compatibility',
        mindmapNodeIds: ['mm-zssn-1-1'],
        synced: false,
        createdAt: '今天 00:21',
      },
      {
        id: 'note-zssn-3',
        folderId: 'folder-zssn-2',
        headingId: 'h-zssn-2-1',
        source: 'weread_sync',
        sourceUrl: WEREAD_CATALOG_BOOKS[0].wereadUrl,
        type: 'quote',
        location: 'P.74',
        content:
          '“实事求是地看，任何制度改革都是利益再分配的过程，理解了钱从哪里来、花到哪里去，就看懂了一半的治理逻辑。”',
        conceptId: 'concept-tax-sharing',
        mindmapNodeIds: ['mm-zssn-1-2'],
        starred: true,
        synced: true,
        createdAt: '昨天 22:08',
      },
      {
        id: 'note-zssn-4',
        folderId: 'folder-zssn-2',
        headingId: 'h-zssn-2-1',
        source: 'manual',
        type: 'action',
        location: 'P.92',
        content:
          '以后看行业政策或公司财报时，先问三个问题：激励机制是什么？约束边界在哪里？谁承担最终风险？',
        done: false,
        conceptId: 'concept-tax-sharing',
        mindmapNodeIds: [],
        synced: false,
        createdAt: '今天 00:40',
      },
      {
        id: 'note-zssn-5',
        folderId: 'folder-zssn-3',
        headingId: '',
        source: 'manual',
        type: 'question',
        location: 'P.118',
        content:
          '土地出让收入增速放缓后，地方政府如何平衡存量债务化解与新基建投资之间的张力？',
        answer:
          '第5章后半段提到两条主线：债务置换拉长久期降息，以及从“投资拉动”逐步转向扩大居民消费与统一大市场。',
        resolved: true,
        conceptId: 'concept-lgfv',
        mindmapNodeIds: ['mm-zssn-2-2'],
        synced: false,
        createdAt: '今天 00:12',
      },
      {
        id: 'note-zssn-6',
        folderId: 'folder-zssn-4',
        headingId: '',
        source: 'manual',
        type: 'story',
        location: 'P.142',
        content:
          '京东方与合肥政府的对赌式产业投资案例：政府并非只靠补贴，而是用股权投资+产业链配套撬动资本，并在项目成功后退出滚动投向下一代产业。',
        conceptId: 'concept-land-finance',
        mindmapNodeIds: ['mm-zssn-2-1'],
        synced: true,
        createdAt: '昨天 23:10',
      },
      {
        id: 'note-zssn-7',
        folderId: 'folder-zssn-5',
        headingId: '',
        source: 'manual',
        type: 'emotion',
        location: '',
        content:
          '读完上篇最大的感受不是宏大叙事的震撼，而是意识到无数看似抽象的经济新闻，其实都是具体组织在约束条件下做出的理性选择。',
        conceptId: '',
        mindmapNodeIds: [],
        synced: false,
        createdAt: '今天 00:29',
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
        headings: [],
      },
      {
        id: 'folder-tfs-2',
        name: '第二部分 启发法与偏见',
        headings: [],
      },
    ],
    notes: [
      {
        id: 'note-tfs-1',
        folderId: 'folder-tfs-1',
        headingId: '',
        source: 'manual',
        type: 'insight',
        location: 'P.26',
        content:
          '系统 2 天生懒惰，绝大多数时候它只是在替系统 1 给出的直觉结论寻找合理化借口。',
        conceptId: 'concept-dual-system',
        mindmapNodeIds: ['mm-tfs-1-2'],
        synced: false,
        createdAt: '今天 00:05',
      },
      {
        id: 'note-tfs-2',
        folderId: 'folder-tfs-1',
        headingId: '',
        source: 'manual',
        type: 'action',
        location: 'P.52',
        content:
          '重要方案评审前先写一页纸“事前验尸”：假设半年后这个方案失败了，最可能死在哪个前提假设上？',
        done: false,
        conceptId: 'concept-dual-system',
        mindmapNodeIds: [],
        synced: false,
        createdAt: '今天 00:18',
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
        headings: [],
      },
      {
        id: 'folder-tis-2',
        name: '第6章 系统的杠杆点',
        headings: [],
      },
    ],
    notes: [
      {
        id: 'note-tis-1',
        folderId: 'folder-tis-1',
        headingId: '',
        source: 'manual',
        type: 'insight',
        location: 'P.32',
        content:
          '存量是系统可见的积累状态，也是应对外部波动的天然缓冲器；改变存量往往需要时间滞后。',
        conceptId: 'concept-stock-flow',
        mindmapNodeIds: [],
        synced: false,
        createdAt: '12-22 18:10',
      },
    ],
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
        headings: [],
      },
      {
        id: 'folder-naval-2',
        name: '第二部分 判断力与幸福',
        headings: [],
      },
    ],
    notes: [
      {
        id: 'note-naval-1',
        folderId: 'folder-naval-1',
        headingId: '',
        source: 'manual',
        type: 'quote',
        location: 'P.48',
        content:
          '“寻找无法通过标准化培训复制的专长，并用代码和媒体这两种无许可杠杆放大产出。”',
        conceptId: 'concept-permissionless-leverage',
        mindmapNodeIds: [],
        starred: true,
        synced: true,
        createdAt: '12-19 20:30',
      },
    ],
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
      folders: book.folders.map((folder) => ({
        ...folder,
        headings: folder.headings.map((heading) => ({ ...heading })),
      })),
      notes: book.notes.map((note) => ({
        ...note,
        mindmapNodeIds: [...note.mindmapNodeIds],
      })),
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

function isValidHeading(value: unknown): value is FolderHeading {
  if (!value || typeof value !== 'object') {
    return false;
  }
  const item = value as Record<string, unknown>;
  return (
    typeof item.id === 'string' &&
    item.id.length > 0 &&
    (item.level === 1 || item.level === 2) &&
    (item.parentId === null || typeof item.parentId === 'string') &&
    typeof item.title === 'string' &&
    item.title.trim().length > 0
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
    Array.isArray(item.headings)
  );
}

function isValidNote(value: unknown): value is BookNote {
  if (!value || typeof value !== 'object') {
    return false;
  }
  const item = value as Record<string, unknown>;
  return (
    typeof item.id === 'string' &&
    item.id.length > 0 &&
    typeof item.folderId === 'string' &&
    item.folderId.length > 0 &&
    typeof item.headingId === 'string' &&
    typeof item.type === 'string' &&
    VALID_NOTE_TYPES.includes(item.type as NoteType) &&
    (item.emotionMood === undefined ||
      (typeof item.emotionMood === 'string' &&
        VALID_EMOTION_MOODS.includes(item.emotionMood as EmotionMood))) &&
    typeof item.content === 'string' &&
    item.content.trim().length > 0 &&
    typeof item.location === 'string' &&
    typeof item.source === 'string' &&
    VALID_NOTE_SOURCES.includes(item.source as NoteSource) &&
    typeof item.conceptId === 'string' &&
    Array.isArray(item.mindmapNodeIds) &&
    item.mindmapNodeIds.every((id) => typeof id === 'string') &&
    typeof item.synced === 'boolean' &&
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
    Array.isArray(item.folders) &&
    Array.isArray(item.notes) &&
    Array.isArray(item.tagIds) &&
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
      const folders: BookFolder[] = book.folders
        .filter(isValidFolder)
        .map((folder) => ({
          id: folder.id,
          name: folder.name.trim(),
          headings: folder.headings.filter(isValidHeading).map((heading) => ({
            id: heading.id,
            level: heading.level,
            parentId: heading.level === 2 ? heading.parentId : null,
            title: heading.title.trim(),
          })),
        }));
      const validFolderIds = new Set(folders.map((folder) => folder.id));
      const notes: BookNote[] = book.notes
        .filter(isValidNote)
        .filter((note) => validFolderIds.has(note.folderId))
        .map((note) => ({
          ...note,
          content: note.content.trim(),
          location: note.location.trim(),
          mindmapNodeIds: [...note.mindmapNodeIds],
          sourceQuote:
            typeof note.sourceQuote === 'string' && note.sourceQuote.trim()
              ? note.sourceQuote.trim()
              : undefined,
          sourceUrl:
            typeof note.sourceUrl === 'string' && note.sourceUrl.trim()
              ? note.sourceUrl.trim()
              : undefined,
          answer:
            typeof note.answer === 'string' ? note.answer.trim() : undefined,
        }));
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
        folders,
        notes,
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

function formatNowLabel(): string {
  const now = new Date();
  const hh = String(now.getHours()).padStart(2, '0');
  const mm = String(now.getMinutes()).padStart(2, '0');
  return `今天 ${hh}:${mm}`;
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
    notes: [],
    tagIds: filteredTagIds,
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
            notes: book.notes.map((note) =>
              note.conceptId === conceptId ? { ...note, conceptId: '' } : note,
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
export const MAX_HEADING_TITLE_LENGTH = 60;
export const MAX_NOTE_CONTENT_LENGTH = 2000;
export const MAX_NOTE_QUOTE_LENGTH = 2000;
const MAX_NOTE_LOCATION_LENGTH = 40;
export const MAX_NOTE_ANSWER_LENGTH = 1000;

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
    headings: [],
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

export function renameBookFolder(
  bookId: string,
  folderId: string,
  rawName: string,
): FolderMutationResult {
  const target = snapshotCache.books.find((book) => book.id === bookId);
  if (!target) {
    return { error: '未找到该书籍' };
  }
  const folder = target.folders.find((item) => item.id === folderId);
  if (!folder) {
    return { error: '未找到该子目录' };
  }
  const name = rawName.trim();
  if (!name) {
    return { error: '请输入子目录名称' };
  }
  if (name.length > MAX_FOLDER_NAME_LENGTH) {
    return { error: `子目录名称请控制在 ${MAX_FOLDER_NAME_LENGTH} 个字以内` };
  }
  const duplicate = target.folders.some(
    (item) =>
      item.id !== folderId && item.name.toLowerCase() === name.toLowerCase(),
  );
  if (duplicate) {
    return { error: '已存在同名子目录' };
  }
  const updated: BookFolder = { ...folder, name };
  const now = new Date().toISOString();
  updateSnapshot({
    ...snapshotCache,
    books: snapshotCache.books.map((book) =>
      book.id === bookId
        ? {
            ...book,
            folders: book.folders.map((item) =>
              item.id === folderId ? updated : item,
            ),
            updatedAt: now,
          }
        : book,
    ),
  });
  return { folder: updated };
}

export function deleteBookFolder(
  bookId: string,
  folderId: string,
): { error?: string } {
  const target = snapshotCache.books.find((book) => book.id === bookId);
  if (!target) {
    return { error: '未找到该书籍' };
  }
  const folder = target.folders.find((item) => item.id === folderId);
  if (!folder) {
    return { error: '未找到该子目录' };
  }
  const noteCount = target.notes.filter(
    (note) => note.folderId === folderId,
  ).length;
  if (noteCount > 0) {
    return {
      error: `该子目录下仍有 ${noteCount} 条碎片，请先迁移或删除后再移除目录`,
    };
  }
  const now = new Date().toISOString();
  updateSnapshot({
    ...snapshotCache,
    books: snapshotCache.books.map((book) =>
      book.id === bookId
        ? {
            ...book,
            folders: book.folders.filter((item) => item.id !== folderId),
            updatedAt: now,
          }
        : book,
    ),
  });
  return {};
}

export interface HeadingMutationResult {
  heading?: FolderHeading;
  error?: string;
}

export function addFolderHeading(
  bookId: string,
  folderId: string,
  level: 1 | 2,
  parentId: string | null,
  rawTitle: string,
): HeadingMutationResult {
  const target = snapshotCache.books.find((book) => book.id === bookId);
  if (!target) {
    return { error: '未找到该书籍' };
  }
  const folder = target.folders.find((item) => item.id === folderId);
  if (!folder) {
    return { error: '未找到该子目录' };
  }
  const title = rawTitle.trim();
  if (!title) {
    return { error: '请输入标题名称' };
  }
  if (title.length > MAX_HEADING_TITLE_LENGTH) {
    return { error: `标题名称请控制在 ${MAX_HEADING_TITLE_LENGTH} 个字以内` };
  }
  if (level === 2) {
    const parentExists = folder.headings.some(
      (item) => item.id === parentId && item.level === 1,
    );
    if (!parentExists) {
      return { error: '未找到对应的一级标题' };
    }
  }
  const created: FolderHeading = {
    id: createId(level === 1 ? 'h1' : 'h2'),
    level,
    parentId: level === 2 ? parentId : null,
    title,
  };
  const now = new Date().toISOString();
  updateSnapshot({
    ...snapshotCache,
    books: snapshotCache.books.map((book) =>
      book.id === bookId
        ? {
            ...book,
            folders: book.folders.map((item) =>
              item.id === folderId
                ? { ...item, headings: [...item.headings, created] }
                : item,
            ),
            updatedAt: now,
          }
        : book,
    ),
  });
  return { heading: created };
}

export function renameFolderHeading(
  bookId: string,
  folderId: string,
  headingId: string,
  rawTitle: string,
): HeadingMutationResult {
  const target = snapshotCache.books.find((book) => book.id === bookId);
  if (!target) {
    return { error: '未找到该书籍' };
  }
  const folder = target.folders.find((item) => item.id === folderId);
  if (!folder) {
    return { error: '未找到该子目录' };
  }
  const heading = folder.headings.find((item) => item.id === headingId);
  if (!heading) {
    return { error: '未找到该标题' };
  }
  const title = rawTitle.trim();
  if (!title) {
    return { error: '请输入标题名称' };
  }
  if (title.length > MAX_HEADING_TITLE_LENGTH) {
    return { error: `标题名称请控制在 ${MAX_HEADING_TITLE_LENGTH} 个字以内` };
  }
  const updated: FolderHeading = { ...heading, title };
  const now = new Date().toISOString();
  updateSnapshot({
    ...snapshotCache,
    books: snapshotCache.books.map((book) =>
      book.id === bookId
        ? {
            ...book,
            folders: book.folders.map((item) =>
              item.id === folderId
                ? {
                    ...item,
                    headings: item.headings.map((h) =>
                      h.id === headingId ? updated : h,
                    ),
                  }
                : item,
            ),
            updatedAt: now,
          }
        : book,
    ),
  });
  return { heading: updated };
}

export function deleteFolderHeading(
  bookId: string,
  folderId: string,
  headingId: string,
): void {
  const target = snapshotCache.books.find((book) => book.id === bookId);
  if (!target) {
    return;
  }
  const folder = target.folders.find((item) => item.id === folderId);
  if (!folder) {
    return;
  }
  const heading = folder.headings.find((item) => item.id === headingId);
  if (!heading) {
    return;
  }
  const childH2Ids =
    heading.level === 1
      ? folder.headings
          .filter((item) => item.parentId === headingId)
          .map((item) => item.id)
      : [];
  const removeSet = new Set([headingId, ...childH2Ids]);
  const fallbackHeadingId = heading.level === 2 ? (heading.parentId ?? '') : '';
  const now = new Date().toISOString();

  updateSnapshot({
    ...snapshotCache,
    books: snapshotCache.books.map((book) =>
      book.id === bookId
        ? {
            ...book,
            folders: book.folders.map((item) =>
              item.id === folderId
                ? {
                    ...item,
                    headings: item.headings.filter(
                      (h) => !removeSet.has(h.id),
                    ),
                  }
                : item,
            ),
            notes: book.notes.map((note) =>
              note.folderId === folderId && removeSet.has(note.headingId)
                ? { ...note, headingId: fallbackHeadingId }
                : note,
            ),
            updatedAt: now,
          }
        : book,
    ),
  });
}

export interface NoteMutationResult {
  note?: BookNote;
  error?: string;
}

export function addBookNote(
  bookId: string,
  input: CreateBookNoteInput,
): NoteMutationResult {
  const target = snapshotCache.books.find((book) => book.id === bookId);
  if (!target) {
    return { error: '未找到该书籍' };
  }
  const folder = target.folders.find((item) => item.id === input.folderId);
  if (!folder) {
    return { error: '碎片笔记必须归属于一个子目录' };
  }
  const content = input.content.trim();
  if (!content) {
    return { error: '请先输入碎片内容' };
  }
  if (content.length > MAX_NOTE_CONTENT_LENGTH) {
    return { error: `碎片正文请控制在 ${MAX_NOTE_CONTENT_LENGTH} 字以内` };
  }
  const headingId =
    input.headingId && folder.headings.some((h) => h.id === input.headingId)
      ? input.headingId
      : '';
  const normalizedQuote = (input.sourceQuote ?? '')
    .trim()
    .slice(0, MAX_NOTE_QUOTE_LENGTH);
  const normalizedAnswer = (input.answer ?? '')
    .trim()
    .slice(0, MAX_NOTE_ANSWER_LENGTH);
  const created: BookNote = {
    id: createId('note'),
    folderId: folder.id,
    headingId,
    type: input.type,
    content,
    sourceQuote: normalizedQuote || undefined,
    emotionMood: normalizeEmotionMood(input.type, input.emotionMood),
    location: (input.location ?? '').trim().slice(0, MAX_NOTE_LOCATION_LENGTH),
    source: 'manual',
    conceptId: input.conceptId ?? '',
    mindmapNodeIds: [...(input.mindmapNodeIds ?? [])],
    synced: false,
    createdAt: formatNowLabel(),
    ...(input.type === 'question'
      ? {
          resolved: Boolean(normalizedAnswer),
          answer: normalizedAnswer,
        }
      : {}),
    ...(input.type === 'action' ? { done: false } : {}),
    ...(input.type === 'quote' ? { starred: false } : {}),
  };
  const now = new Date().toISOString();
  updateSnapshot({
    ...snapshotCache,
    books: snapshotCache.books.map((book) =>
      book.id === bookId
        ? {
            ...book,
            notes: [created, ...book.notes],
            updatedAt: now,
          }
        : book,
    ),
  });
  return { note: created };
}

export function updateBookNote(
  bookId: string,
  noteId: string,
  input: UpdateBookNoteInput,
): NoteMutationResult {
  const target = snapshotCache.books.find((book) => book.id === bookId);
  if (!target) {
    return { error: '未找到该书籍' };
  }
  const existing = target.notes.find((item) => item.id === noteId);
  if (!existing) {
    return { error: '未找到该碎片笔记' };
  }
  const folder = target.folders.find((item) => item.id === input.folderId);
  if (!folder) {
    return { error: '未找到目标子目录' };
  }
  const content = input.content.trim();
  if (!content) {
    return { error: '碎片正文不能为空' };
  }
  if (content.length > MAX_NOTE_CONTENT_LENGTH) {
    return { error: `碎片正文请控制在 ${MAX_NOTE_CONTENT_LENGTH} 字以内` };
  }
  const headingId =
    input.headingId && folder.headings.some((h) => h.id === input.headingId)
      ? input.headingId
      : '';
  const normalizedQuote = (input.sourceQuote ?? '')
    .trim()
    .slice(0, MAX_NOTE_QUOTE_LENGTH);
  const hasAnswerInput = input.answer !== undefined;
  const normalizedAnswer = hasAnswerInput
    ? input.answer!.trim().slice(0, MAX_NOTE_ANSWER_LENGTH)
    : existing.answer;
  const nextResolved =
    input.type === 'question'
      ? hasAnswerInput && normalizedAnswer
        ? true
        : Boolean(existing.resolved)
      : existing.resolved;
  const updated: BookNote = {
    ...existing,
    folderId: folder.id,
    headingId,
    type: input.type,
    content,
    sourceQuote: normalizedQuote || undefined,
    answer: input.type === 'question' ? (normalizedAnswer ?? '') : existing.answer,
    resolved: nextResolved,
    emotionMood: normalizeEmotionMood(input.type, input.emotionMood),
    location: input.location.trim().slice(0, MAX_NOTE_LOCATION_LENGTH),
    conceptId: input.conceptId,
    mindmapNodeIds: [...input.mindmapNodeIds],
  };
  const now = new Date().toISOString();
  updateSnapshot({
    ...snapshotCache,
    books: snapshotCache.books.map((book) =>
      book.id === bookId
        ? {
            ...book,
            notes: book.notes.map((item) =>
              item.id === noteId ? updated : item,
            ),
            updatedAt: now,
          }
        : book,
    ),
  });
  return { note: updated };
}

export function deleteBookNote(bookId: string, noteId: string): void {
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
            notes: book.notes.filter((item) => item.id !== noteId),
            updatedAt: now,
          }
        : book,
    ),
  });
}

export function toggleNoteStar(bookId: string, noteId: string): boolean {
  const target = snapshotCache.books.find((book) => book.id === bookId);
  const existing = target?.notes.find((item) => item.id === noteId);
  if (!target || !existing) {
    return false;
  }
  const nextStarred = !existing.starred;
  const now = new Date().toISOString();
  updateSnapshot({
    ...snapshotCache,
    books: snapshotCache.books.map((book) =>
      book.id === bookId
        ? {
            ...book,
            notes: book.notes.map((item) =>
              item.id === noteId ? { ...item, starred: nextStarred } : item,
            ),
            updatedAt: now,
          }
        : book,
    ),
  });
  return nextStarred;
}

export function toggleNoteQuestionResolved(
  bookId: string,
  noteId: string,
): boolean {
  const target = snapshotCache.books.find((book) => book.id === bookId);
  const existing = target?.notes.find((item) => item.id === noteId);
  if (!target || !existing) {
    return false;
  }
  const nextResolved = !existing.resolved;
  const now = new Date().toISOString();
  updateSnapshot({
    ...snapshotCache,
    books: snapshotCache.books.map((book) =>
      book.id === bookId
        ? {
            ...book,
            notes: book.notes.map((item) =>
              item.id === noteId ? { ...item, resolved: nextResolved } : item,
            ),
            updatedAt: now,
          }
        : book,
    ),
  });
  return nextResolved;
}

export function updateNoteAnswer(
  bookId: string,
  noteId: string,
  rawAnswer: string,
): void {
  const target = snapshotCache.books.find((book) => book.id === bookId);
  const existing = target?.notes.find((item) => item.id === noteId);
  if (!target || !existing) {
    return;
  }
  const answer = rawAnswer.trim().slice(0, MAX_NOTE_ANSWER_LENGTH);
  const now = new Date().toISOString();
  updateSnapshot({
    ...snapshotCache,
    books: snapshotCache.books.map((book) =>
      book.id === bookId
        ? {
            ...book,
            notes: book.notes.map((item) =>
              item.id === noteId
                ? {
                    ...item,
                    answer,
                    resolved: answer ? true : item.resolved,
                  }
                : item,
            ),
            updatedAt: now,
          }
        : book,
    ),
  });
}

export function toggleNoteActionDone(bookId: string, noteId: string): boolean {
  const target = snapshotCache.books.find((book) => book.id === bookId);
  const existing = target?.notes.find((item) => item.id === noteId);
  if (!target || !existing) {
    return false;
  }
  const nextDone = !existing.done;
  const now = new Date().toISOString();
  updateSnapshot({
    ...snapshotCache,
    books: snapshotCache.books.map((book) =>
      book.id === bookId
        ? {
            ...book,
            notes: book.notes.map((item) =>
              item.id === noteId ? { ...item, done: nextDone } : item,
            ),
            updatedAt: now,
          }
        : book,
    ),
  });
  return nextDone;
}

function collectMindmapNodeIds(mindmap: MindElixirData): Set<string> {
  const ids = new Set<string>();
  const walk = (node?: MindElixirData['nodeData']) => {
    if (!node) {
      return;
    }
    if (typeof node.id === 'string' && node.id) {
      ids.add(node.id);
    }
    if (Array.isArray(node.children)) {
      for (const child of node.children) {
        walk(child);
      }
    }
  };
  walk(mindmap.nodeData);
  return ids;
}

export function updateBookMindmap(
  bookId: string,
  mindmap: MindElixirData,
): void {
  const target = snapshotCache.books.find((book) => book.id === bookId);
  if (!target) {
    return;
  }
  const validNodeIds = collectMindmapNodeIds(mindmap);
  const now = new Date().toISOString();
  updateSnapshot({
    ...snapshotCache,
    books: snapshotCache.books.map((book) =>
      book.id === bookId
        ? {
            ...book,
            mindmap: cloneMindmap(mindmap),
            notes: book.notes.map((note) => {
              const filtered = note.mindmapNodeIds.filter((id) =>
                validNodeIds.has(id),
              );
              return filtered.length === note.mindmapNodeIds.length
                ? note
                : { ...note, mindmapNodeIds: filtered };
            }),
            updatedAt: now,
          }
        : book,
    ),
  });
}

export interface MoveBookNoteOptions {
  targetNoteId?: string;
  position?: 'before' | 'after';
}

export function moveBookNoteToHeading(
  bookId: string,
  noteId: string,
  targetHeadingId: string,
  options?: MoveBookNoteOptions,
): boolean {
  const target = snapshotCache.books.find((book) => book.id === bookId);
  if (!target) {
    return false;
  }
  const fromIndex = target.notes.findIndex((item) => item.id === noteId);
  if (fromIndex === -1) {
    return false;
  }
  const existing = target.notes[fromIndex];
  const folder = target.folders.find((item) => item.id === existing.folderId);
  if (!folder) {
    return false;
  }
  if (
    targetHeadingId !== '' &&
    !folder.headings.some((heading) => heading.id === targetHeadingId)
  ) {
    return false;
  }
  const normalizedHeadingId = targetHeadingId;

  const remaining = target.notes.filter((item) => item.id !== noteId);
  const movedNote: BookNote =
    existing.headingId === normalizedHeadingId
      ? existing
      : { ...existing, headingId: normalizedHeadingId };

  let insertIndex = remaining.length;
  if (options?.targetNoteId && options.targetNoteId !== noteId) {
    const anchorIndex = remaining.findIndex(
      (item) => item.id === options.targetNoteId,
    );
    if (anchorIndex !== -1) {
      insertIndex =
        options.position === 'before' ? anchorIndex : anchorIndex + 1;
    }
  }

  const nextNotes = [
    ...remaining.slice(0, insertIndex),
    movedNote,
    ...remaining.slice(insertIndex),
  ];

  const isSameOrder =
    existing.headingId === normalizedHeadingId &&
    nextNotes.every((item, idx) => item.id === target.notes[idx]?.id);
  if (isSameOrder) {
    return false;
  }

  const now = new Date().toISOString();
  updateSnapshot({
    ...snapshotCache,
    books: snapshotCache.books.map((book) =>
      book.id === bookId
        ? {
            ...book,
            notes: nextNotes,
            updatedAt: now,
          }
        : book,
    ),
  });
  return true;
}

export function toggleBookNoteMindmapLink(
  bookId: string,
  noteId: string,
  nodeId: string,
): boolean {
  const target = snapshotCache.books.find((book) => book.id === bookId);
  if (!target || !nodeId) {
    return false;
  }
  const existing = target.notes.find((item) => item.id === noteId);
  if (!existing) {
    return false;
  }
  const isLinked = existing.mindmapNodeIds.includes(nodeId);
  const nextNodeIds = isLinked
    ? existing.mindmapNodeIds.filter((id) => id !== nodeId)
    : [...existing.mindmapNodeIds, nodeId];
  const now = new Date().toISOString();
  updateSnapshot({
    ...snapshotCache,
    books: snapshotCache.books.map((book) =>
      book.id === bookId
        ? {
            ...book,
            notes: book.notes.map((item) =>
              item.id === noteId
                ? { ...item, mindmapNodeIds: nextNodeIds }
                : item,
            ),
            updatedAt: now,
          }
        : book,
    ),
  });
  return !isLinked;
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
