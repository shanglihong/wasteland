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

  return (
    <div className="daily-goal-pill">
      <span className="daily-goal-head">
        <span className="daily-goal-icon" aria-hidden="true">
          <DailyGoalIcon />
        </span>
        <span className="daily-goal-label">今日目标</span>
        <span className="daily-goal-divider" aria-hidden="true" />
      </span>
      <span className="daily-goal-text">{goal.content}</span>
      <button
        type="button"
        className="daily-goal-complete"
        onClick={handleComplete}
        aria-label="完成今日目标"
      >
        <svg
          viewBox="0 0 16 16"
          fill="none"
          stroke="currentColor"
          strokeWidth="1.8"
          strokeLinecap="round"
          strokeLinejoin="round"
          aria-hidden="true"
        >
          <path d="M3.5 8.5L6.5 11.5L12.5 4.5" />
        </svg>
      </button>
    </div>
  );
};
