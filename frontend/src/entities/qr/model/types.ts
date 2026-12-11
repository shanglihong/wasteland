import type { AuthProvider } from '@/shared/config';

export interface QrChannel {
  provider: AuthProvider;
  label: string;
  available: boolean;
  badge?: string;
  hint: string;
}

export type QrCodeStatus =
  | 'idle'
  | 'loading'
  | 'ready'
  | 'scanned'
  | 'expired'
  | 'unconfigured'
  | 'error';

export interface FeishuQrPayload {
  provider: 'feishu';
  mode: 'sdk';
  gotoUrl: string;
  width: number;
  height: number;
}

export type FeishuAuthorizeResult =
  | { ok: true; gotoUrl: string }
  | { ok: false; reason: 'unconfigured' }
  | { ok: false; reason: 'error'; message: string };

export type FeishuAuthorizeLoader = (
  signal?: AbortSignal,
) => Promise<FeishuAuthorizeResult>;

export interface WechatQrPayload {
  provider: 'wechat';
  mode: 'sdk' | 'image';
  qrImageUrl?: string;
  width: number;
  height: number;
}

export type QrCodePayload = FeishuQrPayload | WechatQrPayload;

export type QrCodeEntity =
  | {
      provider: AuthProvider;
      status: 'idle' | 'unconfigured' | 'expired';
      payload: null;
    }
  | {
      provider: AuthProvider;
      status: 'loading';
      payload: QrCodePayload | null;
    }
  | {
      provider: AuthProvider;
      status: 'ready' | 'scanned';
      payload: QrCodePayload;
    }
  | {
      provider: AuthProvider;
      status: 'error';
      payload: null;
      errorMessage: string;
    };
