import React from 'react';
import { Link } from 'react-router-dom';
import {
  DEMO_ROOM_CODE,
  DeviceTypeIcon,
  type LanPeer,
} from '@/entities/lan-transfer';

export interface LanTransferLobbyProps {
  isAuthenticated: boolean;
  isConnecting: boolean;
  selfPeer: LanPeer;
  guestName: string;
  onGuestNameChange: (value: string) => void;
  deviceLabel: string;
  onDeviceLabelChange: (value: string) => void;
  roomCodeInput: string;
  onRoomCodeInputChange: (value: string) => void;
  onCreateRoom: () => void;
  onJoinByCode: () => void;
}

export const LanTransferLobby: React.FC<LanTransferLobbyProps> = ({
  isAuthenticated,
  isConnecting,
  selfPeer,
  guestName,
  onGuestNameChange,
  deviceLabel,
  onDeviceLabelChange,
  roomCodeInput,
  onRoomCodeInputChange,
  onCreateRoom,
  onJoinByCode,
}) => (
  <section className="lan-transfer-lobby" aria-label="创建或加入局域网房间">
    <div className="lan-transfer-card lan-transfer-lobby-card">
      <div className="lan-transfer-lobby-head">
        <h2 className="lan-transfer-lobby-title">开始局域网互传</h2>
        <p className="lan-transfer-lobby-desc">
          仅支持同一局域网下的设备点对点直连，文件与文本全程不经过云服务器。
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
            <span className="lan-transfer-join-option-title">
              房间码 / 扫码加入
            </span>
            <span className="lan-transfer-pill">局域网免登录</span>
          </div>
          <p className="lan-transfer-join-option-desc">
            输入房主提供的 6 位房间码或直接扫码加入。服务端强校验与房主处于同一局域网。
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
          <div className="lan-transfer-demo-hint">
            <span>演示房间码：</span>
            <button
              type="button"
              className="lan-transfer-link-btn"
              onClick={() => onRoomCodeInputChange(DEMO_ROOM_CODE)}
            >
              点击填入 {DEMO_ROOM_CODE}
            </button>
          </div>
        </div>

        <div className="lan-transfer-join-option">
          <div className="lan-transfer-join-option-head">
            <span className="lan-transfer-join-option-title">创建互传房间</span>
            <span className="lan-transfer-auth-tag">需登录</span>
          </div>
          <p className="lan-transfer-join-option-desc">
            创建私有房间并生成 6 位房间码与扫码链接，绑定当前局域网出口 IP，仅限同局域网设备加入。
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
                当前未登录，仅已登录账号可创建房间
              </span>
              <Link
                to="/"
                className="lan-transfer-btn-ghost lan-transfer-join-submit"
              >
                返回首页登录
              </Link>
            </div>
          )}
        </div>
      </div>
    </div>
  </section>
);
