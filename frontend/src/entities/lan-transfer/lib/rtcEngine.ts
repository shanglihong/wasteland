import type { WSSignalType } from '../api/lanTransferApi';
import type { LanFileTransfer, LanTextMessage, PeerLinkState } from '../model/types';
import { MAX_FILE_SIZE_BYTES } from './format';

const DATA_CHANNEL_LABEL = 'wasteland-lan-transfer';
const CHUNK_SIZE_BYTES = 64 * 1024; // 64KB
const BUFFER_HIGH_WATERMARK = 1024 * 1024; // 1MB
const BUFFER_LOW_WATERMARK = 256 * 1024; // 256KB

type ControlMessage =
  | { type: 'text-message'; id: string; content: string; sentAt: string }
  | {
      type: 'file-offer';
      transferId: string;
      name: string;
      size: number;
      mimeType: string;
    }
  | { type: 'file-accept'; transferId: string }
  | { type: 'file-reject'; transferId: string; reason?: string }
  | { type: 'file-complete'; transferId: string }
  | { type: 'file-cancel'; transferId: string };

interface OutgoingQueueItem {
  transferId: string;
  file: File;
}

interface ActiveIncomingFile {
  transferId: string;
  name: string;
  size: number;
  mimeType: string;
  chunks: BlobPart[];
  receivedBytes: number;
  startedAt: number;
  lastProgressAt: number;
}

export interface PeerRTCSessionCallbacks {
  onSendSignal: (signalType: WSSignalType, payload: unknown) => void;
  onLinkStateChange: (state: PeerLinkState) => void;
  onActivity: () => void;
  onIncomingText: (msg: LanTextMessage) => void;
  onTransferUpsert: (item: LanFileTransfer) => void;
  onTransferPatch: (
    transferId: string,
    patch: Partial<LanFileTransfer>,
  ) => void;
}

function triggerBrowserDownload(url: string, fileName: string) {
  const link = document.createElement('a');
  link.href = url;
  link.download = fileName;
  link.style.display = 'none';
  document.body.appendChild(link);
  link.click();
  document.body.removeChild(link);
}

/**
 * 单对设备之间的纯局域网 WebRTC DataChannel 会话：
 * 严格配置 iceServers: []，仅通过局域网 Host / mDNS 候选直连，绝不走服务器中转。
 */
export class PeerRTCSession {
  private readonly pc: RTCPeerConnection;
  private channel: RTCDataChannel | null = null;
  private readonly pendingCandidates: RTCIceCandidateInit[] = [];
  private remoteDescSet = false;
  private closed = false;

  private readonly outgoingQueue: OutgoingQueueItem[] = [];
  private activeOutgoing: OutgoingQueueItem | null = null;
  private activeOutgoingCancelled = false;
  private waitingAcceptId: string | null = null;

  private readonly pendingIncomingOffers = new Map<
    string,
    { name: string; size: number; mimeType: string }
  >();
  private activeIncoming: ActiveIncomingFile | null = null;
  private readonly objectUrls: string[] = [];

  constructor(
    private readonly remotePeerId: string,
    private readonly remotePeerName: string,
    private readonly isInitiator: boolean,
    private readonly callbacks: PeerRTCSessionCallbacks,
  ) {
    // 硬约束：不配置任何 STUN 或 TURN，仅允许局域网 Host/mDNS 直连。
    this.pc = new RTCPeerConnection({ iceServers: [] });

    this.pc.onicecandidate = (event) => {
      if (event.candidate) {
        this.callbacks.onSendSignal('ice-candidate', event.candidate.toJSON());
      }
    };

    this.pc.oniceconnectionstatechange = () => {
      const state = this.pc.iceConnectionState;
      if (state === 'failed') {
        console.warn('[lan-transfer] ICE connection failed', {
          remotePeerId: this.remotePeerId,
          iceConnectionState: state,
          connectionState: this.pc.connectionState,
        });
        this.callbacks.onLinkStateChange('failed');
      } else if (state === 'closed') {
        this.callbacks.onLinkStateChange('closed');
      }
    };

    this.pc.onconnectionstatechange = () => {
      const state = this.pc.connectionState;
      if (state === 'failed') {
        console.warn('[lan-transfer] RTCPeerConnection failed', {
          remotePeerId: this.remotePeerId,
          iceConnectionState: this.pc.iceConnectionState,
          connectionState: state,
        });
        this.callbacks.onLinkStateChange('failed');
      } else if (state === 'closed') {
        this.callbacks.onLinkStateChange('closed');
      }
    };

    if (this.isInitiator) {
      const ch = this.pc.createDataChannel(DATA_CHANNEL_LABEL, {
        ordered: true,
      });
      this.bindChannel(ch);
      void this.createAndSendOffer();
    } else {
      this.pc.ondatachannel = (event) => {
        this.bindChannel(event.channel);
      };
    }
  }

  private async createAndSendOffer() {
    try {
      const offer = await this.pc.createOffer();
      if (this.closed) {
        return;
      }
      await this.pc.setLocalDescription(offer);
      this.callbacks.onSendSignal('offer', offer);
    } catch {
      this.callbacks.onLinkStateChange('failed');
    }
  }

  private bindChannel(ch: RTCDataChannel) {
    this.channel = ch;
    ch.binaryType = 'arraybuffer';
    ch.bufferedAmountLowThreshold = BUFFER_LOW_WATERMARK;

    ch.onopen = () => {
      this.callbacks.onLinkStateChange('connected');
      this.processOutgoingQueue();
    };

    ch.onclose = () => {
      this.abortAllActiveTransfers();
      if (!this.closed) {
        this.callbacks.onLinkStateChange('closed');
      }
    };

    ch.onerror = () => {
      this.abortAllActiveTransfers();
      if (!this.closed) {
        this.callbacks.onLinkStateChange('failed');
      }
    };

    ch.onmessage = (event) => {
      if (typeof event.data === 'string') {
        this.handleControlMessage(event.data);
      } else if (event.data instanceof ArrayBuffer) {
        this.handleBinaryChunk(event.data);
      }
    };
  }

  public async handleRemoteSignal(
    signalType: WSSignalType,
    payload: unknown,
  ): Promise<void> {
    if (this.closed) {
      return;
    }

    if (signalType === 'ice-candidate') {
      const candidate = payload as RTCIceCandidateInit | null;
      if (!candidate || !candidate.candidate) {
        return;
      }
      if (!this.remoteDescSet) {
        this.pendingCandidates.push(candidate);
        return;
      }
      try {
        await this.pc.addIceCandidate(new RTCIceCandidate(candidate));
      } catch (err) {
        // 单个虚拟网卡/IPv6/mDNS 候选失败不影响其他有效候选建连，仅告警忽略。
        console.warn('[lan-transfer] ignored invalid ICE candidate', err);
      }
      return;
    }

    try {
      if (signalType === 'offer') {
        await this.pc.setRemoteDescription(
          new RTCSessionDescription(payload as RTCSessionDescriptionInit),
        );
        this.remoteDescSet = true;
        await this.flushPendingCandidates();
        const answer = await this.pc.createAnswer();
        if (this.closed) {
          return;
        }
        await this.pc.setLocalDescription(answer);
        this.callbacks.onSendSignal('answer', answer);
      } else if (signalType === 'answer') {
        await this.pc.setRemoteDescription(
          new RTCSessionDescription(payload as RTCSessionDescriptionInit),
        );
        this.remoteDescSet = true;
        await this.flushPendingCandidates();
      }
    } catch (err) {
      console.warn('[lan-transfer] SDP negotiation failed', {
        signalType,
        err,
      });
      this.callbacks.onLinkStateChange('failed');
    }
  }

  private async flushPendingCandidates() {
    while (this.pendingCandidates.length > 0) {
      const candidate = this.pendingCandidates.shift();
      if (!candidate || !candidate.candidate) {
        continue;
      }
      try {
        await this.pc.addIceCandidate(new RTCIceCandidate(candidate));
      } catch (err) {
        console.warn('[lan-transfer] ignored queued ICE candidate', err);
      }
    }
  }

  public isChannelOpen(): boolean {
    return this.channel !== null && this.channel.readyState === 'open';
  }

  public sendText(id: string, content: string, sentAt: string): boolean {
    if (!this.isChannelOpen()) {
      return false;
    }
    this.sendControl({ type: 'text-message', id, content, sentAt });
    this.callbacks.onActivity();
    return true;
  }

  public enqueueFile(transferId: string, file: File) {
    this.outgoingQueue.push({ transferId, file });
    this.processOutgoingQueue();
  }

  public acceptIncoming(transferId: string) {
    if (this.activeIncoming !== null) {
      return;
    }
    const offer = this.pendingIncomingOffers.get(transferId);
    if (!offer || !this.isChannelOpen()) {
      return;
    }
    this.pendingIncomingOffers.delete(transferId);
    const now = Date.now();
    this.activeIncoming = {
      transferId,
      name: offer.name,
      size: offer.size,
      mimeType: offer.mimeType,
      chunks: [],
      receivedBytes: 0,
      startedAt: now,
      lastProgressAt: now,
    };
    this.callbacks.onTransferPatch(transferId, {
      status: 'transferring',
      transferredBytes: 0,
      speedBytesPerSec: 0,
    });
    this.sendControl({ type: 'file-accept', transferId });
    this.callbacks.onActivity();
  }

  public rejectIncoming(transferId: string) {
    this.pendingIncomingOffers.delete(transferId);
    this.callbacks.onTransferPatch(transferId, { status: 'rejected' });
    if (this.isChannelOpen()) {
      this.sendControl({
        type: 'file-reject',
        transferId,
        reason: 'user_rejected',
      });
    }
  }

  public cancelTransfer(transferId: string) {
    // 若在待发送队列中尚未开始，直接移除。
    const queuedIdx = this.outgoingQueue.findIndex(
      (item) => item.transferId === transferId,
    );
    if (queuedIdx >= 0) {
      this.outgoingQueue.splice(queuedIdx, 1);
      this.callbacks.onTransferPatch(transferId, {
        status: 'cancelled',
        speedBytesPerSec: 0,
      });
      return;
    }

    if (this.activeOutgoing?.transferId === transferId) {
      this.activeOutgoingCancelled = true;
      this.waitingAcceptId = null;
      this.callbacks.onTransferPatch(transferId, {
        status: 'cancelled',
        speedBytesPerSec: 0,
      });
      if (this.isChannelOpen()) {
        this.sendControl({ type: 'file-cancel', transferId });
      }
      this.activeOutgoing = null;
      this.processOutgoingQueue();
      return;
    }

    if (this.activeIncoming?.transferId === transferId) {
      this.activeIncoming = null;
      this.callbacks.onTransferPatch(transferId, {
        status: 'cancelled',
        speedBytesPerSec: 0,
      });
      if (this.isChannelOpen()) {
        this.sendControl({ type: 'file-cancel', transferId });
      }
    }
  }

  private processOutgoingQueue() {
    if (!this.isChannelOpen() || this.activeOutgoing !== null) {
      return;
    }
    const next = this.outgoingQueue.shift();
    if (!next) {
      return;
    }
    this.activeOutgoing = next;
    this.activeOutgoingCancelled = false;
    this.waitingAcceptId = next.transferId;

    this.sendControl({
      type: 'file-offer',
      transferId: next.transferId,
      name: next.file.name,
      size: next.file.size,
      mimeType: next.file.type || 'application/octet-stream',
    });
    this.callbacks.onActivity();
  }

  private async streamActiveOutgoing(item: OutgoingQueueItem) {
    const ch = this.channel;
    if (!ch || ch.readyState !== 'open') {
      return;
    }
    const total = item.file.size;
    const startedAt = Date.now();
    let offset = 0;
    let lastProgressAt = startedAt;

    this.callbacks.onTransferPatch(item.transferId, {
      status: 'transferring',
      transferredBytes: 0,
      speedBytesPerSec: 0,
    });

    try {
      while (offset < total) {
        if (
          this.closed ||
          this.activeOutgoingCancelled ||
          this.activeOutgoing?.transferId !== item.transferId ||
          ch.readyState !== 'open'
        ) {
          return;
        }

        if (ch.bufferedAmount >= BUFFER_HIGH_WATERMARK) {
          await this.waitForBufferLow(ch);
          if (
            this.closed ||
            this.activeOutgoingCancelled ||
            this.activeOutgoing?.transferId !== item.transferId ||
            ch.readyState !== 'open'
          ) {
            return;
          }
        }

        const slice = item.file.slice(offset, offset + CHUNK_SIZE_BYTES);
        const buf = await slice.arrayBuffer();
        if (
          this.closed ||
          this.activeOutgoingCancelled ||
          this.activeOutgoing?.transferId !== item.transferId ||
          ch.readyState !== 'open'
        ) {
          return;
        }

        ch.send(buf);
        offset += buf.byteLength;
        this.callbacks.onActivity();

        const now = Date.now();
        if (now - lastProgressAt >= 120 || offset >= total) {
          const elapsedSec = Math.max(0.05, (now - startedAt) / 1000);
          this.callbacks.onTransferPatch(item.transferId, {
            transferredBytes: offset,
            speedBytesPerSec: Math.round(offset / elapsedSec),
          });
          lastProgressAt = now;
        }
      }

      if (
        !this.closed &&
        !this.activeOutgoingCancelled &&
        this.activeOutgoing?.transferId === item.transferId &&
        ch.readyState === 'open'
      ) {
        this.sendControl({ type: 'file-complete', transferId: item.transferId });
        const elapsedSec = Math.max(0.05, (Date.now() - startedAt) / 1000);
        this.callbacks.onTransferPatch(item.transferId, {
          status: 'completed',
          transferredBytes: total,
          speedBytesPerSec: Math.round(total / elapsedSec),
        });
      }
    } finally {
      if (this.activeOutgoing?.transferId === item.transferId) {
        this.activeOutgoing = null;
        this.processOutgoingQueue();
      }
    }
  }

  private waitForBufferLow(ch: RTCDataChannel): Promise<void> {
    return new Promise((resolve) => {
      const cleanup = () => {
        ch.removeEventListener('bufferedamountlow', onLow);
        ch.removeEventListener('close', onLow);
      };
      const onLow = () => {
        cleanup();
        resolve();
      };
      ch.addEventListener('bufferedamountlow', onLow);
      ch.addEventListener('close', onLow);
    });
  }

  private handleControlMessage(raw: string) {
    let msg: ControlMessage;
    try {
      msg = JSON.parse(raw) as ControlMessage;
    } catch {
      return;
    }

    this.callbacks.onActivity();

    switch (msg.type) {
      case 'text-message':
        this.callbacks.onIncomingText({
          id: msg.id,
          peerId: this.remotePeerId,
          peerName: this.remotePeerName,
          direction: 'incoming',
          content: msg.content,
          sentAt: msg.sentAt || new Date().toISOString(),
        });
        break;

      case 'file-offer':
        if (
          !Number.isFinite(msg.size) ||
          msg.size < 0 ||
          msg.size > MAX_FILE_SIZE_BYTES
        ) {
          this.sendControl({
            type: 'file-reject',
            transferId: msg.transferId,
            reason: 'file_too_large',
          });
          break;
        }
        this.pendingIncomingOffers.set(msg.transferId, {
          name: msg.name,
          size: msg.size,
          mimeType: msg.mimeType || 'application/octet-stream',
        });
        this.callbacks.onTransferUpsert({
          transferId: msg.transferId,
          peerId: this.remotePeerId,
          peerName: this.remotePeerName,
          direction: 'incoming',
          name: msg.name,
          size: msg.size,
          mimeType: msg.mimeType || 'application/octet-stream',
          transferredBytes: 0,
          speedBytesPerSec: 0,
          status: 'pending_confirm',
          createdAt: new Date().toISOString(),
        });
        break;

      case 'file-accept':
        if (
          this.activeOutgoing &&
          this.waitingAcceptId === msg.transferId &&
          this.activeOutgoing.transferId === msg.transferId
        ) {
          this.waitingAcceptId = null;
          void this.streamActiveOutgoing(this.activeOutgoing);
        }
        break;

      case 'file-reject':
        if (this.activeOutgoing?.transferId === msg.transferId) {
          this.waitingAcceptId = null;
          this.callbacks.onTransferPatch(msg.transferId, {
            status: 'rejected',
            speedBytesPerSec: 0,
          });
          this.activeOutgoing = null;
          this.processOutgoingQueue();
        }
        break;

      case 'file-complete':
        if (this.activeIncoming?.transferId === msg.transferId) {
          const incoming = this.activeIncoming;
          this.activeIncoming = null;
          if (incoming.receivedBytes === incoming.size) {
            const blob = new Blob(incoming.chunks, { type: incoming.mimeType });
            const downloadUrl = URL.createObjectURL(blob);
            this.objectUrls.push(downloadUrl);
            const elapsedSec = Math.max(
              0.05,
              (Date.now() - incoming.startedAt) / 1000,
            );
            this.callbacks.onTransferPatch(msg.transferId, {
              status: 'completed',
              transferredBytes: incoming.size,
              speedBytesPerSec: Math.round(incoming.size / elapsedSec),
              downloadUrl,
            });
            triggerBrowserDownload(downloadUrl, incoming.name);
          } else {
            this.callbacks.onTransferPatch(msg.transferId, {
              status: 'cancelled',
              speedBytesPerSec: 0,
            });
          }
        }
        break;

      case 'file-cancel':
        if (this.activeIncoming?.transferId === msg.transferId) {
          this.activeIncoming = null;
          this.callbacks.onTransferPatch(msg.transferId, {
            status: 'cancelled',
            speedBytesPerSec: 0,
          });
        } else if (this.pendingIncomingOffers.has(msg.transferId)) {
          this.pendingIncomingOffers.delete(msg.transferId);
          this.callbacks.onTransferPatch(msg.transferId, {
            status: 'cancelled',
            speedBytesPerSec: 0,
          });
        } else if (this.activeOutgoing?.transferId === msg.transferId) {
          this.activeOutgoingCancelled = true;
          this.waitingAcceptId = null;
          this.callbacks.onTransferPatch(msg.transferId, {
            status: 'cancelled',
            speedBytesPerSec: 0,
          });
          this.activeOutgoing = null;
          this.processOutgoingQueue();
        }
        break;
    }
  }

  private handleBinaryChunk(chunk: ArrayBuffer) {
    const incoming = this.activeIncoming;
    if (!incoming) {
      return;
    }
    if (incoming.receivedBytes + chunk.byteLength > incoming.size) {
      this.activeIncoming = null;
      this.callbacks.onTransferPatch(incoming.transferId, {
        status: 'cancelled',
        speedBytesPerSec: 0,
      });
      this.sendControl({ type: 'file-cancel', transferId: incoming.transferId });
      return;
    }
    incoming.chunks.push(chunk);
    incoming.receivedBytes += chunk.byteLength;
    this.callbacks.onActivity();

    const now = Date.now();
    if (
      now - incoming.lastProgressAt >= 120 ||
      incoming.receivedBytes >= incoming.size
    ) {
      const elapsedSec = Math.max(0.05, (now - incoming.startedAt) / 1000);
      this.callbacks.onTransferPatch(incoming.transferId, {
        transferredBytes: incoming.receivedBytes,
        speedBytesPerSec: Math.round(incoming.receivedBytes / elapsedSec),
      });
      incoming.lastProgressAt = now;
    }
  }

  private abortAllActiveTransfers() {
    if (this.activeOutgoing) {
      const id = this.activeOutgoing.transferId;
      this.activeOutgoingCancelled = true;
      this.activeOutgoing = null;
      this.waitingAcceptId = null;
      this.callbacks.onTransferPatch(id, {
        status: 'cancelled',
        speedBytesPerSec: 0,
      });
    }
    while (this.outgoingQueue.length > 0) {
      const queued = this.outgoingQueue.shift();
      if (queued) {
        this.callbacks.onTransferPatch(queued.transferId, {
          status: 'cancelled',
          speedBytesPerSec: 0,
        });
      }
    }
    if (this.activeIncoming) {
      const id = this.activeIncoming.transferId;
      this.activeIncoming = null;
      this.callbacks.onTransferPatch(id, {
        status: 'cancelled',
        speedBytesPerSec: 0,
      });
    }
    this.pendingIncomingOffers.forEach((_, transferId) => {
      this.callbacks.onTransferPatch(transferId, {
        status: 'cancelled',
        speedBytesPerSec: 0,
      });
    });
    this.pendingIncomingOffers.clear();
  }

  private sendControl(msg: ControlMessage) {
    if (this.channel && this.channel.readyState === 'open') {
      this.channel.send(JSON.stringify(msg));
    }
  }

  public close() {
    if (this.closed) {
      return;
    }
    this.closed = true;
    this.activeOutgoingCancelled = true;
    this.activeOutgoing = null;
    this.activeIncoming = null;
    this.outgoingQueue.length = 0;
    this.pendingIncomingOffers.clear();
    if (this.channel) {
      try {
        this.channel.close();
      } catch {
        // ignore
      }
      this.channel = null;
    }
    try {
      this.pc.close();
    } catch {
      // ignore
    }
    this.objectUrls.forEach((url) => URL.revokeObjectURL(url));
    this.objectUrls.length = 0;
  }
}
