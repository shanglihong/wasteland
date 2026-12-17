import {
  DEFAULT_QUICK_LINKS,
  type BuiltinQuickLinkId,
} from '@/shared/config';

export { DEFAULT_QUICK_LINKS };

export function isBuiltinQuickLinkId(
  value: string,
): value is BuiltinQuickLinkId {
  return value === 'bilibili' || value === 'yhdm' || value === 'weread';
}

export function getQuickLinkHostname(rawUrl: string): string {
  try {
    const parsed = new URL(rawUrl);
    return parsed.hostname.replace(/^www\./, '');
  } catch {
    return rawUrl;
  }
}
