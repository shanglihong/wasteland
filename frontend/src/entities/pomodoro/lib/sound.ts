type AudioContextConstructor = typeof AudioContext;

let sharedAudioContext: AudioContext | null = null;
let audioUnlocked = false;

function getAudioContextConstructor(): AudioContextConstructor | null {
  if (typeof window === 'undefined') {
    return null;
  }
  const webkitCtor = (
    window as unknown as { webkitAudioContext?: AudioContextConstructor }
  ).webkitAudioContext;
  return window.AudioContext ?? webkitCtor ?? null;
}

function getSharedAudioContext(): AudioContext | null {
  if (sharedAudioContext && sharedAudioContext.state !== 'closed') {
    return sharedAudioContext;
  }
  const Ctor = getAudioContextConstructor();
  if (!Ctor) {
    return null;
  }
  try {
    sharedAudioContext = new Ctor();
    audioUnlocked = false;
    return sharedAudioContext;
  } catch {
    return null;
  }
}

/**
 * 在用户手势交互（点击、按键）中同步预解锁单例 AudioContext，
 * 避免倒计时结束后在异步定时器回调中发声被浏览器自动播放策略静音。
 */
export function unlockPomodoroAudio(): void {
  const context = getSharedAudioContext();
  if (!context) {
    return;
  }

  try {
    if (context.state === 'suspended') {
      void context.resume().catch(() => {});
    }

    if (!audioUnlocked) {
      const buffer = context.createBuffer(1, 1, 22050);
      const source = context.createBufferSource();
      source.buffer = buffer;
      source.connect(context.destination);
      source.start(0);
      audioUnlocked = true;
    }
  } catch {
    // 忽略音频策略拦截或环境异常
  }
}

function scheduleChimeTone(
  context: AudioContext,
  frequency: number,
  startTime: number,
  duration: number,
  peakGain: number,
): void {
  const masterGain = context.createGain();
  masterGain.gain.setValueAtTime(0.0001, startTime);
  masterGain.gain.linearRampToValueAtTime(peakGain, startTime + 0.018);
  masterGain.gain.exponentialRampToValueAtTime(0.0001, startTime + duration);
  masterGain.connect(context.destination);

  // 基音（温暖圆润的正弦波）
  const fundamental = context.createOscillator();
  fundamental.type = 'sine';
  fundamental.frequency.setValueAtTime(frequency, startTime);
  fundamental.connect(masterGain);

  // 柔和二次泛音（增加风铃通透度与辨识度）
  const harmonic = context.createOscillator();
  const harmonicGain = context.createGain();
  harmonic.type = 'triangle';
  harmonic.frequency.setValueAtTime(frequency * 2, startTime);
  harmonicGain.gain.setValueAtTime(0.16, startTime);
  harmonic.connect(harmonicGain);
  harmonicGain.connect(masterGain);

  fundamental.start(startTime);
  harmonic.start(startTime);
  fundamental.stop(startTime + duration + 0.03);
  harmonic.stop(startTime + duration + 0.03);
}

function runWithRunningContext(play: (context: AudioContext) => void): void {
  const context = getSharedAudioContext();
  if (!context) {
    return;
  }

  const invoke = () => {
    try {
      play(context);
    } catch {
      // 忽略播放异常
    }
  };

  if (context.state === 'suspended') {
    void context
      .resume()
      .then(invoke)
      .catch(() => {});
    return;
  }

  invoke();
}

/**
 * 番茄钟完成提示音：温暖清晰的双轮风铃和弦（总时长约 2.8 秒）。
 */
export function playPomodoroCompleteSound(): void {
  runWithRunningContext((context) => {
    const now = context.currentTime + 0.02;
    const notes = [
      // 第一轮：C5 -> E5 -> G5
      { frequency: 523.25, offset: 0, duration: 0.58, gain: 0.22 },
      { frequency: 659.25, offset: 0.19, duration: 0.62, gain: 0.24 },
      { frequency: 783.99, offset: 0.38, duration: 0.85, gain: 0.26 },
      // 第二轮：C5 -> E5 -> C6（温暖收尾，提升提醒明确度）
      { frequency: 523.25, offset: 1.18, duration: 0.58, gain: 0.22 },
      { frequency: 659.25, offset: 1.37, duration: 0.62, gain: 0.24 },
      { frequency: 1046.5, offset: 1.56, duration: 1.15, gain: 0.25 },
    ];

    for (const note of notes) {
      scheduleChimeTone(
        context,
        note.frequency,
        now + note.offset,
        note.duration,
        note.gain,
      );
    }
  });
}

/**
 * 开启提示音开关时的轻柔确认试听音。
 */
export function playPomodoroPreviewSound(): void {
  runWithRunningContext((context) => {
    const now = context.currentTime + 0.01;
    scheduleChimeTone(context, 783.99, now, 0.42, 0.16);
  });
}
