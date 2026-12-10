import { useCallback, useEffect, useId, useRef, useState } from 'react';
import {
  appendTmpCodeToGotoUrl,
  buildFeishuQrPayload,
  extractFeishuTmpCode,
  loadFeishuQrSdk,
  saveFeishuOAuthState,
} from '../api/feishuQrSdk';
import type { QrCodeEntity } from '../model/types';

const INITIAL_QR_ENTITY: QrCodeEntity = {
  provider: 'feishu',
  status: 'loading',
  payload: null,
};

export function useFeishuQrCode() {
  const rawId = useId();
  const containerId = `feishu-qr-${rawId.replace(/[^a-zA-Z0-9_-]/g, '')}`;
  const containerRef = useRef<HTMLDivElement>(null);

  const [qrEntity, setQrEntity] = useState<QrCodeEntity>(INITIAL_QR_ENTITY);
  const [attempt, setAttempt] = useState(0);

  useEffect(() => {
    const container = containerRef.current;
    const payloadResult = buildFeishuQrPayload();

    if (!payloadResult.ok) {
      if (container) {
        container.innerHTML = '';
      }
      if (payloadResult.reason === 'unconfigured') {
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
          errorMessage: payloadResult.message,
        });
      }
      return;
    }

    const { payload } = payloadResult;
    let cancelled = false;
    let redirecting = false;
    let removeMessageListener: (() => void) | null = null;

    setQrEntity({
      provider: 'feishu',
      status: 'loading',
      payload,
    });

    if (container) {
      container.innerHTML = '';
    }

    loadFeishuQrSdk()
      .then((QRLogin) => {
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

          redirecting = true;
          setQrEntity({
            provider: 'feishu',
            status: 'scanned',
            payload,
          });
          saveFeishuOAuthState(payload.state, payload.redirectUri);

          const authorizeUrl = appendTmpCodeToGotoUrl(payload.gotoUrl, tmpCode);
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
      })
      .catch((error: unknown) => {
        if (cancelled) {
          return;
        }
        setQrEntity({
          provider: 'feishu',
          status: 'error',
          payload: null,
          errorMessage:
            error instanceof Error
              ? error.message
              : '飞书二维码加载失败，请重试',
        });
      });

    return () => {
      cancelled = true;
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
