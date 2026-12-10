export type AuthProvider = 'feishu' | 'wechat';

export const AUTH_PROVIDERS: readonly AuthProvider[] = ['feishu', 'wechat'];

export const AUTH_PROVIDER_LABELS: Record<AuthProvider, string> = {
  feishu: '飞书',
  wechat: '微信',
};

export function isAuthProvider(value: unknown): value is AuthProvider {
  return (
    typeof value === 'string' &&
    (AUTH_PROVIDERS as readonly string[]).includes(value)
  );
}

export function getAuthProviderLabel(provider: AuthProvider): string {
  return AUTH_PROVIDER_LABELS[provider];
}
