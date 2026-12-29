import React from 'react';
import { Link } from 'react-router-dom';
import {
  DeviceTypeIcon,
  type LanPeer,
  type MyActiveRoom,
} from '@/entities/lan-transfer';

export interface LanTransferLobbyProps {
  isAuthenticated: boolean;
  isConnecting: boolean;
  myActiveRoom: MyActiveRoom | null;
  selfPeer: LanPeer;
  guestName: string;
  onGuestNameChange: (value: string) => void;
  deviceLabel: string;
  onDeviceLabelChange: (value: string) => void;
  roomCodeInput: string;
  onRoomCodeInputChange: (value: string) => void;
  onCreateRoom: () => void;
  onEnterExistingRoom: (code: string) => void;
  onCloseExistingRoom: () => void;
  onJoinByCode: () => void;
}

export const LanTransferLobby: React.FC<LanTransferLobbyProps> = ({
  isAuthenticated,
  isConnecting,
  myActiveRoom,
  selfPeer,
  guestName,
  onGuestNameChange,
  deviceLabel,
  onDeviceLabelChange,
  roomCodeInput,
  onRoomCodeInputChange,
  onCreateRoom,
  onEnterExistingRoom,
  onCloseExistingRoom,
  onJoinByCode,
}) => (
  <section className="lan-transfer-lobby" aria-label="创建或加入局域网房间">
    <div className="lan-transfer-card lan-transfer-lobby-card">
      <div className="lan-transfer-lobby-head">
        <h2 className="lan-transfer-lobby-title">开始局域网互传</h2>
        <p className="lan-transfer-lobby-desc">
          同局域网设备直连，不经服务器中转。
        </p>
      </div>

      <div className="lan-transfer-identity-grid">
        {!isAuthenticated && (
          <div className="lan-transfer-lobby-device">
            <label
              htmlFor="lan-transfer-guest-name"
              className="lan-transfer-field-label"
            >
              访客昵称（免登录）
            </label>
            <input
              id="lan-transfer-guest-name"
              type="text"
              className="lan-transfer-text-input"
              maxLength={24}
              value={guestName}
              placeholder="例如：局域网访客"
              onChange={(event) => onGuestNameChange(event.target.value)}
            />
          </div>
        )}

        <div className="lan-transfer-lobby-device">
          <label
            htmlFor="lan-transfer-device-label"
            className="lan-transfer-field-label"
          >
            本机设备名
            {isAuthenticated ? `（${selfPeer.displayName}）` : ''}
          </label>
          <div className="lan-transfer-device-input-wrap">
            <div className="lan-transfer-device-badge">
              <DeviceTypeIcon type={selfPeer.deviceType} />
            </div>
            <input
              id="lan-transfer-device-label"
              type="text"
              className="lan-transfer-text-input"
              maxLength={40}
              value={deviceLabel}
              placeholder="例如：Chrome · macOS"
              onChange={(event) => onDeviceLabelChange(event.target.value)}
            />
          </div>
        </div>
      </div>

      <div className="lan-transfer-join-grid">
        <div className="lan-transfer-join-option is-recommended">
          <div className="lan-transfer-join-option-head">
            <span className="lan-transfer-join-option-title">加入房间</span>
            <span className="lan-transfer-pill">免登录</span>
          </div>
          <p className="lan-transfer-join-option-desc">
            输入 6 位房间码或扫码加入。
          </p>
          <div className="lan-transfer-room-input-row">
            <input
              type="text"
              className="lan-transfer-room-input"
              maxLength={6}
              placeholder="输入 6 位房间码"
              value={roomCodeInput}
              onChange={(event) =>
                onRoomCodeInputChange(event.target.value.toUpperCase())
              }
              onKeyDown={(event) => {
                if (event.key === 'Enter' && roomCodeInput.trim()) {
                  onJoinByCode();
                }
              }}
            />
            <button
              type="button"
              className="lan-transfer-btn-primary"
              disabled={isConnecting || !roomCodeInput.trim()}
              onClick={onJoinByCode}
            >
              {isConnecting ? '加入中...' : '加入房间'}
            </button>
          </div>
        </div>

        <div className="lan-transfer-join-option">
          <div className="lan-transfer-join-option-head">
            <span className="lan-transfer-join-option-title">
              {isAuthenticated && myActiveRoom ? '我的房间' : '创建房间'}
            </span>
            {isAuthenticated && myActiveRoom ? (
              <span className="lan-transfer-pill">已创建</span>
            ) : (
              <span className="lan-transfer-auth-tag">需登录</span>
            )}
          </div>
          {isAuthenticated && myActiveRoom ? (
            <>
              <div className="lan-transfer-existing-room-box">
                <span className="lan-transfer-existing-room-code">
                  {myActiveRoom.code}
                </span>
                <span className="lan-transfer-existing-room-meta">
                  在线 {myActiveRoom.peerCount} 台设备
                </span>
              </div>
              <div className="lan-transfer-existing-room-actions">
                <button
                  type="button"
                  className="lan-transfer-btn-primary lan-transfer-existing-enter"
                  disabled={isConnecting}
                  onClick={() => onEnterExistingRoom(myActiveRoom.code)}
                >
                  {isConnecting ? '进入中...' : '进入房间'}
                </button>
                <button
                  type="button"
                  className="lan-transfer-btn-danger"
                  disabled={isConnecting}
                  onClick={onCloseExistingRoom}
                >
                  解散
                </button>
              </div>
            </>
          ) : (
            <>
              <p className="lan-transfer-join-option-desc">
                生成房间码与二维码，供同局域网设备加入。
              </p>
              {isAuthenticated ? (
                <button
                  type="button"
                  className="lan-transfer-btn-primary lan-transfer-join-submit"
                  disabled={isConnecting}
                  onClick={onCreateRoom}
                >
                  {isConnecting ? '创建中...' : '创建房间'}
                </button>
              ) : (
                <div className="lan-transfer-login-gate">
                  <span className="lan-transfer-login-gate-text">
                    登录后可创建房间
                  </span>
                  <Link
                    to="/"
                    className="lan-transfer-btn-ghost lan-transfer-join-submit"
                  >
                    前往登录
                  </Link>
                </div>
              )}
            </>
          )}
        </div>
      </div>
    </div>
  </section>
);
