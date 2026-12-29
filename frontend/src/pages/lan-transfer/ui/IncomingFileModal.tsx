import React from 'react';
import { Modal } from '@/shared/ui';
import {
  formatFileSize,
  type LanFileTransfer,
} from '@/entities/lan-transfer';

export interface IncomingFileModalProps {
  pendingTransfers: LanFileTransfer[];
  onAccept: (transferId: string) => void;
  onReject: (transferId: string) => void;
}

export const IncomingFileModal: React.FC<IncomingFileModalProps> = ({
  pendingTransfers,
  onAccept,
  onReject,
}) => {
  const current = pendingTransfers[0] ?? null;
  const remainingCount = Math.max(0, pendingTransfers.length - 1);

  return (
    <Modal
      isOpen={current !== null}
      onClose={() => {
        if (current) {
          onReject(current.transferId);
        }
      }}
      title="收到文件"
      subtitle={
        current
          ? `${current.peerName} 请求发送文件${remainingCount > 0 ? `（另有 ${remainingCount} 个待确认）` : ''}`
          : undefined
      }
      closeLabel="拒绝并关闭"
      size="sm"
      footer={
        current ? (
          <>
            <span />
            <div className="ui-modal-footer-actions">
              <button
                type="button"
                className="ui-modal-btn ui-modal-btn--ghost"
                onClick={() => onReject(current.transferId)}
              >
                拒绝
              </button>
              <button
                type="button"
                className="ui-modal-btn ui-modal-btn--primary"
                onClick={() => onAccept(current.transferId)}
              >
                接收文件
              </button>
            </div>
          </>
        ) : undefined
      }
    >
      {current && (
        <div className="lan-transfer-incoming-file-box">
          <strong
            className="lan-transfer-incoming-file-name"
            title={current.name}
          >
            {current.name}
          </strong>
          <span className="lan-transfer-incoming-file-size">
            {formatFileSize(current.size)}
          </span>
        </div>
      )}
    </Modal>
  );
};
