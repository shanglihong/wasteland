import React from 'react';
import { DailyGoalIcon, toast } from '@/shared/ui';
import { completeDailyGoal, useDailyGoal } from '@/entities/daily-goal';
import './DailyGoalWidget.css';

export const DailyGoalWidget: React.FC = () => {
  const goal = useDailyGoal();

  if (!goal) {
    return null;
  }

  const handleComplete = () => {
    completeDailyGoal();
    toast.success('已完成');
  };

  const handleKeyDown = (event: React.KeyboardEvent<HTMLButtonElement>) => {
    if (event.key === 'Enter' || event.key === ' ') {
      event.preventDefault();
      handleComplete();
    }
  };

  return (
    <button
      type="button"
      className="daily-goal-pill"
      onDoubleClick={handleComplete}
      onKeyDown={handleKeyDown}
      aria-label={`今日目标：${goal.content}，双击标记完成`}
    >
      <span className="daily-goal-head">
        <span className="daily-goal-icon" aria-hidden="true">
          <DailyGoalIcon />
        </span>
        <span className="daily-goal-label">今日目标</span>
        <span className="daily-goal-divider" aria-hidden="true" />
      </span>
      <span className="daily-goal-text">{goal.content}</span>
    </button>
  );
};
