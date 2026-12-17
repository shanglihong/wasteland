import React, { useEffect, useMemo, useState } from 'react';
import './SiteBadgeIcon.css';

export interface SiteBadgeIconProps {
  name: string;
  url: string;
  size?: number | string;
  className?: string;
}

interface BadgePalette {
  bg: string;
  border: string;
  fg: string;
}

const BADGE_PALETTES: readonly BadgePalette[] = [
  {
    bg: 'rgba(56, 189, 248, 0.16)',
    border: 'rgba(56, 189, 248, 0.34)',
    fg: '#bae6fd',
  },
  {
    bg: 'rgba(129, 140, 248, 0.18)',
    border: 'rgba(129, 140, 248, 0.34)',
    fg: '#c7d2fe',
  },
  {
    bg: 'rgba(52, 211, 153, 0.16)',
    border: 'rgba(52, 211, 153, 0.34)',
    fg: '#a7f3d0',
  },
  {
    bg: 'rgba(251, 191, 36, 0.16)',
    border: 'rgba(251, 191, 36, 0.34)',
    fg: '#fde68a',
  },
  {
    bg: 'rgba(251, 113, 133, 0.16)',
    border: 'rgba(251, 113, 133, 0.34)',
    fg: '#fecdd3',
  },
  {
    bg: 'rgba(192, 132, 252, 0.16)',
    border: 'rgba(192, 132, 252, 0.34)',
    fg: '#e9d5ff',
  },
  {
    bg: 'rgba(45, 212, 191, 0.16)',
    border: 'rgba(45, 212, 191, 0.34)',
    fg: '#99f6e4',
  },
];

function extractOriginInfo(rawUrl: string): {
  faviconUrl: string | null;
  hostname: string;
} {
  const sanitized = rawUrl.trim();
  if (!sanitized) {
    return { faviconUrl: null, hostname: '' };
  }
  try {
    const parsed = new URL(sanitized);
    if (
      (parsed.protocol !== 'http:' && parsed.protocol !== 'https:') ||
      !parsed.hostname
    ) {
      return { faviconUrl: null, hostname: '' };
    }
    return {
      faviconUrl: `${parsed.origin}/favicon.ico`,
      hostname: parsed.hostname.toLowerCase(),
    };
  } catch {
    return { faviconUrl: null, hostname: '' };
  }
}

function hashSeed(seed: string): number {
  let hash = 0;
  for (let i = 0; i < seed.length; i += 1) {
    hash = (hash * 31 + seed.charCodeAt(i)) | 0;
  }
  return Math.abs(hash);
}

function getFallbackLetter(name: string, hostname: string): string {
  const trimmedName = name.trim();
  const source = trimmedName || hostname.replace(/^www\./, '');
  if (!source) {
    return '?';
  }
  const firstChar = Array.from(source)[0] ?? '?';
  return firstChar.toUpperCase();
}

export const SiteBadgeIcon: React.FC<SiteBadgeIconProps> = ({
  name,
  url,
  size = 18,
  className,
}) => {
  const { faviconUrl, hostname } = useMemo(() => extractOriginInfo(url), [url]);
  const [status, setStatus] = useState<'loading' | 'loaded' | 'failed'>(() =>
    faviconUrl ? 'loading' : 'failed',
  );

  useEffect(() => {
    setStatus(faviconUrl ? 'loading' : 'failed');
  }, [faviconUrl]);

  const palette = useMemo(() => {
    const seed = hostname || name.trim().toLowerCase() || 'site';
    return BADGE_PALETTES[hashSeed(seed) % BADGE_PALETTES.length];
  }, [hostname, name]);

  const letter = useMemo(
    () => getFallbackLetter(name, hostname),
    [name, hostname],
  );

  const hasFavicon = Boolean(faviconUrl) && status === 'loaded';

  const resolvedSize = typeof size === 'number' ? `${size}px` : size;

  const style = {
    '--site-badge-size': resolvedSize,
    '--site-badge-bg': palette.bg,
    '--site-badge-border': palette.border,
    '--site-badge-fg': palette.fg,
  } as React.CSSProperties;

  return (
    <span
      className={`site-badge-icon${hasFavicon ? ' has-favicon' : ''}${className ? ` ${className}` : ''}`}
      style={style}
      aria-hidden="true"
    >
      <span className="site-badge-letter">{letter}</span>
      {faviconUrl && status !== 'failed' && (
        <img
          key={faviconUrl}
          src={faviconUrl}
          alt=""
          className="site-badge-favicon"
          loading="lazy"
          decoding="async"
          referrerPolicy="no-referrer"
          onLoad={(event) => {
            const img = event.currentTarget;
            if (img.naturalWidth > 0 && img.naturalHeight > 0) {
              setStatus('loaded');
            } else {
              setStatus('failed');
            }
          }}
          onError={() => {
            setStatus('failed');
          }}
        />
      )}
    </span>
  );
};
