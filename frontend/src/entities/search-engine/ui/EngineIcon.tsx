import React from 'react';
import {
  replaceSearchQueryPlaceholder,
  type SearchEngine,
} from '@/shared/config';
import { PresetBrandIcon, SiteBadgeIcon } from '@/shared/ui';

export interface EngineIconProps {
  engine: Pick<SearchEngine, 'id' | 'name' | 'searchUrlTemplate'>;
  size?: number | string;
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
        url={replaceSearchQueryPlaceholder(engine.searchUrlTemplate, 'query')}
        size={size}
      />
    }
  />
);
