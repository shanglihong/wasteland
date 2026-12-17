import React from 'react';
import type { SearchEngine } from '@/shared/config';
import { PresetBrandIcon, SiteBadgeIcon } from '@/shared/ui';

export interface EngineIconProps {
  engine: Pick<SearchEngine, 'id' | 'name' | 'searchUrlTemplate'>;
  size?: number;
}

export const EngineIcon: React.FC<EngineIconProps> = ({
  engine,
  size = 22,
}) => (
  <PresetBrandIcon
    id={engine.id}
    size={size}
    fallback={
      <SiteBadgeIcon
        name={engine.name}
        url={engine.searchUrlTemplate}
        size={size}
      />
    }
  />
);
