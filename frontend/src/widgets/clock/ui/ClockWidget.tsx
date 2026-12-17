import React, { useEffect, useState } from 'react';
import './ClockWidget.css';

const WEEKDAYS = [
  '星期日',
  '星期一',
  '星期二',
  '星期三',
  '星期四',
  '星期五',
  '星期六',
] as const;

interface ClockSnapshot {
  hours: string;
  minutes: string;
  seconds: string;
  dateLabel: string;
  isoSecond: string;
}

function formatClock(now: Date): ClockSnapshot {
  const hours = String(now.getHours()).padStart(2, '0');
  const minutes = String(now.getMinutes()).padStart(2, '0');
  const seconds = String(now.getSeconds()).padStart(2, '0');
  const month = now.getMonth() + 1;
  const day = now.getDate();
  const weekday = WEEKDAYS[now.getDay()];

  return {
    hours,
    minutes,
    seconds,
    dateLabel: `${month}月${day}日 ${weekday}`,
    isoSecond: `${now.getFullYear()}-${month}-${day} ${hours}:${minutes}:${seconds}`,
  };
}

interface ClockWidgetProps {
  metaSlot?: React.ReactNode;
}

export const ClockWidget: React.FC<ClockWidgetProps> = ({ metaSlot }) => {
  const [clock, setClock] = useState<ClockSnapshot>(() =>
    formatClock(new Date()),
  );

  useEffect(() => {
    let timerId: number | undefined;

    const syncClock = () => {
      const next = formatClock(new Date());
      setClock((prev) => (prev.isoSecond === next.isoSecond ? prev : next));
    };

    const scheduleNextTick = () => {
      if (timerId !== undefined) {
        window.clearTimeout(timerId);
      }
      const delay = 1000 - (Date.now() % 1000);
      timerId = window.setTimeout(() => {
        syncClock();
        scheduleNextTick();
      }, delay);
    };

    const handleVisibilityChange = () => {
      if (document.visibilityState === 'visible') {
        syncClock();
        scheduleNextTick();
      }
    };

    scheduleNextTick();
    document.addEventListener('visibilitychange', handleVisibilityChange);

    return () => {
      if (timerId !== undefined) {
        window.clearTimeout(timerId);
      }
      document.removeEventListener('visibilitychange', handleVisibilityChange);
    };
  }, []);

  return (
    <div className="clock-widget" role="region" aria-label="当前时间">
      <time
        className="clock-time"
        dateTime={`${clock.hours}:${clock.minutes}:${clock.seconds}`}
      >
        <span>{clock.hours}</span>
        <span className="clock-colon" aria-hidden="true">
          :
        </span>
        <span>{clock.minutes}</span>
        <span className="clock-colon clock-seconds" aria-hidden="true">
          :
        </span>
        <span className="clock-seconds">{clock.seconds}</span>
      </time>
      <div className="clock-meta">
        <p className="clock-date">{clock.dateLabel}</p>
        {metaSlot}
      </div>
    </div>
  );
};
