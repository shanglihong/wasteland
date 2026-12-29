import { apiClient } from '@/shared/api';
import type {
  DeviceType,
  LanPeer,
  LanRoom,
  MyActiveRoom,
  RoomCloseReason,
} from '../model/types';

export type WSSignalType = 'offer' | 'answer' | 'ice-candidate';

export interface WSServerEvent {
  type:
    | 'welcome'
    | 'peer-joined'
    | 'peer-left'
    | 'room-closed'
    | 'signal'
    | 'error';
  self?: LanPeer;
  room?: LanRoom;
  peers?: LanPeer[];
  peer?: LanPeer;
  peerId?: string;
  code?: string;
  reason?: RoomCloseReason;
  fromPeerId?: string;
  signalType?: WSSignalType;
  payload?: unknown;
  message?: string;
}

export interface GetMyRoomResponse {
  room: MyActiveRoom | null;
}

export interface CreateRoomResponse {
  code: string;
  creatorName: string;
  createdAt: string;
}

export interface CloseRoomResponse {
  code: string;
  closed: boolean;
}

export interface BuildWSUrlParams {
  roomCode: string;
  displayName?: string;
  deviceLabel?: string;
  deviceType: DeviceType;
}

export function getMyLanTransferRoom(): Promise<GetMyRoomResponse> {
  return apiClient.get<GetMyRoomResponse>('/api/lan-transfer/rooms/mine');
}

export function createLanTransferRoom(): Promise<CreateRoomResponse> {
  return apiClient.post<CreateRoomResponse>('/api/lan-transfer/rooms');
}

export function closeLanTransferRoom(code: string): Promise<CloseRoomResponse> {
  return apiClient.delete<CloseRoomResponse>(
    `/api/lan-transfer/rooms/${encodeURIComponent(code)}`,
  );
}

export function buildLanTransferWSUrl(params: BuildWSUrlParams): string {
  const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
  const url = new URL(`${protocol}//${window.location.host}/api/lan-transfer/ws`);
  url.searchParams.set('room', params.roomCode);
  if (params.displayName?.trim()) {
    url.searchParams.set('displayName', params.displayName.trim());
  }
  if (params.deviceLabel?.trim()) {
    url.searchParams.set('deviceLabel', params.deviceLabel.trim());
  }
  url.searchParams.set('deviceType', params.deviceType);
  return url.toString();
}
