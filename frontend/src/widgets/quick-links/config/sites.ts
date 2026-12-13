import { WEREAD_HOME_URL } from '@/shared/config';

export type QuickLinkId = 'bilibili' | 'yhdm' | 'weread';

export interface QuickLinkItem {
  id: QuickLinkId;
  name: string;
  url: string;
}

export const QUICK_LINKS: readonly QuickLinkItem[] = [
  {
    id: 'bilibili',
    name: 'Bilibili',
    url: 'https://www.bilibili.com',
  },
  {
    id: 'yhdm',
    name: '樱花动漫',
    url: 'https://www.yinhuadm.xyz/',
  },
  {
    id: 'weread',
    name: '微信读书',
    url: WEREAD_HOME_URL,
  },
];
