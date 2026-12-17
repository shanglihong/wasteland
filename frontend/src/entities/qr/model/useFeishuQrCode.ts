import { useCallback, useEffect, useId, useRef, useState } from 'react';
import {
  appendTmpCodeToGotoUrl,
  createFeishuQrPayload,
  extractFeishuTmpCode,
  loadFeishuQrSdk,
} from '../api/feishuQrSdk';
import type { FeishuAuthorizeLoader, QrCodeEntity } from '../model/types';

const INITIAL_QR_ENTITY: QrCodeEntity = {
  provider: 'feishu',
  status: 'loading',
  payload: null,
};

export function useFeishuQrCode(requestAuthorize: FeishuAuthorizeLoader) {
  const rawId = useId();
  const containerId = `feishu-qr-${rawId.replace(/[^a-zA-Z0-9_-]/g, '')}`;
  const containerRef = useRef<HTMLDivElement>(null);
  const requestAuthorizeRef = useRef(requestAuthorize);
  requestAuthorizeRef.current = requestAuthorize;

  const [qrEntity, setQrEntity] = useState<QrCodeEntity>(INITIAL_QR_ENTITY);
  const [attempt, setAttempt] = useState(0);

  useEffect(() => {
    const container = containerRef.current;
    const controller = new AbortController();
    let cancelled = false;
    let redirecting = false;
    let removeMessageListener: (() => void) | null = null;

    setQrEntity(INITIAL_QR_ENTITY);
    if (container) {
      container.innerHTML = '';
    }

    (async () => {
      const authResult = await requestAuthorizeRef.current(controller.signal);
      if (cancelled) {
        return;
      }

      if (!authResult.ok) {
        if (authResult.reason === 'unconfigured') {
          setQrEntity({
            provider: 'feishu',
            status: 'unconfigured',
            payload: null,
          });
        } else {
          setQrEntity({
            provider: 'feishu',
            status: 'error',
            payload: null,
            errorMessage: authResult.message,
          });
        }
        return;
      }

      const payload = createFeishuQrPayload(authResult.gotoUrl);
      if (!payload) {
        setQrEntity({
          provider: 'feishu',
          status: 'error',
          payload: null,
          errorMessage: '服务端返回的飞书授权地址无效，请稍后重试',
        });
        return;
      }

      setQrEntity({
        provider: 'feishu',
        status: 'loading',
        payload,
      });

      const QRLogin = await loadFeishuQrSdk();
      if (cancelled || !containerRef.current) {
        return;
      }

      containerRef.current.innerHTML = '';
      const qrLoginInstance = QRLogin({
        id: containerId,
        goto: payload.gotoUrl,
        width: String(payload.width),
        height: String(payload.height),
        style: 'width:100%;height:100%;border:none;',
      });

      const handleMessage = (event: MessageEvent) => {
        if (cancelled || redirecting) {
          return;
        }
        if (
          !qrLoginInstance.matchOrigin(event.origin) ||
          !qrLoginInstance.matchData(event.data)
        ) {
          return;
        }

        const tmpCode = extractFeishuTmpCode(event.data);
        if (!tmpCode) {
          return;
        }

        const authorizeUrl = appendTmpCodeToGotoUrl(payload.gotoUrl, tmpCode);
        if (!authorizeUrl) {
          setQrEntity({
            provider: 'feishu',
            status: 'error',
            payload: null,
            errorMessage: '飞书授权跳转地址校验失败，请重试',
          });
          return;
        }

        redirecting = true;
        setQrEntity({
          provider: 'feishu',
          status: 'scanned',
          payload,
        });

        window.location.assign(authorizeUrl);
      };

      window.addEventListener('message', handleMessage);
      removeMessageListener = () => {
        window.removeEventListener('message', handleMessage);
      };

      setQrEntity({
        provider: 'feishu',
        status: 'ready',
        payload,
      });
    })().catch((error: unknown) => {
      if (cancelled) {
        return;
      }
      if (error instanceof DOMException && error.name === 'AbortError') {
        return;
      }
      setQrEntity({
        provider: 'feishu',
        status: 'error',
        payload: null,
        errorMessage:
          error instanceof Error ? error.message : '飞书二维码加载失败，请重试',
      });
    });

    return () => {
      cancelled = true;
      controller.abort();
      removeMessageListener?.();
      if (container) {
        container.innerHTML = '';
      }
    };
  }, [containerId, attempt]);

  const reload = useCallback(() => {
    setAttempt((prev) => prev + 1);
  }, []);

  return {
    containerId,
    containerRef,
    qrEntity,
    reload,
  };
}
