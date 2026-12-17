import { isRecord } from '@/shared/api';
import type { FeishuQrPayload } from '../model/types';

const FEISHU_QR_SDK_URL =
  'https://lf-package-cn.feishucdn.com/obj/feishu-static/lark/passport/qrcode/LarkSSOSDKWebQRCode-1.0.3.js';

const ALLOWED_FEISHU_DOMAINS = [
  'feishu.cn',
  'larksuite.com',
  'larkoffice.com',
] as const;

const FEISHU_QR_SIZE = 300;
const FEISHU_QR_SDK_TIMEOUT_MS = 10_000;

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

declare global {
  interface Window {
    QRLogin?: FeishuQrLoginFactory;
  }
}

let sdkLoadPromise: Promise<FeishuQrLoginFactory> | null = null;

function isAllowedFeishuHost(hostname: string): boolean {
  const normalized = hostname.trim().toLowerCase().replace(/\.$/, '');
  if (!normalized) {
    return false;
  }
  return ALLOWED_FEISHU_DOMAINS.some(
    (domain) => normalized === domain || normalized.endsWith(`.${domain}`),
  );
}

function parseFeishuAuthorizeUrl(raw: string): string | null {
  const trimmed = raw.trim();
  if (!trimmed) {
    return null;
  }
  try {
    const parsed = new URL(trimmed);
    if (parsed.protocol !== 'https:' || !isAllowedFeishuHost(parsed.hostname)) {
      return null;
    }
    return parsed.toString();
  } catch {
    return null;
  }
}

export function createFeishuQrPayload(
  rawGotoUrl: string,
): FeishuQrPayload | null {
  const gotoUrl = parseFeishuAuthorizeUrl(rawGotoUrl);
  if (!gotoUrl) {
    return null;
  }

  return {
    provider: 'feishu',
    mode: 'sdk',
    gotoUrl,
    width: FEISHU_QR_SIZE,
    height: FEISHU_QR_SIZE,
  };
}

export function extractFeishuTmpCode(data: unknown): string | null {
  if (typeof data === 'string') {
    const trimmed = data.trim();
    return trimmed.length > 0 ? trimmed : null;
  }

  if (isRecord(data)) {
    const raw = data.tmp_code;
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
): string | null {
  const safeBaseUrl = parseFeishuAuthorizeUrl(gotoUrl);
  if (!safeBaseUrl) {
    return null;
  }
  const url = new URL(safeBaseUrl);
  url.searchParams.set('tmp_code', tmpCode);
  return parseFeishuAuthorizeUrl(url.toString());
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
      globalThis.clearTimeout(timeoutId);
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

    const timeoutId = globalThis.setTimeout(() => {
      fail('飞书扫码 SDK 加载超时，请检查网络后重试');
    }, FEISHU_QR_SDK_TIMEOUT_MS);

    script.addEventListener('load', handleLoad, { once: true });
    script.addEventListener('error', handleError, { once: true });

    document.head.appendChild(script);
  });

  return sdkLoadPromise;
}
