export type AuthStatus = 'guest' | 'authenticated';

export interface FeishuAuthIdentity {
  provider: 'feishu';
  openId: string;
  unionId?: string;
  tenantKey?: string;
}

export interface WechatAuthIdentity {
  provider: 'wechat';
  openId: string;
  unionId?: string;
}

export type AuthIdentity = FeishuAuthIdentity | WechatAuthIdentity;

export interface User {
  id: string;
  name: string;
  avatarUrl?: string;
  email?: string;
}

export interface AuthenticatedSessionPayload {
  user: User;
  identity: AuthIdentity;
}

export type UserSession =
  | {
      status: 'guest';
      user: null;
      identity: null;
    }
  | {
      status: 'authenticated';
      user: User;
      identity: AuthIdentity;
    };
