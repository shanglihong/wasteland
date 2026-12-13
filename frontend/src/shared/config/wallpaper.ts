const BING_WALLPAPER_HISTORY_COUNT = 8;

function buildBingDailyWallpaperUrls(index: number): readonly string[] {
  return [
    `https://bing.biturl.top/?resolution=1920&format=image&index=${index}&mkt=zh-CN`,
    `https://bingw.jasonzeng.dev/?resolution=1920&index=${index}`,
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
  const bingSlots: (readonly string[])[] = Array.from(
    { length: BING_WALLPAPER_HISTORY_COUNT },
    (_, index) => buildBingDailyWallpaperUrls(index),
  );

  const customUrl = normalizeHttpUrl(import.meta.env.VITE_HOME_BG_URL);
  if (!customUrl) {
    return bingSlots;
  }

  return [[customUrl], ...bingSlots];
}
