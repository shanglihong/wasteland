import React from 'react';
import {
  useAuthRouteFeedback,
  useAuthSessionBootstrap,
} from '@/features/auth';
import { SearchBar } from '@/features/search';
import { ClockWidget } from '@/widgets/clock';
import { QuickLinksWidget } from '@/widgets/quick-links';
import { QuoteWidget } from '@/widgets/quote';
import { UserMenuWidget } from '@/widgets/user-menu';
import { WallpaperWidget } from '@/widgets/wallpaper';
import { WeatherWidget } from '@/widgets/weather';
import './HomePage.css';

export const HomePage: React.FC = () => {
  const authFeedback = useAuthRouteFeedback();
  useAuthSessionBootstrap();

  return (
    <main className="home-page">
      <WallpaperWidget />

      <div className="home-top-bar">
        <UserMenuWidget externalFeedback={authFeedback} />
      </div>

      <section className="home-search-stage" aria-label="搜索区域">
        <ClockWidget metaSlot={<WeatherWidget />} />
        <div className="home-search-group">
          <SearchBar />
          <QuickLinksWidget />
        </div>
      </section>

      <footer className="home-footer" aria-label="关于自由的句子">
        <QuoteWidget />
      </footer>
    </main>
  );
};
