import type { LanFileTransfer } from '../model/types';

export const MAX_FILE_SIZE_BYTES = 500 * 1024 * 1024; // 500MB
export const MAX_TEXT_MESSAGE_BYTES = 64 * 1024; // 64KB

const ROOM_CODE_ALPHABET = 'ABCDEFGHJKLMNPQRSTUVWXYZ23456789';
const ROOM_CODE_PATTERN = /^[A-Z0-9]{6}$/;

export function normalizeRoomCode(raw: string): string {
  return raw.trim().toUpperCase();
}

export function isValidRoomCode(raw: string): boolean {
  return ROOM_CODE_PATTERN.test(normalizeRoomCode(raw));
}

export function generateRoomCode(): string {
  let code = '';
  for (let i = 0; i < 6; i += 1) {
    const idx = Math.floor(Math.random() * ROOM_CODE_ALPHABET.length);
    code += ROOM_CODE_ALPHABET[idx];
  }
  return code;
}

export function formatFileSize(bytes: number): string {
  if (!Number.isFinite(bytes) || bytes <= 0) {
    return '0 B';
  }
  const units = ['B', 'KB', 'MB', 'GB'];
  let value = bytes;
  let unitIndex = 0;
  while (value >= 1024 && unitIndex < units.length - 1) {
    value /= 1024;
    unitIndex += 1;
  }
  const fixed = unitIndex === 0 ? 0 : value >= 100 ? 0 : 1;
  return `${value.toFixed(fixed)} ${units[unitIndex]}`;
}

export function formatSpeed(bytesPerSec: number): string {
  if (!Number.isFinite(bytesPerSec) || bytesPerSec <= 0) {
    return '--';
  }
  return `${formatFileSize(bytesPerSec)}/s`;
}

export function formatTimeShort(iso: string): string {
  const date = new Date(iso);
  if (Number.isNaN(date.getTime())) {
    return '';
  }
  const hours = String(date.getHours()).padStart(2, '0');
  const minutes = String(date.getMinutes()).padStart(2, '0');
  return `${hours}:${minutes}`;
}

export function detectLocalDevice(): {
  deviceLabel: string;
  deviceType: 'desktop' | 'mobile' | 'tablet';
} {
  if (typeof navigator === 'undefined') {
    return { deviceLabel: 'Web 浏览器', deviceType: 'desktop' };
  }
  const ua = navigator.userAgent;
  let os = 'Desktop';
  let deviceType: 'desktop' | 'mobile' | 'tablet' = 'desktop';

  if (/iPad|Tablet/i.test(ua)) {
    os = 'iPadOS';
    deviceType = 'tablet';
  } else if (/iPhone/i.test(ua)) {
    os = 'iOS';
    deviceType = 'mobile';
  } else if (/Android/i.test(ua)) {
    os = 'Android';
    deviceType = /Mobile/i.test(ua) ? 'mobile' : 'tablet';
  } else if (/Mac OS X/i.test(ua)) {
    os = 'macOS';
  } else if (/Windows/i.test(ua)) {
    os = 'Windows';
  } else if (/Linux/i.test(ua)) {
    os = 'Linux';
  }

  let browser = 'Browser';
  if (/Edg\//i.test(ua)) {
    browser = 'Edge';
  } else if (/Chrome\//i.test(ua)) {
    browser = 'Chrome';
  } else if (/Safari\//i.test(ua)) {
    browser = 'Safari';
  } else if (/Firefox\//i.test(ua)) {
    browser = 'Firefox';
  }

  return { deviceLabel: `${browser} · ${os}`, deviceType };
}

export function getTransferProgress(item: LanFileTransfer): number {
  if (item.status === 'completed') {
    return 100;
  }
  if (item.size <= 0) {
    return item.status === 'transferring' ? 100 : 0;
  }
  return Math.min(100, Math.round((item.transferredBytes / item.size) * 100));
}

export function getTransferStatusLabel(item: LanFileTransfer): string {
  switch (item.status) {
    case 'pending_confirm':
      return '等待接收确认';
    case 'transferring':
      return `${getTransferProgress(item)}% · ${formatSpeed(item.speedBytesPerSec)}`;
    case 'completed':
      return item.direction === 'outgoing' ? '已发送' : '已接收';
    case 'rejected':
      return '已拒绝';
    case 'cancelled':
      return '已取消';
  }
}
