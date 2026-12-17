export type SettingsSectionId =
  | 'account'
  | 'weread'
  | 'search-engines'
  | 'quick-links';

export interface SettingsSection {
  id: SettingsSectionId;
  label: string;
  description: string;
  group: 'personal' | 'preferences';
}

export interface IndexedSettingsSection extends SettingsSection {
  index: number;
}

export interface SettingsNavGroup {
  id: 'personal' | 'preferences';
  label: string;
  sections: readonly IndexedSettingsSection[];
}

export const DEFAULT_SETTINGS_SECTION: SettingsSectionId = 'account';

export const SETTINGS_SECTIONS: readonly SettingsSection[] = [
  {
    id: 'account',
    label: '账号',
    description: '查看当前登录账号的基本资料与会话状态。',
    group: 'personal',
  },
  {
    id: 'weread',
    label: '微信读书',
    description:
      '配置微信读书 Skill 密钥后，首页左上角将展示个人阅读进度。进度每小时定时同步一次，绑定或更换后不会立即更新。',
    group: 'preferences',
  },
  {
    id: 'search-engines',
    label: '搜索引擎',
    description:
      '自定义首页搜索栏的搜索引擎列表、搜索链接模板与排序，列表首位将作为默认搜索引擎。',
    group: 'preferences',
  },
  {
    id: 'quick-links',
    label: '快捷入口',
    description: '自定义首页搜索栏下方的常用网站名称、链接与展示顺序，配置随账号同步。',
    group: 'preferences',
  },
];

const GROUP_LABELS: ReadonlyArray<{
  id: 'personal' | 'preferences';
  label: string;
}> = [
  { id: 'personal', label: '个人' },
  { id: 'preferences', label: '集成与偏好' },
];

const INDEXED_SECTIONS: readonly IndexedSettingsSection[] = SETTINGS_SECTIONS.map(
  (section, index) => ({
    ...section,
    index,
  }),
);

export const SETTINGS_NAV_GROUPS: readonly SettingsNavGroup[] =
  GROUP_LABELS.map((group) => ({
    ...group,
    sections: INDEXED_SECTIONS.filter((section) => section.group === group.id),
  }));

export function isSettingsSectionId(
  value: string | null,
): value is SettingsSectionId {
  return (
    value === 'account' ||
    value === 'weread' ||
    value === 'search-engines' ||
    value === 'quick-links'
  );
}
