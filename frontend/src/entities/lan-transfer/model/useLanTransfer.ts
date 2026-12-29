import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { ApiError } from '@/shared/api';
import {
  buildLanTransferWSUrl,
  closeLanTransferRoom,
  createLanTransferRoom,
  getMyLanTransferRoom,
  type WSSignalType,
  type WSServerEvent,
} from '../api/lanTransferApi';
import {
  MAX_FILE_SIZE_BYTES,
  MAX_TEXT_MESSAGE_BYTES,
  detectLocalDevice,
  isValidRoomCode,
  normalizeRoomCode,
} from '../lib/format';
import { PeerRTCSession } from '../lib/rtcEngine';
import type {
  ConnectionStatus,
  LanFileTransfer,
  LanPeer,
  LanRoom,
  LanTextMessage,
  MyActiveRoom,
  PeerLinkState,
  RoomCloseReason,
} from './types';

const ACTIVITY_THROTTLE_MS = 60_000;

export interface UseLanTransferOptions {
  isAuthenticated: boolean;
  currentUserName?: string;
  currentUserAvatar?: string;
  onRoomClosed?: (reason: RoomCloseReason) => void;
  onError?: (message: string) => void;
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

export function useLanTransfer(options: UseLanTransferOptions) {
  const {
    isAuthenticated,
    currentUserName,
    currentUserAvatar,
    onRoomClosed,
    onError,
  } = options;

  const localDevice = useMemo(() => detectLocalDevice(), []);
  const [guestName, setGuestName] = useState<string>('局域网访客');
  const [deviceLabel, setDeviceLabel] = useState<string>(
    localDevice.deviceLabel,
  );
  const [connectionStatus, setConnectionStatus] =
    useState<ConnectionStatus>('idle');
  const [myActiveRoom, setMyActiveRoom] = useState<MyActiveRoom | null>(null);
  const [room, setRoom] = useState<LanRoom | null>(null);
  const [serverSelfPeer, setServerSelfPeer] = useState<LanPeer | null>(null);
  const [peers, setPeers] = useState<LanPeer[]>([]);
  const [selectedPeerId, setSelectedPeerId] = useState<string>('');
  const [peerLinkStates, setPeerLinkStates] = useState<
    Record<string, PeerLinkState>
  >({});
  const [transfers, setTransfers] = useState<LanFileTransfer[]>([]);
  const [messages, setMessages] = useState<LanTextMessage[]>([]);

  const wsRef = useRef<WebSocket | null>(null);
  const sessionsRef = useRef<Map<string, PeerRTCSession>>(new Map());
  const pendingSignalsRef = useRef<
    Map<string, Array<{ signalType: WSSignalType; payload: unknown }>>
  >(new Map());
  const selfPeerIdRef = useRef<string>('');
  const receivedWelcomeRef = useRef<boolean>(false);
  const manualCloseRef = useRef<boolean>(false);
  const lastActivitySentAtRef = useRef<number>(0);

  const onRoomClosedRef = useRef(onRoomClosed);
  const onErrorRef = useRef(onError);
  onRoomClosedRef.current = onRoomClosed;
  onErrorRef.current = onError;

  const teardownAll = useCallback(() => {
    manualCloseRef.current = true;
    sessionsRef.current.forEach((session) => session.close());
    sessionsRef.current.clear();
    pendingSignalsRef.current.clear();

    if (wsRef.current) {
      try {
        wsRef.current.close();
      } catch {
        // ignore
      }
      wsRef.current = null;
    }

    selfPeerIdRef.current = '';
    receivedWelcomeRef.current = false;
    lastActivitySentAtRef.current = 0;

    setConnectionStatus('idle');
    setRoom(null);
    setServerSelfPeer(null);
    setPeers([]);
    setSelectedPeerId('');
    setPeerLinkStates({});
    setTransfers([]);
    setMessages([]);
  }, []);

  useEffect(() => {
    return () => {
      teardownAll();
    };
  }, [teardownAll]);

  useEffect(() => {
    if (!isAuthenticated) {
      setMyActiveRoom(null);
      return;
    }
    if (connectionStatus !== 'idle') {
      return;
    }
    let cancelled = false;
    void getMyLanTransferRoom()
      .then((res) => {
        if (!cancelled) {
          setMyActiveRoom(res.room ?? null);
        }
      })
      .catch(() => {
        if (!cancelled) {
          setMyActiveRoom(null);
        }
      });
    return () => {
      cancelled = true;
    };
  }, [connectionStatus, isAuthenticated]);

  const sendActivityThrottled = useCallback(() => {
    const ws = wsRef.current;
    if (!ws || ws.readyState !== WebSocket.OPEN) {
      return;
    }
    const now = Date.now();
    if (now - lastActivitySentAtRef.current < ACTIVITY_THROTTLE_MS) {
      return;
    }
    lastActivitySentAtRef.current = now;
    try {
      ws.send(JSON.stringify({ type: 'activity' }));
    } catch {
      // ignore
    }
  }, []);

  const sendSignalToPeer = useCallback(
    (toPeerId: string, signalType: WSSignalType, payload: unknown) => {
      const ws = wsRef.current;
      if (!ws || ws.readyState !== WebSocket.OPEN) {
        return;
      }
      try {
        ws.send(
          JSON.stringify({
            type: 'signal',
            toPeerId,
            signalType,
            payload,
          }),
        );
      } catch {
        // ignore
      }
    },
    [],
  );

  const ensurePeerSession = useCallback(
    (peer: LanPeer): PeerRTCSession => {
      const existing = sessionsRef.current.get(peer.id);
      if (existing) {
        return existing;
      }

      const selfId = selfPeerIdRef.current;
      const isInitiator = selfId !== '' && selfId < peer.id;

      setPeerLinkStates((prev) => ({ ...prev, [peer.id]: 'connecting' }));

      const session = new PeerRTCSession(
        peer.id,
        peer.displayName,
        isInitiator,
        {
          onSendSignal: (signalType, payload) => {
            sendSignalToPeer(peer.id, signalType, payload);
          },
          onLinkStateChange: (state) => {
            setPeerLinkStates((prev) => ({ ...prev, [peer.id]: state }));
          },
          onActivity: sendActivityThrottled,
          onIncomingText: (msg) => {
            setMessages((prev) => [...prev, msg]);
          },
          onTransferUpsert: (item) => {
            setTransfers((prev) => [
              item,
              ...prev.filter((t) => t.transferId !== item.transferId),
            ]);
          },
          onTransferPatch: (transferId, patch) => {
            setTransfers((prev) =>
              prev.map((item) =>
                item.transferId === transferId ? { ...item, ...patch } : item,
              ),
            );
          },
        },
      );

      sessionsRef.current.set(peer.id, session);
      const queued = pendingSignalsRef.current.get(peer.id);
      if (queued && queued.length > 0) {
        pendingSignalsRef.current.delete(peer.id);
        queued.forEach((item) => {
          void session.handleRemoteSignal(item.signalType, item.payload);
        });
      }
      return session;
    },
    [sendActivityThrottled, sendSignalToPeer],
  );

  const removePeerSession = useCallback((peerId: string) => {
    pendingSignalsRef.current.delete(peerId);
    const existing = sessionsRef.current.get(peerId);
    if (existing) {
      existing.close();
      sessionsRef.current.delete(peerId);
    }
    setPeerLinkStates((prev) => {
      const next = { ...prev };
      delete next[peerId];
      return next;
    });
  }, []);

  const connectWebSocket = useCallback(
    (roomCode: string) => {
      teardownAll();
      manualCloseRef.current = false;
      receivedWelcomeRef.current = false;
      setConnectionStatus('connecting');

      const wsUrl = buildLanTransferWSUrl({
        roomCode,
        displayName: isAuthenticated ? undefined : guestName,
        deviceLabel: deviceLabel.trim() || localDevice.deviceLabel,
        deviceType: localDevice.deviceType,
      });

      const ws = new WebSocket(wsUrl);
      wsRef.current = ws;

      ws.onmessage = (event) => {
        if (typeof event.data !== 'string') {
          return;
        }
        let msg: WSServerEvent;
        try {
          msg = JSON.parse(event.data) as WSServerEvent;
        } catch {
          return;
        }

        switch (msg.type) {
          case 'welcome': {
            receivedWelcomeRef.current = true;
            if (msg.self) {
              selfPeerIdRef.current = msg.self.id;
              setServerSelfPeer(msg.self);
            }
            if (msg.room) {
              setRoom(msg.room);
            }
            const initialPeers = msg.peers ?? [];
            setPeers(initialPeers);
            setSelectedPeerId(initialPeers[0]?.id ?? '');
            setConnectionStatus('connected');
            initialPeers.forEach((peer) => {
              ensurePeerSession(peer);
            });
            break;
          }

          case 'peer-joined': {
            const joined = msg.peer;
            if (!joined) {
              break;
            }
            setPeers((prev) => {
              if (prev.some((p) => p.id === joined.id)) {
                return prev;
              }
              return [...prev, joined];
            });
            setSelectedPeerId((prev) => prev || joined.id);
            ensurePeerSession(joined);
            break;
          }

          case 'peer-left': {
            const leftId = msg.peerId;
            if (!leftId) {
              break;
            }
            removePeerSession(leftId);
            setPeers((prev) => prev.filter((p) => p.id !== leftId));
            setSelectedPeerId((prev) => (prev === leftId ? '' : prev));
            setTransfers((prev) =>
              prev.map((item) =>
                item.peerId === leftId &&
                (item.status === 'pending_confirm' ||
                  item.status === 'transferring')
                  ? { ...item, status: 'cancelled', speedBytesPerSec: 0 }
                  : item,
              ),
            );
            break;
          }

          case 'signal': {
            const fromPeerId = msg.fromPeerId;
            const signalType = msg.signalType;
            if (!fromPeerId || !signalType) {
              break;
            }
            const existing = sessionsRef.current.get(fromPeerId);
            if (existing) {
              void existing.handleRemoteSignal(signalType, msg.payload);
            } else {
              const list = pendingSignalsRef.current.get(fromPeerId) ?? [];
              list.push({ signalType, payload: msg.payload });
              pendingSignalsRef.current.set(fromPeerId, list);
            }
            break;
          }

          case 'room-closed': {
            const reason = msg.reason ?? 'host_closed';
            teardownAll();
            onRoomClosedRef.current?.(reason);
            break;
          }

          case 'error': {
            if (msg.message) {
              onErrorRef.current?.(msg.message);
            }
            break;
          }
        }
      };

      ws.onclose = () => {
        if (wsRef.current !== ws) {
          return;
        }
        const wasManual = manualCloseRef.current;
        const hadWelcome = receivedWelcomeRef.current;
        teardownAll();
        if (!wasManual) {
          if (!hadWelcome) {
            onErrorRef.current?.(
              '无法加入房间，请确认房间码正确且与房主处于同一局域网',
            );
          } else {
            onErrorRef.current?.('与信令服务器的连接已断开');
          }
        }
      };
    },
    [
      deviceLabel,
      ensurePeerSession,
      guestName,
      isAuthenticated,
      localDevice.deviceLabel,
      localDevice.deviceType,
      removePeerSession,
      teardownAll,
    ],
  );

  const createRoom = useCallback(async (): Promise<RoomActionResult> => {
    if (!isAuthenticated) {
      return {
        ok: false,
        code: '',
        error: '创建房间需要登录账号，请先登录',
      };
    }
    setConnectionStatus('connecting');
    try {
      const created = await createLanTransferRoom();
      connectWebSocket(created.code);
      return { ok: true, code: created.code };
    } catch (err) {
      setConnectionStatus('idle');
      const message =
        err instanceof ApiError ? err.message : '创建房间失败，请稍后重试';
      return { ok: false, code: '', error: message };
    }
  }, [connectWebSocket, isAuthenticated]);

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
      connectWebSocket(code);
      return { ok: true, code };
    },
    [connectWebSocket],
  );

  const leaveRoom = useCallback(() => {
    teardownAll();
  }, [teardownAll]);

  const closeRoom = useCallback(async (): Promise<{
    ok: boolean;
    error?: string;
  }> => {
    const targetCode = room && serverSelfPeer?.isHost
      ? room.code
      : myActiveRoom?.code;
    if (!targetCode) {
      return { ok: false, error: '仅房主可解散该房间' };
    }
    try {
      await closeLanTransferRoom(targetCode);
      setMyActiveRoom(null);
      teardownAll();
      return { ok: true };
    } catch (err) {
      const message =
        err instanceof ApiError ? err.message : '解散房间失败，请稍后重试';
      return { ok: false, error: message };
    }
  }, [myActiveRoom?.code, room, serverSelfPeer?.isHost, teardownAll]);

  const selectedPeer = useMemo(
    () => peers.find((peer) => peer.id === selectedPeerId) ?? peers[0] ?? null,
    [peers, selectedPeerId],
  );

  const selectedPeerLinkState: PeerLinkState = selectedPeer
    ? (peerLinkStates[selectedPeer.id] ?? 'connecting')
    : 'closed';

  const sendFiles = useCallback(
    (files: FileList | File[]): SendFilesResult => {
      if (connectionStatus !== 'connected') {
        return { acceptedCount: 0, rejectedReason: '请先创建或加入房间' };
      }
      if (!selectedPeer) {
        return { acceptedCount: 0, rejectedReason: '请先选择目标设备' };
      }
      const session = sessionsRef.current.get(selectedPeer.id);
      if (!session || !session.isChannelOpen()) {
        return {
          acceptedCount: 0,
          rejectedReason: '局域网直连尚未就绪，请稍候重试',
        };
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
      const newItems: LanFileTransfer[] = fileList.map((file, index) => {
        const transferId = `tr_${Date.now()}_${index}_${Math.random().toString(36).slice(2, 6)}`;
        session.enqueueFile(transferId, file);
        return {
          transferId,
          peerId: selectedPeer.id,
          peerName: selectedPeer.displayName,
          direction: 'outgoing',
          name: file.name,
          size: file.size,
          mimeType: file.type || 'application/octet-stream',
          transferredBytes: 0,
          speedBytesPerSec: 0,
          status: 'pending_confirm',
          createdAt: now,
        };
      });

      setTransfers((prev) => [...newItems, ...prev]);
      return { acceptedCount: newItems.length };
    },
    [connectionStatus, selectedPeer],
  );

  const acceptIncomingTransfer = useCallback(
    (transferId: string) => {
      const target = transfers.find((item) => item.transferId === transferId);
      if (!target) {
        return;
      }
      sessionsRef.current.get(target.peerId)?.acceptIncoming(transferId);
    },
    [transfers],
  );

  const rejectIncomingTransfer = useCallback(
    (transferId: string) => {
      const target = transfers.find((item) => item.transferId === transferId);
      if (!target) {
        return;
      }
      sessionsRef.current.get(target.peerId)?.rejectIncoming(transferId);
    },
    [transfers],
  );

  const cancelTransfer = useCallback(
    (transferId: string) => {
      const target = transfers.find((item) => item.transferId === transferId);
      if (!target) {
        return;
      }
      sessionsRef.current.get(target.peerId)?.cancelTransfer(transferId);
    },
    [transfers],
  );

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
      const session = sessionsRef.current.get(selectedPeer.id);
      if (!session || !session.isChannelOpen()) {
        return { ok: false, error: '局域网直连尚未就绪，请稍候重试' };
      }

      const id = `msg_${Date.now()}_${Math.random().toString(36).slice(2, 6)}`;
      const sentAt = new Date().toISOString();
      if (!session.sendText(id, content, sentAt)) {
        return { ok: false, error: '发送失败，直连通道已断开' };
      }

      setMessages((prev) => [
        ...prev,
        {
          id,
          peerId: selectedPeer.id,
          peerName: selectedPeer.displayName,
          direction: 'outgoing',
          content,
          sentAt,
        },
      ]);
      return { ok: true };
    },
    [connectionStatus, selectedPeer],
  );

  const selfPeer = useMemo<LanPeer>(() => {
    if (serverSelfPeer) {
      return serverSelfPeer;
    }
    return {
      id: '',
      isGuest: !isAuthenticated,
      isHost: false,
      displayName: isAuthenticated
        ? currentUserName?.trim() || '已登录用户'
        : guestName.trim() || '局域网访客',
      avatarUrl: isAuthenticated ? currentUserAvatar : undefined,
      deviceLabel: deviceLabel.trim() || localDevice.deviceLabel,
      deviceType: localDevice.deviceType,
      joinedAt: '',
    };
  }, [
    currentUserAvatar,
    currentUserName,
    deviceLabel,
    guestName,
    isAuthenticated,
    localDevice.deviceLabel,
    localDevice.deviceType,
    serverSelfPeer,
  ]);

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
    myActiveRoom,
    selfPeer,
    guestName,
    setGuestName,
    deviceLabel,
    setDeviceLabel,
    room,
    peers,
    selectedPeer,
    selectedPeerLinkState,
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
  };
}
