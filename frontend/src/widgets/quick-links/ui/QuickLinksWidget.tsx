import React from 'react';
import { QUICK_LINKS } from '../config/sites';
import { SiteIcon } from './SiteIcon';
import './QuickLinksWidget.css';

export const QuickLinksWidget: React.FC = () => {
  return (
    <nav className="quick-links-widget" aria-label="常用网站">
      <ul className="quick-links-list">
        {QUICK_LINKS.map((site) => (
          <li key={site.id} className="quick-links-item">
            <a
              className="quick-link-pill"
              href={site.url}
              target="_blank"
              rel="noopener noreferrer"
              aria-label={`打开 ${site.name}`}
            >
              <span className="quick-link-icon">
                <SiteIcon siteId={site.id} />
              </span>
              <span className="quick-link-label">{site.name}</span>
            </a>
          </li>
        ))}
      </ul>
    </nav>
  );
};
