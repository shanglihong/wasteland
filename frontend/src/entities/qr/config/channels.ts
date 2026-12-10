import { getAuthProviderLabel, type AuthProvider } from '@/shared/config';
import type { QrChannel } from '../model/types';

export const DEFAULT_QR_PROVIDER: AuthProvider = 'feishu';

const FEISHU_QR_CHANNEL: QrChannel = {
  provider: 'feishu',
  label: getAuthProviderLabel('feishu'),
  available: true,
  hint: '请打开手机飞书 App，使用扫一扫完成授权',
};

const WECHAT_QR_CHANNEL: QrChannel = {
  provider: 'wechat',
  label: getAuthProviderLabel('wechat'),
  available: false,
  badge: '敬请期待',
  hint: '当前已接入飞书扫码，微信登录将在后续版本开放。',
};

export const QR_CHANNELS: readonly QrChannel[] = [
  FEISHU_QR_CHANNEL,
  WECHAT_QR_CHANNEL,
];

export function getQrChannel(provider: AuthProvider): QrChannel {
  return (
    QR_CHANNELS.find((channel) => channel.provider === provider) ??
    FEISHU_QR_CHANNEL
  );
}
