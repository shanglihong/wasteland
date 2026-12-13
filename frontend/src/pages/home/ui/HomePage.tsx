import React from 'react';
import { FeedbackBubble } from '@/shared/ui';
import {
  useAuthRouteFeedback,
  useAuthSessionBootstrap,
} from '@/features/auth';
import { SearchBar } from '@/features/search';
import { ClockWidget } from '@/widgets/clock';
import {
  InfoDrawer,
  InfoTriggerButton,
  useInfoDrawer,
} from '@/widgets/info-drawer';
import { QuickLinksWidget } from '@/widgets/quick-links';
import { QuoteWidget } from '@/widgets/quote';
import { ReadingProgressWidget } from '@/widgets/reading-progress';
import { UserMenuWidget } from '@/widgets/user-menu';
import {
  WallpaperLayer,
  WallpaperSwitchButton,
  useDailyWallpaper,
} from '@/widgets/wallpaper';
import { WeatherWidget } from '@/widgets/weather';
import './HomePage.css';

export const HomePage: React.FC = () => {
  const authFeedback = useAuthRouteFeedback();
  useAuthSessionBootstrap();

  const wallpaper = useDailyWallpaper();
  const infoDrawer = useInfoDrawer();

  return (
    <main className="home-page">
      <WallpaperLayer
        displayedUrl={wallpaper.displayedUrl}
        pendingUrl={wallpaper.pendingUrl}
        isPendingReady={wallpaper.isPendingReady}
        hasWallpaper={wallpaper.hasWallpaper}
        pendingImgRef={wallpaper.pendingImgRef}
        handlePendingLoad={wallpaper.handlePendingLoad}
        handlePendingError={wallpaper.handlePendingError}
      />

      <header className="home-top-bar">
        <div className="home-top-left" role="group" aria-label="个人空间">
          <UserMenuWidget externalFeedback={authFeedback} />
          <ReadingProgressWidget />
        </div>

        <div className="home-top-right" role="group" aria-label="发现与环境">
          {wallpaper.errorMessage && (
            <FeedbackBubble
              message={wallpaper.errorMessage}
              tone="error"
              onClose={wallpaper.dismissError}
              className="home-wallpaper-feedback"
            />
          )}

          <InfoTriggerButton
            ref={infoDrawer.triggerRef}
            isOpen={infoDrawer.isOpen}
            controlsId={infoDrawer.drawerId}
            onClick={infoDrawer.toggle}
          />

          {wallpaper.canSwitch && (
            <WallpaperSwitchButton
              isSwitching={wallpaper.isSwitching}
              onSwitch={wallpaper.switchWallpaper}
            />
          )}
        </div>
      </header>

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

      <InfoDrawer
        id={infoDrawer.drawerId}
        isOpen={infoDrawer.isOpen}
        onClose={infoDrawer.close}
      />
    </main>
  );
};
