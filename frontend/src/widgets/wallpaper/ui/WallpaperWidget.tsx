import React from 'react';
import { FeedbackBubble } from '@/shared/ui';
import { useDailyWallpaper } from '../model/useDailyWallpaper';
import './WallpaperWidget.css';

export const WallpaperWidget: React.FC = () => {
  const {
    displayedUrl,
    pendingUrl,
    isPendingReady,
    hasWallpaper,
    isSwitching,
    canSwitch,
    errorMessage,
    pendingImgRef,
    handlePendingLoad,
    handlePendingError,
    switchWallpaper,
    dismissError,
  } = useDailyWallpaper();

  return (
    <>
      <div className="wallpaper-layer" aria-hidden="true">
        {displayedUrl && (
          <img
            src={displayedUrl}
            alt=""
            className="wallpaper-image wallpaper-image--current"
            referrerPolicy="no-referrer"
            decoding="async"
          />
        )}
        {pendingUrl && (
          <img
            ref={pendingImgRef}
            key={pendingUrl}
            src={pendingUrl}
            alt=""
            className={`wallpaper-image wallpaper-image--incoming${isPendingReady ? ' wallpaper-image--loaded' : ''}`}
            referrerPolicy="no-referrer"
            decoding="async"
            onLoad={handlePendingLoad}
            onError={handlePendingError}
          />
        )}
        <div
          className={`wallpaper-scrim${hasWallpaper ? ' wallpaper-scrim--active' : ''}`}
        />
      </div>

      {canSwitch && (
        <div className="wallpaper-controls">
          {errorMessage && (
            <FeedbackBubble
              message={errorMessage}
              tone="error"
              onClose={dismissError}
              className="wallpaper-feedback"
            />
          )}
          <button
            type="button"
            className={`wallpaper-switch-btn${isSwitching ? ' is-switching' : ''}`}
            onClick={switchWallpaper}
            disabled={isSwitching}
            aria-label={isSwitching ? '正在切换壁纸' : '切换壁纸'}
            aria-busy={isSwitching}
            title={isSwitching ? '正在切换壁纸...' : '切换壁纸'}
          >
            <svg
              className="wallpaper-switch-icon"
              width="18"
              height="18"
              viewBox="0 0 24 24"
              fill="none"
              aria-hidden="true"
            >
              <path
                d="M20 11A8 8 0 0 0 6.34 5.34L4 7.5M4 7.5V3.5M4 7.5H8"
                stroke="currentColor"
                strokeWidth="1.75"
                strokeLinecap="round"
                strokeLinejoin="round"
              />
              <path
                d="M4 13A8 8 0 0 0 17.66 18.66L20 16.5M20 16.5V20.5M20 16.5H16"
                stroke="currentColor"
                strokeWidth="1.75"
                strokeLinecap="round"
                strokeLinejoin="round"
              />
            </svg>
          </button>
        </div>
      )}
    </>
  );
};
