const WALLPAPER_HISTORY_COUNT = 8;

function getCompactDateDaysAgo(daysAgo: number): string {
  const target = new Date();
  target.setDate(target.getDate() - daysAgo);
  const year = target.getFullYear();
  const month = String(target.getMonth() + 1).padStart(2, '0');
  const day = String(target.getDate()).padStart(2, '0');
  return `${year}${month}${day}`;
}

function buildCnWallpaperSlotUrls(daysAgo: number): readonly string[] {
  const dateKey = getCompactDateDaysAgo(daysAgo);

  if (daysAgo === 0) {
    return [
      'https://bing.ee123.net/img/?size=1920x1080',
      'https://bing.img.run/1920x1080.php',
      'https://api.dujin.org/bing/1920.php',
      `https://api.fuchenboke.cn/api/fengjing.php?slot=${dateKey}`,
    ];
  }

  return [
    `https://bing.ee123.net/img/?date=${dateKey}&size=1920x1080`,
    `https://bing.img.run/rand_1920x1080.php?slot=${dateKey}`,
    `https://api.fuchenboke.cn/api/fengjing.php?slot=${dateKey}`,
  ];
}

function normalizeHttpUrl(raw: unknown): string | null {
  if (typeof raw !== 'string') {
    return null;
  }

  const trimmed = raw.trim();
  if (!trimmed) {
    return null;
  }

  try {
    const parsed = new URL(trimmed);
    if (parsed.protocol === 'https:' || parsed.protocol === 'http:') {
      return parsed.toString();
    }
  } catch {
    return null;
  }

  return null;
}

export function getHomeWallpaperSlots(): readonly (readonly string[])[] {
  const cnSlots: (readonly string[])[] = Array.from(
    { length: WALLPAPER_HISTORY_COUNT },
    (_, daysAgo) => buildCnWallpaperSlotUrls(daysAgo),
  );

  const customUrl = normalizeHttpUrl(import.meta.env.VITE_HOME_BG_URL);
  if (!customUrl) {
    return cnSlots;
  }

  return [[customUrl], ...cnSlots];
}
