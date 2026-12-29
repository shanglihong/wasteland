export type DeviceType = 'desktop' | 'mobile' | 'tablet';

export type ConnectionStatus = 'idle' | 'connecting' | 'connected';

export interface LanRoom {
  code: string;
  creatorName: string;
  createdAt: string;
}

export interface LanPeer {
  id: string;
  roomCode: string;
  userId: number;
  isGuest: boolean;
  isHost: boolean;
  displayName: string;
  avatarUrl?: string;
  deviceLabel: string;
  deviceType: DeviceType;
  joinedAt: string;
}

export type TransferDirection = 'outgoing' | 'incoming';

export type TransferFileStatus =
  | 'pending_confirm'
  | 'transferring'
  | 'completed'
  | 'rejected'
  | 'cancelled';

export interface LanFileTransfer {
  transferId: string;
  peerId: string;
  peerName: string;
  direction: TransferDirection;
  name: string;
  size: number;
  mimeType: string;
  transferredBytes: number;
  speedBytesPerSec: number;
  status: TransferFileStatus;
  createdAt: string;
  downloadUrl?: string;
}

export interface LanTextMessage {
  id: string;
  peerId: string;
  peerName: string;
  direction: TransferDirection;
  content: string;
  sentAt: string;
}
