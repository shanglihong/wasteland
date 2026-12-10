import type { FeishuQrPayload } from '../model/types';

const FEISHU_QR_SDK_URL =
  'https://lf-package-cn.feishucdn.com/obj/feishu-static/lark/passport/qrcode/LarkSSOSDKWebQRCode-1.0.3.js';

const FEISHU_QR_SIZE = 300;
const FEISHU_QR_SDK_TIMEOUT_MS = 10_000;

const DEFAULT_FEISHU_OAUTH_BASE_URL =
  'https://passport.feishu.cn/suite/passport/oauth/authorize';

interface FeishuQrLoginOptions {
  id: string;
  goto: string;
  width?: string;
  height?: string;
  style?: string;
}

interface FeishuQrLoginInstance {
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
    return {
      ok: true,
      payload: {
        provider: 'feishu',
        mode: 'sdk',
        gotoUrl: parsedGoto.toString(),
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

  const redirectUriRaw =
    import.meta.env.VITE_FEISHU_REDIRECT_URI?.trim() || window.location.origin;
  const redirectUri = parseUrlByProtocols(redirectUriRaw, ['https:', 'http:']);
  if (!redirectUri) {
    return {
      ok: false,
      reason: 'invalid_config',
      message: '飞书回调地址格式无效，请确认使用合法的 HTTP/HTTPS 地址',
    };
  }

  baseUrl.searchParams.set('client_id', clientId);
  baseUrl.searchParams.set('redirect_uri', redirectUri.toString());
  baseUrl.searchParams.set('response_type', 'code');
  baseUrl.searchParams.set('state', createOAuthState());

  return {
    ok: true,
    payload: {
      provider: 'feishu',
      mode: 'sdk',
      gotoUrl: baseUrl.toString(),
      width: FEISHU_QR_SIZE,
      height: FEISHU_QR_SIZE,
    },
  };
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
