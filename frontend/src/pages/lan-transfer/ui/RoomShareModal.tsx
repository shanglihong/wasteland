import React from 'react';
import { Modal } from '@/shared/ui';
import type { LanRoom } from '@/entities/lan-transfer';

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
}) => (
  <Modal
    isOpen={isOpen}
    onClose={onClose}
    title="邀请同局域网设备加入"
    size="sm"
  >
    {room && (
      <div className="lan-transfer-share-modal">
        <div className="lan-transfer-share-code-box">
          <span className="lan-transfer-share-code-label">6 位房间码</span>
          <strong className="lan-transfer-share-code-value">{room.code}</strong>
        </div>

        <div className="lan-transfer-qr-placeholder" aria-label="房间二维码占位">
          <div className="lan-transfer-qr-grid" aria-hidden="true" />
          <span className="lan-transfer-qr-caption">
            二维码区域（联调时渲染 /lan-transfer?room={room.code}）
          </span>
        </div>

        <p className="lan-transfer-room-desc">
          同一局域网下的手机或电脑扫码或输入房间码即可免登录加入；异网段设备将被拦截。
        </p>

        <div className="lan-transfer-room-modal-actions">
          <button
            type="button"
            className="lan-transfer-btn-primary"
            onClick={onCopyCode}
          >
            复制房间码
          </button>
          <button
            type="button"
            className="lan-transfer-btn-ghost"
            onClick={onCopyLink}
          >
            复制直达链接
          </button>
        </div>
      </div>
    )}
  </Modal>
);
