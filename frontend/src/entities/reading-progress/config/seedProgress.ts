import { buildWeReadContinueUrl } from '../lib/stagnation';
import type { ReadingProgressItem } from '../model/types';

type RawReadingProgressItem = Omit<ReadingProgressItem, 'url'>;

const SEED_ITEMS_RAW: readonly RawReadingProgressItem[] = [
  {
    id: 'rp-1',
    title: '置身事内：中国政府与经济发展',
    progress: 68,
    daysSinceLastRead: 0,
  },
  {
    id: 'rp-2',
    title: '食南之徒',
    progress: 42,
    daysSinceLastRead: 4,
  },
  {
    id: 'rp-3',
    title: '芯片战争：世界最关键技术的争夺战',
    progress: 24,
    daysSinceLastRead: 9,
  },
];

export const SEED_READING_PROGRESS_ITEMS: readonly ReadingProgressItem[] =
  SEED_ITEMS_RAW.map((item) => ({
    ...item,
    url: buildWeReadContinueUrl(item.title),
  }));
