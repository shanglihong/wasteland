import React, { useMemo } from 'react';
import { useSelector } from 'react-redux';
import { useNavigate } from 'react-router-dom';
import {
  DailyGoalIcon,
  FeedbackBubble,
  LanTransferIcon,
  PomodoroIcon,
  ScratchNoteIcon,
  toast,
} from '@/shared/ui';
import { setDailyGoal } from '@/entities/daily-goal';
import {
  DEFAULT_POMODORO_MINUTES,
  MAX_POMODORO_MINUTES,
  MIN_POMODORO_MINUTES,
  parsePomodoroMinutes,
  startPomodoro,
} from '@/entities/pomodoro';
import { addScratchNote } from '@/entities/scratch-note';
import { selectCurrentUser, selectIsWeReadBound } from '@/entities/user';
import { useAuthRouteFeedback } from '@/features/auth';
import { SearchBar, type SearchCommand } from '@/features/search';
import { ClockWidget } from '@/widgets/clock';
import { DailyGoalWidget } from '@/widgets/daily-goal';
import {
  InfoDrawer,
  InfoTriggerButton,
  useInfoDrawer,
} from '@/widgets/info-drawer';
import { PomodoroWidget } from '@/widgets/pomodoro';
import { QuickLinksWidget } from '@/widgets/quick-links';
import { QuoteWidget } from '@/widgets/quote';
import { ReadingProgressWidget } from '@/widgets/reading-progress';
import {
  ScratchNotesDrawer,
  ScratchNotesTriggerButton,
  useScratchNotesDrawer,
} from '@/widgets/scratch-notes';
import { UserMenuWidget } from '@/widgets/user-menu';
import {
  WallpaperLayer,
  WallpaperSwitchButton,
  useDailyWallpaper,
} from '@/widgets/wallpaper';
import { WeatherWidget } from '@/widgets/weather';
import './HomePage.css';

export const HomePage: React.FC = () => {
  const navigate = useNavigate();
  const authFeedback = useAuthRouteFeedback();

  const currentUser = useSelector(selectCurrentUser);
  const isWeReadBound = useSelector(selectIsWeReadBound);

  const wallpaper = useDailyWallpaper();
  const infoDrawer = useInfoDrawer();
  const scratchNotesDrawer = useScratchNotesDrawer();

  const handleToggleScratchNotes = () => {
    if (!scratchNotesDrawer.isOpen && infoDrawer.isOpen) {
      infoDrawer.close(false);
    }
    scratchNotesDrawer.toggle();
  };

  const handleToggleInfoDrawer = () => {
    if (!infoDrawer.isOpen && scratchNotesDrawer.isOpen) {
      scratchNotesDrawer.close(false);
    }
    infoDrawer.toggle();
  };

  const searchCommands = useMemo<readonly SearchCommand[]>(() => {
    const launchPomodoro = (minutes: number) => {
      if (infoDrawer.isOpen) {
        infoDrawer.close(false);
      }
      if (scratchNotesDrawer.isOpen) {
        scratchNotesDrawer.close(false);
      }
      if (startPomodoro(minutes)) {
        toast.success(`已开启 ${minutes} 分钟专注`);
      }
    };

    return [
      {
        id: 'scratch-note',
        kind: 'input',
        trigger: '/n',
        aliases: ['/note'],
        label: '闪念',
        description: '记下想法或链接',
        placeholder: '记下想法或链接...',
        submitLabel: '存入闪念盒',
        ariaLabel: '闪念录入',
        multiline: true,
        icon: <ScratchNoteIcon />,
        onSubmit: (value) => {
          const created = addScratchNote(value);
          if (created) {
            toast.success('已存入');
          }
        },
        onEmptySubmit: () => {
          if (infoDrawer.isOpen) {
            infoDrawer.close(false);
          }
          scratchNotesDrawer.open();
        },
      },
      {
        id: 'daily-goal',
        kind: 'input',
        trigger: '/t',
        aliases: ['/today', '/goal'],
        label: '今日目标',
        description: '设定今日核心目标',
        placeholder: '写下今日目标...',
        submitLabel: '设定今日目标',
        ariaLabel: '设定今日目标',
        multiline: false,
        icon: <DailyGoalIcon />,
        onSubmit: (value) => {
          const next = setDailyGoal(value);
          if (next) {
            toast.success('已设定');
          }
        },
      },
      {
        id: 'pomodoro',
        kind: 'input',
        trigger: '/f',
        aliases: ['/focus', '/pomo'],
        label: '番茄钟',
        description: '开启专注倒计时',
        placeholder: '输入分钟数，默认 25',
        submitLabel: '开启番茄钟',
        ariaLabel: '开启番茄钟',
        multiline: false,
        icon: <PomodoroIcon />,
        onSubmit: (value) => {
          const minutes = parsePomodoroMinutes(value);
          if (minutes === null) {
            toast.error(
              `请输入 ${MIN_POMODORO_MINUTES}~${MAX_POMODORO_MINUTES} 分钟`,
            );
            return;
          }
          launchPomodoro(minutes);
        },
        onEmptySubmit: () => {
          launchPomodoro(DEFAULT_POMODORO_MINUTES);
        },
      },
      {
        id: 'lan-transfer',
        kind: 'action',
        trigger: '/x',
        aliases: ['/lan', '/send', '/file'],
        label: '文件互传',
        description: '局域网传文件与文本',
        ariaLabel: '打开局域网互传',
        icon: <LanTransferIcon />,
        onExecute: () => {
          if (infoDrawer.isOpen) {
            infoDrawer.close(false);
          }
          if (scratchNotesDrawer.isOpen) {
            scratchNotesDrawer.close(false);
          }
          navigate('/lan-transfer');
        },
      },
    ];
  }, [
    infoDrawer.isOpen,
    infoDrawer.close,
    navigate,
    scratchNotesDrawer.isOpen,
    scratchNotesDrawer.close,
    scratchNotesDrawer.open,
  ]);

  return (
    <main className="home-page">
      <h1 className="sr-only">Wasteland 起始页</h1>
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
          <UserMenuWidget
            externalFeedback={authFeedback}
            onOpenReading={() => navigate('/reading')}
            onOpenSettings={() =>
              navigate(isWeReadBound ? '/settings' : '/settings?tab=weread')
            }
          />
          {currentUser !== null && isWeReadBound && (
            <ReadingProgressWidget onOpenShelf={() => navigate('/reading')} />
          )}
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
            onClick={handleToggleInfoDrawer}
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
          <SearchBar commands={searchCommands} />
          <QuickLinksWidget />
        </div>
      </section>

      <div className="home-bottom-left" role="group" aria-label="轻量工具">
        <DailyGoalWidget />
        <div className="home-bottom-left-tools">
          <ScratchNotesTriggerButton
            ref={scratchNotesDrawer.triggerRef}
            isOpen={scratchNotesDrawer.isOpen}
            controlsId={scratchNotesDrawer.drawerId}
            onClick={handleToggleScratchNotes}
          />
          <PomodoroWidget />
        </div>
      </div>

      <footer className="home-footer" aria-label="关于自由的句子">
        <QuoteWidget />
      </footer>

      <ScratchNotesDrawer
        id={scratchNotesDrawer.drawerId}
        isOpen={scratchNotesDrawer.isOpen}
        onClose={scratchNotesDrawer.close}
      />

      <InfoDrawer
        id={infoDrawer.drawerId}
        isOpen={infoDrawer.isOpen}
        onClose={infoDrawer.close}
      />
    </main>
  );
};
