export type SettingsSectionId = 'account' | 'weread' | 'preferences';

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
    id: 'preferences',
    label: '首页偏好',
    description:
      '自定义首页搜索栏的搜索引擎与下方常用网站快捷入口，配置随账号同步。',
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

export function resolveSettingsSectionId(
  value: string | null,
): SettingsSectionId {
  if (value === 'account' || value === 'weread' || value === 'preferences') {
    return value;
  }
  if (value === 'quick-links' || value === 'search-engines') {
    return 'preferences';
  }
  return DEFAULT_SETTINGS_SECTION;
}
