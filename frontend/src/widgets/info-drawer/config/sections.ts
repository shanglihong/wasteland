export type InfoSectionId = 'hot-topics' | 'reading-rank';

export interface InfoSectionConfig {
  id: InfoSectionId;
  label: string;
}

export const INFO_SECTIONS: readonly InfoSectionConfig[] = [
  {
    id: 'hot-topics',
    label: '热点',
  },
  {
    id: 'reading-rank',
    label: '阅读榜单',
  },
] as const;

export const DEFAULT_INFO_SECTION_ID: InfoSectionId = INFO_SECTIONS[0].id;
