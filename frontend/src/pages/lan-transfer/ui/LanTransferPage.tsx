import React, { useRef, useState } from 'react';
import { useSelector } from 'react-redux';
import { Link, useSearchParams } from 'react-router-dom';
import {
  CheckIcon,
  ChevronLeftIcon,
  LanTransferIcon,
  toast,
} from '@/shared/ui';
import { selectCurrentUser } from '@/entities/user';
import {
  DeviceTypeIcon,
  formatFileSize,
  formatTimeShort,
  getTransferProgress,
  getTransferStatusLabel,
  useMockLanTransfer,
} from '@/entities/lan-transfer';
import { LanTransferLobby } from './LanTransferLobby';
import { RoomShareModal } from './RoomShareModal';
import './LanTransferPage.css';

export const LanTransferPage: React.FC = () => {
  const currentUser = useSelector(selectCurrentUser);
  const [searchParams, setSearchParams] = useSearchParams();
  const initialRoomParam = searchParams.get('room');

  // 仅当真实未登录时，允许本地 Mock 预览一键切换“模拟已登录”以体验房主创建/解散流程
  const [mockLoggedIn, setMockLoggedIn] = useState(false);
  const effectiveAuthenticated = currentUser !== null || mockLoggedIn;
  const effectiveUserName =
    currentUser?.name ?? (mockLoggedIn ? '演示房主' : undefined);

  const transfer = useMockLanTransfer({
    isAuthenticated: effectiveAuthenticated,
    currentUserName: effectiveUserName,
    currentUserAvatar: currentUser?.avatarUrl,
  });

  const fileInputRef = useRef<HTMLInputElement | null>(null);
  const [isDragging, setIsDragging] = useState(false);
  const [textDraft, setTextDraft] = useState('');
  const [copiedId, setCopiedId] = useState<string | null>(null);
  const [isShareModalOpen, setIsShareModalOpen] = useState(false);
  const [roomCodeInput, setRoomCodeInput] = useState(
    initialRoomParam?.trim().toUpperCase() || '',
  );

  const isConnecting = transfer.connectionStatus === 'connecting';
  const isConnected = transfer.connectionStatus === 'connected';

  const resetLocalInputs = () => {
    setRoomCodeInput('');
    setTextDraft('');
    setIsShareModalOpen(false);
    setSearchParams({}, { replace: true });
  };

  const handleCreateRoom = () => {
    const res = transfer.createRoom();
    if (!res.ok) {
      toast.error(res.error ?? '创建房间失败');
      return;
    }
    setRoomCodeInput(res.code);
    setSearchParams({ room: res.code }, { replace: true });
    toast.success(`已创建房间 ${res.code}`);
  };

  const handleJoinByCode = () => {
    const res = transfer.joinRoomByCode(roomCodeInput);
    if (!res.ok) {
      toast.error(res.error ?? '加入房间失败');
      return;
    }
    setRoomCodeInput(res.code);
    setSearchParams({ room: res.code }, { replace: true });
    toast.success(`已加入房间 ${res.code}`);
  };

  const handleLeaveRoom = () => {
    transfer.leaveRoom();
    resetLocalInputs();
    toast.success('已退出房间');
  };

  const handleCloseRoom = () => {
    const res = transfer.closeRoom();
    if (!res.ok) {
      toast.error(res.error ?? '解散房间失败');
      return;
    }
    resetLocalInputs();
    toast.success('房间已解散，所有设备已断开');
  };

  const copyToClipboard = async (
    value: string,
    successMessage: string,
    errorMessage: string,
  ) => {
    try {
      await navigator.clipboard.writeText(value);
      toast.success(successMessage);
      return true;
    } catch {
      toast.error(errorMessage);
      return false;
    }
  };

  const handleCopyRoomCode = () => {
    if (transfer.room?.code) {
      void copyToClipboard(
        transfer.room.code,
        '房间码已复制',
        '复制失败，请手动复制',
      );
    }
  };

  const handleCopyRoomLink = () => {
    if (transfer.room?.code) {
      const shareUrl = `${window.location.origin}/lan-transfer?room=${transfer.room.code}`;
      void copyToClipboard(
        shareUrl,
        '扫码直达链接已复制',
        '复制失败，请手动复制地址栏链接',
      );
    }
  };

  const handleSelectFiles = (files: FileList | File[] | null) => {
    if (!files || files.length === 0) {
      return;
    }
    const result = transfer.sendFiles(files);
    if (result.rejectedReason) {
      toast.error(result.rejectedReason);
      return;
    }
    if (result.acceptedCount > 0) {
      toast.success(`已加入传输队列（${result.acceptedCount} 个文件）`);
    }
  };

  const handleDrop = (event: React.DragEvent<HTMLDivElement>) => {
    event.preventDefault();
    setIsDragging(false);
    handleSelectFiles(event.dataTransfer.files);
  };

  const handleSendText = () => {
    const result = transfer.sendTextMessage(textDraft);
    if (!result.ok) {
      if (result.error) {
        toast.error(result.error);
      }
      return;
    }
    setTextDraft('');
  };

  const handlePasteAndSend = async () => {
    if (!navigator.clipboard?.readText) {
      toast.error('当前浏览器不支持读取剪贴板，请手动粘贴');
      return;
    }
    try {
      const clipText = await navigator.clipboard.readText();
      if (!clipText.trim()) {
        toast.error('剪贴板为空');
        return;
      }
      const result = transfer.sendTextMessage(clipText);
      if (!result.ok && result.error) {
        toast.error(result.error);
      } else {
        toast.success('已发送剪贴板内容');
      }
    } catch {
      toast.error('无法读取剪贴板，请检查浏览器权限');
    }
  };

  const handleCopyText = async (id: string, content: string) => {
    const ok = await copyToClipboard(
      content,
      '已复制到剪贴板',
      '复制失败，请手动选中复制',
    );
    if (ok) {
      setCopiedId(id);
      window.setTimeout(() => {
        setCopiedId((prev) => (prev === id ? null : prev));
      }, 1500);
    }
  };

  return (
    <main className="lan-transfer-page">
      <div className="lan-transfer-container">
        <header className="lan-transfer-header">
          <div className="lan-transfer-header-left">
            <Link to="/" className="lan-transfer-back-link">
              <ChevronLeftIcon size={16} className="lan-transfer-back-icon" />
              <span>返回首页</span>
            </Link>
            <div className="lan-transfer-title-row">
              <LanTransferIcon size={20} className="lan-transfer-title-icon" />
              <h1 className="lan-transfer-title">局域网互传</h1>
              <span className="lan-transfer-mock-badge">Mock 预览</span>
            </div>
          </div>

          <div className="lan-transfer-header-actions">
            {!isConnected && currentUser === null && (
              <button
                type="button"
                className="lan-transfer-btn-ghost"
                onClick={() => setMockLoggedIn((prev) => !prev)}
              >
                {mockLoggedIn
                  ? 'Mock：已登录态（切换访客）'
                  : 'Mock：访客态（切换登录）'}
              </button>
            )}

            {isConnected && transfer.room && (
              <>
                <button
                  type="button"
                  className="lan-transfer-room-btn"
                  onClick={() => setIsShareModalOpen(true)}
                >
                  <span className="lan-transfer-online-dot" aria-hidden="true" />
                  <span>房间码 {transfer.room.code}</span>
                </button>
                {transfer.selfPeer.isHost && (
                  <button
                    type="button"
                    className="lan-transfer-btn-danger"
                    onClick={handleCloseRoom}
                  >
                    解散房间
                  </button>
                )}
                <button
                  type="button"
                  className="lan-transfer-btn-ghost"
                  onClick={handleLeaveRoom}
                >
                  退出房间
                </button>
              </>
            )}
          </div>
        </header>

        {!isConnected ? (
          <LanTransferLobby
            isAuthenticated={effectiveAuthenticated}
            isConnecting={isConnecting}
            selfPeer={transfer.selfPeer}
            guestName={transfer.guestName}
            onGuestNameChange={transfer.setGuestName}
            deviceLabel={transfer.deviceLabel}
            onDeviceLabelChange={transfer.setDeviceLabel}
            roomCodeInput={roomCodeInput}
            onRoomCodeInputChange={setRoomCodeInput}
            onCreateRoom={handleCreateRoom}
            onJoinByCode={handleJoinByCode}
          />
        ) : (
          <>
            {transfer.pendingIncomingTransfers.length > 0 && (
              <section
                className="lan-transfer-pending-banner"
                aria-label="待确认接收的文件"
              >
                {transfer.pendingIncomingTransfers.map((item) => (
                  <div
                    key={item.transferId}
                    className="lan-transfer-pending-item"
                  >
                    <div className="lan-transfer-pending-meta">
                      <span className="lan-transfer-pending-from">
                        {item.peerName} 请求发送文件
                      </span>
                      <strong className="lan-transfer-pending-name">
                        {item.name}
                      </strong>
                      <span className="lan-transfer-pending-size">
                        {formatFileSize(item.size)}
                      </span>
                    </div>
                    <div className="lan-transfer-pending-actions">
                      <button
                        type="button"
                        className="lan-transfer-btn-primary"
                        onClick={() =>
                          transfer.acceptIncomingTransfer(item.transferId)
                        }
                      >
                        接收
                      </button>
                      <button
                        type="button"
                        className="lan-transfer-btn-ghost"
                        onClick={() =>
                          transfer.rejectIncomingTransfer(item.transferId)
                        }
                      >
                        拒绝
                      </button>
                    </div>
                  </div>
                ))}
              </section>
            )}

            <div className="lan-transfer-body">
              <aside className="lan-transfer-sidebar" aria-label="在线设备列表">
                <section className="lan-transfer-card">
                  <div className="lan-transfer-section-head">
                    <h2 className="lan-transfer-section-title">本机</h2>
                    <span className="lan-transfer-pill">
                      {transfer.selfPeer.isHost
                        ? '房主'
                        : transfer.selfPeer.isGuest
                          ? '局域网访客'
                          : '已登录'}
                    </span>
                  </div>
                  <div className="lan-transfer-self-row">
                    <div className="lan-transfer-device-badge">
                      <DeviceTypeIcon type={transfer.selfPeer.deviceType} />
                    </div>
                    <div className="lan-transfer-device-meta">
                      <div className="lan-transfer-device-name">
                        {transfer.selfPeer.displayName}
                      </div>
                      <div className="lan-transfer-device-sub">
                        {transfer.selfPeer.deviceLabel}
                      </div>
                    </div>
                  </div>
                  {transfer.room && (
                    <div className="lan-transfer-room-share">
                      <span className="lan-transfer-room-code-text">
                        房间码：{transfer.room.code}
                      </span>
                      <button
                        type="button"
                        className="lan-transfer-link-btn"
                        onClick={() => setIsShareModalOpen(true)}
                      >
                        扫码 / 复制
                      </button>
                    </div>
                  )}
                </section>

                <section className="lan-transfer-card">
                  <div className="lan-transfer-section-head">
                    <h2 className="lan-transfer-section-title">
                      同房设备（{transfer.peers.length}）
                    </h2>
                  </div>
                  <div
                    className="lan-transfer-peer-list"
                    role="listbox"
                    aria-label="选择互传目标设备"
                  >
                    {transfer.peers.map((peer) => {
                      const isSelected = transfer.selectedPeer?.id === peer.id;
                      return (
                        <button
                          key={peer.id}
                          type="button"
                          role="option"
                          aria-selected={isSelected}
                          className={`lan-transfer-peer-item${isSelected ? ' is-selected' : ''}`}
                          onClick={() => transfer.setSelectedPeerId(peer.id)}
                        >
                          <div className="lan-transfer-device-badge">
                            <DeviceTypeIcon type={peer.deviceType} />
                          </div>
                          <div className="lan-transfer-device-meta">
                            <div className="lan-transfer-device-name-row">
                              <span className="lan-transfer-device-name">
                                {peer.displayName}
                              </span>
                              {peer.isHost && (
                                <span className="lan-transfer-role-tag">
                                  房主
                                </span>
                              )}
                            </div>
                            <div className="lan-transfer-device-sub">
                              {peer.deviceLabel}
                            </div>
                          </div>
                          <span
                            className="lan-transfer-online-dot"
                            aria-hidden="true"
                          />
                        </button>
                      );
                    })}
                  </div>
                </section>

                <section className="lan-transfer-card">
                  <div className="lan-transfer-section-head">
                    <h2 className="lan-transfer-section-title">
                      Mock 交互测试
                    </h2>
                  </div>
                  <div className="lan-transfer-mock-btns">
                    <button
                      type="button"
                      className="lan-transfer-btn-ghost"
                      onClick={transfer.simulateIncomingFile}
                    >
                      模拟收到文件
                    </button>
                    <button
                      type="button"
                      className="lan-transfer-btn-ghost"
                      onClick={transfer.simulateIncomingText}
                    >
                      模拟收到文本
                    </button>
                  </div>
                </section>
              </aside>

              <section
                className="lan-transfer-workspace"
                aria-label="互传工作区"
              >
                {transfer.selectedPeer ? (
                  <>
                    <div className="lan-transfer-target-bar">
                      <div className="lan-transfer-target-info">
                        <DeviceTypeIcon
                          type={transfer.selectedPeer.deviceType}
                          className="lan-transfer-target-icon"
                        />
                        <span className="lan-transfer-target-name">
                          {transfer.selectedPeer.displayName}
                        </span>
                        <span className="lan-transfer-target-sub">
                          {transfer.selectedPeer.deviceLabel}
                        </span>
                      </div>
                      <span className="lan-transfer-p2p-tag">
                        纯局域网 P2P 直连（零服务器中转）
                      </span>
                    </div>

                    <section className="lan-transfer-card">
                      <div className="lan-transfer-section-head">
                        <h2 className="lan-transfer-section-title">文件互传</h2>
                        <span className="lan-transfer-section-hint">
                          单文件上限 500 MB · 支持多文件队列
                        </span>
                      </div>

                      <div
                        className={`lan-transfer-dropzone${isDragging ? ' is-dragging' : ''}`}
                        onDragOver={(event) => {
                          event.preventDefault();
                          setIsDragging(true);
                        }}
                        onDragLeave={() => setIsDragging(false)}
                        onDrop={handleDrop}
                        onClick={() => fileInputRef.current?.click()}
                        onKeyDown={(event) => {
                          if (event.key === 'Enter' || event.key === ' ') {
                            event.preventDefault();
                            fileInputRef.current?.click();
                          }
                        }}
                        role="button"
                        tabIndex={0}
                        aria-label="选择或拖拽文件发送"
                      >
                        <input
                          ref={fileInputRef}
                          type="file"
                          multiple
                          className="sr-only"
                          onChange={(event) => {
                            handleSelectFiles(event.target.files);
                            event.target.value = '';
                          }}
                        />
                        <div className="lan-transfer-dropzone-title">
                          点击选择文件，或将文件拖拽到此处
                        </div>
                        <div className="lan-transfer-dropzone-desc">
                          发送给 {transfer.selectedPeer.displayName} ·
                          纯局域网内直传，不经过云服务器
                        </div>
                      </div>

                      {transfer.transfers.length > 0 && (
                        <ul className="lan-transfer-file-list">
                          {transfer.transfers.map((item) => {
                            const progress = getTransferProgress(item);
                            return (
                              <li
                                key={item.transferId}
                                className="lan-transfer-file-item"
                              >
                                <div className="lan-transfer-file-top">
                                  <div className="lan-transfer-file-main">
                                    <span
                                      className={`lan-transfer-dir-tag is-${item.direction}`}
                                    >
                                      {item.direction === 'outgoing'
                                        ? '发出'
                                        : '收到'}
                                    </span>
                                    <span
                                      className="lan-transfer-file-name"
                                      title={item.name}
                                    >
                                      {item.name}
                                    </span>
                                    <span className="lan-transfer-file-size">
                                      {formatFileSize(item.size)}
                                    </span>
                                  </div>
                                  <div className="lan-transfer-file-actions">
                                    <span
                                      className={`lan-transfer-file-status is-${item.status}`}
                                    >
                                      {getTransferStatusLabel(item)}
                                    </span>
                                    {item.status === 'transferring' && (
                                      <button
                                        type="button"
                                        className="lan-transfer-link-btn is-danger"
                                        onClick={() =>
                                          transfer.cancelTransfer(
                                            item.transferId,
                                          )
                                        }
                                      >
                                        取消
                                      </button>
                                    )}
                                    {item.status === 'completed' &&
                                      item.direction === 'incoming' &&
                                      item.downloadUrl && (
                                        <a
                                          href={item.downloadUrl}
                                          download={item.name}
                                          className="lan-transfer-link-btn"
                                        >
                                          保存
                                        </a>
                                      )}
                                  </div>
                                </div>
                                {item.status === 'transferring' && (
                                  <div
                                    className="lan-transfer-progress-track"
                                    role="progressbar"
                                    aria-valuenow={progress}
                                    aria-valuemin={0}
                                    aria-valuemax={100}
                                  >
                                    <div
                                      className="lan-transfer-progress-fill"
                                      style={{ width: `${progress}%` }}
                                    />
                                  </div>
                                )}
                              </li>
                            );
                          })}
                        </ul>
                      )}
                    </section>

                    <section className="lan-transfer-card">
                      <div className="lan-transfer-section-head">
                        <h2 className="lan-transfer-section-title">
                          文本与剪贴板
                        </h2>
                        <span className="lan-transfer-section-hint">
                          单条上限 64 KB · 一键复制
                        </span>
                      </div>

                      <div className="lan-transfer-messages" aria-live="polite">
                        {transfer.messages.length === 0 ? (
                          <div className="lan-transfer-empty-text">
                            暂无文本消息，可在下方输入或直接粘贴剪贴板内容发送。
                          </div>
                        ) : (
                          transfer.messages.map((msg) => (
                            <div
                              key={msg.id}
                              className={`lan-transfer-msg-row is-${msg.direction}`}
                            >
                              <div className="lan-transfer-msg-bubble">
                                <pre className="lan-transfer-msg-content">
                                  {msg.content}
                                </pre>
                                <div className="lan-transfer-msg-footer">
                                  <span className="lan-transfer-msg-time">
                                    {formatTimeShort(msg.sentAt)}
                                  </span>
                                  <button
                                    type="button"
                                    className="lan-transfer-copy-btn"
                                    onClick={() =>
                                      void handleCopyText(msg.id, msg.content)
                                    }
                                  >
                                    {copiedId === msg.id ? (
                                      <>
                                        <CheckIcon size={13} />
                                        <span>已复制</span>
                                      </>
                                    ) : (
                                      <span>复制</span>
                                    )}
                                  </button>
                                </div>
                              </div>
                            </div>
                          ))
                        )}
                      </div>

                      <div className="lan-transfer-composer">
                        <textarea
                          className="lan-transfer-textarea"
                          rows={2}
                          value={textDraft}
                          placeholder={`发送文本或链接给 ${transfer.selectedPeer.displayName}...`}
                          onChange={(event) => setTextDraft(event.target.value)}
                          onKeyDown={(event) => {
                            if (
                              event.key === 'Enter' &&
                              (event.metaKey || event.ctrlKey)
                            ) {
                              event.preventDefault();
                              handleSendText();
                            }
                          }}
                        />
                        <div className="lan-transfer-composer-actions">
                          <button
                            type="button"
                            className="lan-transfer-btn-ghost"
                            onClick={() => void handlePasteAndSend()}
                          >
                            粘贴并发送
                          </button>
                          <button
                            type="button"
                            className="lan-transfer-btn-primary"
                            disabled={!textDraft.trim()}
                            onClick={handleSendText}
                          >
                            发送文本
                          </button>
                        </div>
                      </div>
                    </section>
                  </>
                ) : (
                  <section className="lan-transfer-card lan-transfer-empty-peer">
                    <p>
                      当前房间暂无其他在线设备，请将房间码或扫码链接发给同一局域网下的其他设备。
                    </p>
                  </section>
                )}
              </section>
            </div>
          </>
        )}
      </div>

      <RoomShareModal
        isOpen={isShareModalOpen}
        room={transfer.room}
        onClose={() => setIsShareModalOpen(false)}
        onCopyCode={handleCopyRoomCode}
        onCopyLink={handleCopyRoomLink}
      />
    </main>
  );
};
