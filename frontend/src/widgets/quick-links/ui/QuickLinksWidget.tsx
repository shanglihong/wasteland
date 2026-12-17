import React from 'react';
import { useSelector } from 'react-redux';
import { SiteIcon } from '@/entities/quick-link';
import { selectEffectiveQuickLinks } from '@/entities/user';
import './QuickLinksWidget.css';

export const QuickLinksWidget: React.FC = () => {
  const quickLinks = useSelector(selectEffectiveQuickLinks);

  if (quickLinks.length === 0) {
    return null;
  }

  return (
    <nav className="quick-links-widget" aria-label="常用网站">
      <ul className="quick-links-list">
        {quickLinks.map((site) => (
          <li key={site.id} className="quick-links-item">
            <a
              className="quick-link-pill"
              href={site.url}
              target="_blank"
              rel="noopener noreferrer"
              aria-label={`打开 ${site.name}`}
            >
              <span className="quick-link-icon">
                <SiteIcon site={site} size="var(--icon-md)" />
              </span>
              <span className="quick-link-label">{site.name}</span>
            </a>
          </li>
        ))}
      </ul>
    </nav>
  );
};
