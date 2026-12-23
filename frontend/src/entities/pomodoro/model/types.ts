export type PomodoroStatus = 'idle' | 'running' | 'paused';

export type PomodoroSession =
  | {
      status: 'running';
      totalSeconds: number;
      endAt: number;
    }
  | {
      status: 'paused';
      totalSeconds: number;
      remainingSeconds: number;
    };

export interface PomodoroState {
  status: PomodoroStatus;
  totalSeconds: number;
  remainingSeconds: number;
  /** 专注进度，范围 0 ~ 1（开始为 0，完成为 1） */
  progress: number;
  /** 是否开启完成声音提醒 */
  soundEnabled: boolean;
}
