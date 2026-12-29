import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import {
  MAX_FILE_SIZE_BYTES,
  MAX_TEXT_MESSAGE_BYTES,
  detectLocalDevice,
  generateRoomCode,
  isValidRoomCode,
  normalizeRoomCode,
} from '../lib/format';
import type {
  ConnectionStatus,
  LanFileTransfer,
  LanPeer,
  LanRoom,
  LanTextMessage,
} from './types';

export const DEMO_ROOM_CODE = 'W8K6M2';

export interface MockLanTransferOptions {
  isAuthenticated: boolean;
  currentUserName?: string;
  currentUserAvatar?: string;
}

export interface RoomActionResult {
  ok: boolean;
  code: string;
  error?: string;
}

export interface SendFilesResult {
  acceptedCount: number;
  rejectedReason?: string;
}

export interface SendTextResult {
  ok: boolean;
  error?: string;
}

function buildMockPeers(roomCode: string, selfIsHost: boolean): LanPeer[] {
  const now = Date.now();
  if (selfIsHost) {
    return [
      {
        id: 'mock-peer-iphone',
        roomCode,
        userId: 0,
        isGuest: true,
        isHost: false,
        displayName: '我的 iPhone',
        deviceLabel: 'Safari · iOS',
        deviceType: 'mobile',
        joinedAt: new Date(now - 2 * 60 * 1000).toISOString(),
      },
      {
        id: 'mock-peer-ipad',
        roomCode,
        userId: 0,
        isGuest: true,
        isHost: false,
        displayName: '局域网访客',
        deviceLabel: 'Safari · iPadOS',
        deviceType: 'tablet',
        joinedAt: new Date(now - 6 * 60 * 1000).toISOString(),
      },
    ];
  }

  return [
    {
      id: 'mock-peer-host',
      roomCode,
      userId: 10001,
      isGuest: false,
      isHost: true,
      displayName: '房主电脑',
      deviceLabel: 'Chrome · macOS',
      deviceType: 'desktop',
      joinedAt: new Date(now - 8 * 60 * 1000).toISOString(),
    },
    {
      id: 'mock-peer-iphone',
      roomCode,
      userId: 0,
      isGuest: true,
      isHost: false,
      displayName: '同事手机',
      deviceLabel: 'Safari · iOS',
      deviceType: 'mobile',
      joinedAt: new Date(now - 3 * 60 * 1000).toISOString(),
    },
  ];
}

function createTextBlobUrl(content: string): string {
  const blob = new Blob([content], { type: 'text/plain;charset=utf-8' });
  return URL.createObjectURL(blob);
}

export function useMockLanTransfer(options: MockLanTransferOptions) {
  const { isAuthenticated, currentUserName, currentUserAvatar } = options;

  const localDevice = useMemo(() => detectLocalDevice(), []);
  const [guestName, setGuestName] = useState<string>('局域网访客');
  const [deviceLabel, setDeviceLabel] = useState<string>(
    localDevice.deviceLabel,
  );
  const [connectionStatus, setConnectionStatus] =
    useState<ConnectionStatus>('idle');
  const [room, setRoom] = useState<LanRoom | null>(null);
  const [isSelfHost, setIsSelfHost] = useState<boolean>(false);

  const [peers, setPeers] = useState<LanPeer[]>([]);
  const [selectedPeerId, setSelectedPeerId] = useState<string>('');
  const [transfers, setTransfers] = useState<LanFileTransfer[]>([]);
  const [messages, setMessages] = useState<LanTextMessage[]>([]);

  const timersRef = useRef<Map<string, number>>(new Map());
  const joinTimerRef = useRef<number | null>(null);
  const objectUrlsRef = useRef<string[]>([]);

  const clearAllTimers = useCallback(() => {
    if (joinTimerRef.current !== null) {
      window.clearTimeout(joinTimerRef.current);
      joinTimerRef.current = null;
    }
    timersRef.current.forEach((timerId) => window.clearInterval(timerId));
    timersRef.current.clear();
  }, []);

  useEffect(() => {
    const urls = objectUrlsRef.current;
    return () => {
      clearAllTimers();
      urls.forEach((url) => URL.revokeObjectURL(url));
    };
  }, [clearAllTimers]);

  const selfPeer = useMemo<LanPeer>(
    () => ({
      id: 'mock-self-peer',
      roomCode: room?.code ?? '',
      userId: isAuthenticated ? 10001 : 0,
      isGuest: !isAuthenticated,
      isHost: isSelfHost,
      displayName: isAuthenticated
        ? currentUserName?.trim() || '已登录用户'
        : guestName.trim() || '局域网访客',
      avatarUrl: isAuthenticated ? currentUserAvatar : undefined,
      deviceLabel: deviceLabel.trim() || localDevice.deviceLabel,
      deviceType: localDevice.deviceType,
      joinedAt: new Date().toISOString(),
    }),
    [
      currentUserAvatar,
      currentUserName,
      deviceLabel,
      guestName,
      isAuthenticated,
      isSelfHost,
      localDevice.deviceLabel,
      localDevice.deviceType,
      room?.code,
    ],
  );

  const selectedPeer = useMemo(
    () => peers.find((peer) => peer.id === selectedPeerId) ?? peers[0] ?? null,
    [peers, selectedPeerId],
  );

  const enterRoom = useCallback(
    (code: string, asHost: boolean, creatorName: string) => {
      if (joinTimerRef.current !== null) {
        window.clearTimeout(joinTimerRef.current);
      }
      setConnectionStatus('connecting');
      const createdAt = new Date().toISOString();
      setRoom({ code, creatorName, createdAt });
      setIsSelfHost(asHost);

      joinTimerRef.current = window.setTimeout(() => {
        joinTimerRef.current = null;
        const nextPeers = buildMockPeers(code, asHost);
        setPeers(nextPeers);
        setSelectedPeerId(nextPeers[0]?.id ?? '');
        setTransfers([]);
        setMessages([
          {
            id: `mock-welcome-msg-${Date.now()}`,
            peerId: nextPeers[0].id,
            peerName: nextPeers[0].displayName,
            direction: 'incoming',
            content: '已通过局域网直连建立通道，可以直接互传文件与剪贴板文本。',
            sentAt: new Date().toISOString(),
          },
        ]);
        setConnectionStatus('connected');
      }, 260);
    },
    [],
  );

  const createRoom = useCallback((): RoomActionResult => {
    if (!isAuthenticated) {
      return {
        ok: false,
        code: '',
        error: '创建房间需要登录账号，请先登录',
      };
    }
    const code = generateRoomCode();
    const creatorName = currentUserName?.trim() || '已登录用户';
    enterRoom(code, true, creatorName);
    return { ok: true, code };
  }, [currentUserName, enterRoom, isAuthenticated]);

  const joinRoomByCode = useCallback(
    (rawCode: string): RoomActionResult => {
      const code = normalizeRoomCode(rawCode);
      if (!isValidRoomCode(code)) {
        return {
          ok: false,
          code: '',
          error: '房间码格式无效，请输入 6 位字母或数字',
        };
      }
      enterRoom(code, false, '房主电脑');
      return { ok: true, code };
    },
    [enterRoom],
  );

  const leaveRoom = useCallback(() => {
    clearAllTimers();
    setConnectionStatus('idle');
    setRoom(null);
    setIsSelfHost(false);
    setPeers([]);
    setSelectedPeerId('');
    setTransfers([]);
    setMessages([]);
  }, [clearAllTimers]);

  const closeRoom = useCallback((): { ok: boolean; error?: string } => {
    if (!isSelfHost || !room) {
      return { ok: false, error: '仅房主可解散该房间' };
    }
    leaveRoom();
    return { ok: true };
  }, [isSelfHost, leaveRoom, room]);

  const startSimulatedTransfer = useCallback(
    (
      transferId: string,
      totalBytes: number,
      fileName: string,
      isIncoming: boolean,
    ) => {
      const existing = timersRef.current.get(transferId);
      if (existing !== undefined) {
        window.clearInterval(existing);
      }

      const steps =
        totalBytes <= 0
          ? 2
          : Math.max(
              12,
              Math.min(28, Math.ceil(totalBytes / (2 * 1024 * 1024)) + 10),
            );
      let currentStep = 0;

      const timerId = window.setInterval(() => {
        currentStep += 1;
        const ratio = Math.min(1, currentStep / steps);
        const transferred = Math.round(totalBytes * ratio);
        const jitter = 0.85 + Math.random() * 0.35;
        const speed = Math.round((28 * 1024 * 1024 + totalBytes / 3) * jitter);

        if (ratio >= 1) {
          window.clearInterval(timerId);
          timersRef.current.delete(transferId);

          let downloadUrl: string | undefined;
          if (isIncoming) {
            downloadUrl = createTextBlobUrl(
              `[Mock 局域网互传文件]\n文件名: ${fileName}\n大小: ${totalBytes} 字节\n时间: ${new Date().toISOString()}\n`,
            );
            objectUrlsRef.current.push(downloadUrl);
          }

          setTransfers((prev) =>
            prev.map((item) =>
              item.transferId === transferId
                ? {
                    ...item,
                    transferredBytes: totalBytes,
                    speedBytesPerSec: speed,
                    status: 'completed',
                    downloadUrl: downloadUrl ?? item.downloadUrl,
                  }
                : item,
            ),
          );
          return;
        }

        setTransfers((prev) =>
          prev.map((item) =>
            item.transferId === transferId && item.status === 'transferring'
              ? {
                  ...item,
                  transferredBytes: transferred,
                  speedBytesPerSec: speed,
                }
              : item,
          ),
        );
      }, 140);

      timersRef.current.set(transferId, timerId);
    },
    [],
  );

  const sendFiles = useCallback(
    (files: FileList | File[]): SendFilesResult => {
      if (connectionStatus !== 'connected') {
        return { acceptedCount: 0, rejectedReason: '请先创建或加入房间' };
      }
      if (!selectedPeer) {
        return { acceptedCount: 0, rejectedReason: '请先选择目标设备' };
      }

      const fileList = Array.from(files);
      if (fileList.length === 0) {
        return { acceptedCount: 0 };
      }

      const oversized = fileList.find((file) => file.size > MAX_FILE_SIZE_BYTES);
      if (oversized) {
        return {
          acceptedCount: 0,
          rejectedReason: `文件「${oversized.name}」超过 500 MB 上限`,
        };
      }

      const now = new Date().toISOString();
      const newItems: LanFileTransfer[] = fileList.map((file, index) => ({
        transferId: `tr_${Date.now()}_${index}_${Math.random().toString(36).slice(2, 6)}`,
        peerId: selectedPeer.id,
        peerName: selectedPeer.displayName,
        direction: 'outgoing',
        name: file.name,
        size: file.size,
        mimeType: file.type || 'application/octet-stream',
        transferredBytes: 0,
        speedBytesPerSec: 0,
        status: 'transferring',
        createdAt: now,
      }));

      setTransfers((prev) => [...newItems, ...prev]);

      newItems.forEach((item) => {
        startSimulatedTransfer(item.transferId, item.size, item.name, false);
      });

      return { acceptedCount: newItems.length };
    },
    [connectionStatus, selectedPeer, startSimulatedTransfer],
  );

  const acceptIncomingTransfer = useCallback(
    (transferId: string) => {
      const target = transfers.find((item) => item.transferId === transferId);
      if (!target || target.status !== 'pending_confirm') {
        return;
      }
      setTransfers((prev) =>
        prev.map((item) =>
          item.transferId === transferId
            ? { ...item, status: 'transferring', transferredBytes: 0 }
            : item,
        ),
      );
      startSimulatedTransfer(transferId, target.size, target.name, true);
    },
    [startSimulatedTransfer, transfers],
  );

  const rejectIncomingTransfer = useCallback((transferId: string) => {
    setTransfers((prev) =>
      prev.map((item) =>
        item.transferId === transferId && item.status === 'pending_confirm'
          ? { ...item, status: 'rejected' }
          : item,
      ),
    );
  }, []);

  const cancelTransfer = useCallback((transferId: string) => {
    const timerId = timersRef.current.get(transferId);
    if (timerId !== undefined) {
      window.clearInterval(timerId);
      timersRef.current.delete(transferId);
    }
    setTransfers((prev) =>
      prev.map((item) =>
        item.transferId === transferId &&
        (item.status === 'transferring' || item.status === 'pending_confirm')
          ? { ...item, status: 'cancelled', speedBytesPerSec: 0 }
          : item,
      ),
    );
  }, []);

  const sendTextMessage = useCallback(
    (rawContent: string): SendTextResult => {
      if (connectionStatus !== 'connected') {
        return { ok: false, error: '请先创建或加入房间' };
      }
      if (!selectedPeer) {
        return { ok: false, error: '请先选择目标设备' };
      }
      const content = rawContent.trim();
      if (!content) {
        return { ok: false, error: '请输入要发送的文本内容' };
      }
      const byteLength = new TextEncoder().encode(content).length;
      if (byteLength > MAX_TEXT_MESSAGE_BYTES) {
        return { ok: false, error: '单条文本内容不能超过 64 KB' };
      }

      const msg: LanTextMessage = {
        id: `msg_${Date.now()}_${Math.random().toString(36).slice(2, 6)}`,
        peerId: selectedPeer.id,
        peerName: selectedPeer.displayName,
        direction: 'outgoing',
        content,
        sentAt: new Date().toISOString(),
      };
      setMessages((prev) => [...prev, msg]);
      return { ok: true };
    },
    [connectionStatus, selectedPeer],
  );

  const simulateIncomingFile = useCallback(() => {
    const source = selectedPeer ?? peers[0];
    if (!source) {
      return;
    }
    const samples = [
      {
        name: '会议白板照片_IMG_2048.png',
        size: 6_450_120,
        mimeType: 'image/png',
      },
      {
        name: '季度数据汇总.xlsx',
        size: 14_200_000,
        mimeType:
          'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',
      },
      { name: '演示录屏_2026.mp4', size: 86_500_000, mimeType: 'video/mp4' },
    ];
    const picked = samples[Math.floor(Math.random() * samples.length)];
    const incoming: LanFileTransfer = {
      transferId: `tr_in_${Date.now()}_${Math.random().toString(36).slice(2, 6)}`,
      peerId: source.id,
      peerName: source.displayName,
      direction: 'incoming',
      name: picked.name,
      size: picked.size,
      mimeType: picked.mimeType,
      transferredBytes: 0,
      speedBytesPerSec: 0,
      status: 'pending_confirm',
      createdAt: new Date().toISOString(),
    };
    setTransfers((prev) => [incoming, ...prev]);
  }, [peers, selectedPeer]);

  const simulateIncomingText = useCallback(() => {
    const source = selectedPeer ?? peers[0];
    if (!source) {
      return;
    }
    const samples = [
      'Wi-Fi 临时访客密码：Wasteland2026',
      'https://developer.mozilla.org/zh-CN/docs/Web/API/RTCDataChannel',
      '会议室在 3 楼东侧 302，下午 3 点开始。',
    ];
    const content = samples[Math.floor(Math.random() * samples.length)];
    const incoming: LanTextMessage = {
      id: `msg_in_${Date.now()}_${Math.random().toString(36).slice(2, 6)}`,
      peerId: source.id,
      peerName: source.displayName,
      direction: 'incoming',
      content,
      sentAt: new Date().toISOString(),
    };
    setMessages((prev) => [...prev, incoming]);
  }, [peers, selectedPeer]);

  const peerTransfers = useMemo(
    () =>
      selectedPeer
        ? transfers.filter((item) => item.peerId === selectedPeer.id)
        : [],
    [selectedPeer, transfers],
  );

  const peerMessages = useMemo(
    () =>
      selectedPeer
        ? messages.filter((item) => item.peerId === selectedPeer.id)
        : [],
    [messages, selectedPeer],
  );

  const pendingIncomingTransfers = useMemo(
    () =>
      transfers.filter(
        (item) =>
          item.direction === 'incoming' && item.status === 'pending_confirm',
      ),
    [transfers],
  );

  return {
    connectionStatus,
    selfPeer,
    guestName,
    setGuestName,
    deviceLabel,
    setDeviceLabel,
    room,
    peers,
    selectedPeer,
    setSelectedPeerId,
    transfers: peerTransfers,
    pendingIncomingTransfers,
    messages: peerMessages,
    createRoom,
    joinRoomByCode,
    leaveRoom,
    closeRoom,
    sendFiles,
    acceptIncomingTransfer,
    rejectIncomingTransfer,
    cancelTransfer,
    sendTextMessage,
    simulateIncomingFile,
    simulateIncomingText,
  };
}
