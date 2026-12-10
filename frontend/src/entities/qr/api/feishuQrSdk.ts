import type { FeishuQrPayload } from '../model/types';

export const FEISHU_CALLBACK_PATH = '/auth/lark/callback';

const FEISHU_QR_SDK_URL =
  'https://lf-package-cn.feishucdn.com/obj/feishu-static/lark/passport/qrcode/LarkSSOSDKWebQRCode-1.0.3.js';

const FEISHU_QR_SIZE = 300;
const FEISHU_QR_SDK_TIMEOUT_MS = 10_000;

const DEFAULT_FEISHU_OAUTH_BASE_URL =
  'https://passport.feishu.cn/suite/passport/oauth/authorize';

const FEISHU_OAUTH_STATE_STORAGE_KEY = 'wasteland:feishu-oauth-state';
const FEISHU_OAUTH_STATE_TTL_MS = 10 * 60 * 1000;

interface FeishuQrLoginOptions {
  id: string;
  goto: string;
  width?: string;
  height?: string;
  style?: string;
}

export interface FeishuQrLoginInstance {
  matchOrigin: (origin: string) => boolean;
  matchData: (data: unknown) => boolean;
}

type FeishuQrLoginFactory = (
  options: FeishuQrLoginOptions,
) => FeishuQrLoginInstance;

export type FeishuQrPayloadResult =
  | { ok: true; payload: FeishuQrPayload }
  | { ok: false; reason: 'unconfigured' }
  | { ok: false; reason: 'invalid_config'; message: string };

interface StoredFeishuOAuthState {
  state: string;
  redirectUri: string;
  createdAt: number;
}

export type FeishuStateVerifyResult =
  | { ok: true; redirectUri: string }
  | { ok: false; reason: 'missing' | 'expired' | 'mismatch'; message: string };

declare global {
  interface Window {
    QRLogin?: FeishuQrLoginFactory;
  }
}

let sdkLoadPromise: Promise<FeishuQrLoginFactory> | null = null;

function createOAuthState(): string {
  if (typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function') {
    return crypto.randomUUID();
  }
  return `feishu_${Date.now().toString(36)}_${Math.random().toString(36).slice(2, 10)}`;
}

function parseUrlByProtocols(
  raw: string,
  allowedProtocols: readonly string[],
): URL | null {
  try {
    const parsed = new URL(raw);
    return allowedProtocols.includes(parsed.protocol) ? parsed : null;
  } catch {
    return null;
  }
}

function parseFeishuRedirectUri(
  raw: string,
): { ok: true; value: string } | { ok: false; message: string } {
  const parsed = parseUrlByProtocols(raw, ['https:', 'http:']);
  if (!parsed) {
    return {
      ok: false,
      message: '飞书回调地址格式无效，请确认使用合法的 HTTP/HTTPS 地址',
    };
  }
  if (parsed.pathname !== FEISHU_CALLBACK_PATH) {
    return {
      ok: false,
      message: `飞书回调地址路径必须为 ${FEISHU_CALLBACK_PATH}`,
    };
  }
  return { ok: true, value: parsed.toString() };
}

export function resolveFeishuRedirectUri(): string | null {
  const configured = import.meta.env.VITE_FEISHU_REDIRECT_URI?.trim();
  const raw =
    configured || `${window.location.origin}${FEISHU_CALLBACK_PATH}`;
  const result = parseFeishuRedirectUri(raw);
  return result.ok ? result.value : null;
}

export function buildFeishuQrPayload(): FeishuQrPayloadResult {
  const customGoto = import.meta.env.VITE_FEISHU_QR_GOTO?.trim();
  if (customGoto) {
    const parsedGoto = parseUrlByProtocols(customGoto, ['https:']);
    if (!parsedGoto) {
      return {
        ok: false,
        reason: 'invalid_config',
        message: '飞书授权地址配置格式无效，请确认使用合法的 HTTPS 地址',
      };
    }

    let state = parsedGoto.searchParams.get('state')?.trim() || '';
    if (!state) {
      state = createOAuthState();
      parsedGoto.searchParams.set('state', state);
    }

    const rawRedirectUri =
      parsedGoto.searchParams.get('redirect_uri')?.trim() ||
      import.meta.env.VITE_FEISHU_REDIRECT_URI?.trim() ||
      `${window.location.origin}${FEISHU_CALLBACK_PATH}`;
    const redirectResult = parseFeishuRedirectUri(rawRedirectUri);
    if (!redirectResult.ok) {
      return {
        ok: false,
        reason: 'invalid_config',
        message: redirectResult.message,
      };
    }

    return {
      ok: true,
      payload: {
        provider: 'feishu',
        mode: 'sdk',
        gotoUrl: parsedGoto.toString(),
        state,
        redirectUri: redirectResult.value,
        width: FEISHU_QR_SIZE,
        height: FEISHU_QR_SIZE,
      },
    };
  }

  const clientId = import.meta.env.VITE_FEISHU_CLIENT_ID?.trim();
  if (!clientId) {
    return { ok: false, reason: 'unconfigured' };
  }

  const baseUrlRaw =
    import.meta.env.VITE_FEISHU_OAUTH_BASE_URL?.trim() ||
    DEFAULT_FEISHU_OAUTH_BASE_URL;
  const baseUrl = parseUrlByProtocols(baseUrlRaw, ['https:']);
  if (!baseUrl) {
    return {
      ok: false,
      reason: 'invalid_config',
      message: '飞书 OAuth 授权基地址格式无效，请确认使用合法的 HTTPS 地址',
    };
  }

  const rawRedirectUri =
    import.meta.env.VITE_FEISHU_REDIRECT_URI?.trim() ||
    `${window.location.origin}${FEISHU_CALLBACK_PATH}`;
  const redirectResult = parseFeishuRedirectUri(rawRedirectUri);
  if (!redirectResult.ok) {
    return {
      ok: false,
      reason: 'invalid_config',
      message: redirectResult.message,
    };
  }

  const state = createOAuthState();
  baseUrl.searchParams.set('client_id', clientId);
  baseUrl.searchParams.set('redirect_uri', redirectResult.value);
  baseUrl.searchParams.set('response_type', 'code');
  baseUrl.searchParams.set('state', state);

  return {
    ok: true,
    payload: {
      provider: 'feishu',
      mode: 'sdk',
      gotoUrl: baseUrl.toString(),
      state,
      redirectUri: redirectResult.value,
      width: FEISHU_QR_SIZE,
      height: FEISHU_QR_SIZE,
    },
  };
}

export function extractFeishuTmpCode(data: unknown): string | null {
  if (typeof data === 'string') {
    const trimmed = data.trim();
    return trimmed.length > 0 ? trimmed : null;
  }

  if (typeof data === 'object' && data !== null && 'tmp_code' in data) {
    const raw = (data as { tmp_code?: unknown }).tmp_code;
    if (typeof raw === 'string') {
      const trimmed = raw.trim();
      return trimmed.length > 0 ? trimmed : null;
    }
  }

  return null;
}

export function appendTmpCodeToGotoUrl(
  gotoUrl: string,
  tmpCode: string,
): string {
  const url = new URL(gotoUrl);
  url.searchParams.set('tmp_code', tmpCode);
  return url.toString();
}

export function saveFeishuOAuthState(state: string, redirectUri: string): void {
  try {
    const record: StoredFeishuOAuthState = {
      state,
      redirectUri,
      createdAt: Date.now(),
    };
    window.sessionStorage.setItem(
      FEISHU_OAUTH_STATE_STORAGE_KEY,
      JSON.stringify(record),
    );
  } catch {
    // 隐私模式或禁用存储时忽略写入异常，交由回调阶段降级提示
  }
}

export function verifyAndConsumeFeishuOAuthState(
  incomingState: string | null,
): FeishuStateVerifyResult {
  const normalizedIncoming = incomingState?.trim() || '';
  if (!normalizedIncoming) {
    return {
      ok: false,
      reason: 'missing',
      message: '缺少安全校验参数 state，请返回首页重新扫码登录',
    };
  }

  let rawRecord: string | null = null;
  try {
    rawRecord = window.sessionStorage.getItem(FEISHU_OAUTH_STATE_STORAGE_KEY);
    window.sessionStorage.removeItem(FEISHU_OAUTH_STATE_STORAGE_KEY);
  } catch {
    rawRecord = null;
  }

  if (!rawRecord) {
    return {
      ok: false,
      reason: 'missing',
      message: '登录校验状态已失效或不存在，请返回首页重新扫码登录',
    };
  }

  try {
    const parsed = JSON.parse(rawRecord) as Partial<StoredFeishuOAuthState>;
    if (
      typeof parsed.state !== 'string' ||
      typeof parsed.redirectUri !== 'string' ||
      typeof parsed.createdAt !== 'number'
    ) {
      return {
        ok: false,
        reason: 'mismatch',
        message: '登录校验状态异常，请返回首页重新扫码登录',
      };
    }

    if (Date.now() - parsed.createdAt > FEISHU_OAUTH_STATE_TTL_MS) {
      return {
        ok: false,
        reason: 'expired',
        message: '本次扫码授权已超时，请返回首页重新扫码登录',
      };
    }

    if (parsed.state !== normalizedIncoming) {
      return {
        ok: false,
        reason: 'mismatch',
        message: '安全校验参数 state 不匹配，请返回首页重新扫码登录',
      };
    }

    return {
      ok: true,
      redirectUri: parsed.redirectUri,
    };
  } catch {
    return {
      ok: false,
      reason: 'mismatch',
      message: '登录校验状态异常，请返回首页重新扫码登录',
    };
  }
}

export function loadFeishuQrSdk(): Promise<FeishuQrLoginFactory> {
  if (typeof window.QRLogin === 'function') {
    return Promise.resolve(window.QRLogin);
  }

  if (sdkLoadPromise) {
    return sdkLoadPromise;
  }

  sdkLoadPromise = new Promise<FeishuQrLoginFactory>((resolve, reject) => {
    const staleScript = document.querySelector<HTMLScriptElement>(
      `script[src="${FEISHU_QR_SDK_URL}"]`,
    );
    if (staleScript) {
      staleScript.remove();
    }

    const script = document.createElement('script');
    script.src = FEISHU_QR_SDK_URL;
    script.async = true;

    let settled = false;
    const cleanup = () => {
      window.clearTimeout(timeoutId);
      script.removeEventListener('load', handleLoad);
      script.removeEventListener('error', handleError);
    };

    const fail = (message: string) => {
      if (settled) {
        return;
      }
      settled = true;
      cleanup();
      sdkLoadPromise = null;
      script.remove();
      reject(new Error(message));
    };

    const handleLoad = () => {
      if (settled) {
        return;
      }
      if (typeof window.QRLogin === 'function') {
        settled = true;
        cleanup();
        resolve(window.QRLogin);
      } else {
        fail('飞书扫码 SDK 加载完成，但未检测到 QRLogin 对象');
      }
    };

    const handleError = () => {
      fail('飞书扫码 SDK 加载失败，请检查网络后重试');
    };

    const timeoutId = window.setTimeout(() => {
      fail('飞书扫码 SDK 加载超时，请检查网络后重试');
    }, FEISHU_QR_SDK_TIMEOUT_MS);

    script.addEventListener('load', handleLoad, { once: true });
    script.addEventListener('error', handleError, { once: true });

    document.head.appendChild(script);
  });

  return sdkLoadPromise;
}
