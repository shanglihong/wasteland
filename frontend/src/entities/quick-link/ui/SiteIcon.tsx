import React from 'react';
import type { QuickLinkItem } from '@/shared/config';
import { PresetBrandIcon, SiteBadgeIcon } from '@/shared/ui';

export interface SiteIconProps {
  site: Pick<QuickLinkItem, 'id' | 'name' | 'url'>;
  size?: number | string;
}

export const SiteIcon: React.FC<SiteIconProps> = ({ site, size = 16 }) => (
  <PresetBrandIcon
    id={site.id}
    size={size}
    fallback={<SiteBadgeIcon name={site.name} url={site.url} size={size} />}
  />
);
