import React, { useEffect, useState } from 'react';
import QRCode from 'qrcode';
import { Modal } from '@/shared/ui';
import { buildRoomShareUrl, type LanRoom } from '@/entities/lan-transfer';

export interface RoomShareModalProps {
  isOpen: boolean;
  room: LanRoom | null;
  onClose: () => void;
  onCopyCode: () => void;
  onCopyLink: () => void;
}

export const RoomShareModal: React.FC<RoomShareModalProps> = ({
  isOpen,
  room,
  onClose,
  onCopyCode,
  onCopyLink,
}) => {
  const [qrDataUrl, setQrDataUrl] = useState<string>('');

  const shareUrl = room ? buildRoomShareUrl(room.code) : '';

  useEffect(() => {
    if (!isOpen || !shareUrl) {
      setQrDataUrl('');
      return;
    }
    let cancelled = false;
    void QRCode.toDataURL(shareUrl, {
      width: 220,
      margin: 2,
      color: {
        dark: '#0f172a',
        light: '#f8fafc',
      },
    })
      .then((url) => {
        if (!cancelled) {
          setQrDataUrl(url);
        }
      })
      .catch(() => {
        if (!cancelled) {
          setQrDataUrl('');
        }
      });
    return () => {
      cancelled = true;
    };
  }, [isOpen, shareUrl]);

  return (
    <Modal
      isOpen={isOpen}
      onClose={onClose}
      title="邀请加入"
      subtitle="同局域网设备扫码或输码即可免登录加入"
      size="sm"
      footer={
        room ? (
          <>
            <span />
            <div className="ui-modal-footer-actions">
              <button
                type="button"
                className="ui-modal-btn ui-modal-btn--ghost"
                onClick={onCopyLink}
              >
                复制直达链接
              </button>
              <button
                type="button"
                className="ui-modal-btn ui-modal-btn--primary"
                onClick={onCopyCode}
              >
                复制房间码
              </button>
            </div>
          </>
        ) : undefined
      }
    >
      {room && (
        <div className="lan-transfer-share-modal">
          <div className="lan-transfer-share-code-box">
            <span className="lan-transfer-share-code-label">6 位房间码</span>
            <strong className="lan-transfer-share-code-value">
              {room.code}
            </strong>
          </div>

          <div className="lan-transfer-qr-stage">
            {qrDataUrl ? (
              <img
                src={qrDataUrl}
                alt={`加入房间 ${room.code} 的二维码`}
                className="lan-transfer-qr-image"
              />
            ) : (
              <div className="lan-transfer-qr-loading">正在生成二维码...</div>
            )}
          </div>
        </div>
      )}
    </Modal>
  );
};
