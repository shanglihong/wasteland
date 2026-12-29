export type {
  ConnectionStatus,
  DeviceType,
  LanFileTransfer,
  LanPeer,
  LanRoom,
  LanTextMessage,
  TransferDirection,
  TransferFileStatus,
} from './model/types';
export {
  MAX_FILE_SIZE_BYTES,
  MAX_TEXT_MESSAGE_BYTES,
  detectLocalDevice,
  formatFileSize,
  formatSpeed,
  formatTimeShort,
  generateRoomCode,
  getTransferProgress,
  getTransferStatusLabel,
  isValidRoomCode,
  normalizeRoomCode,
} from './lib/format';
export {
  DEMO_ROOM_CODE,
  useMockLanTransfer,
  type MockLanTransferOptions,
  type RoomActionResult,
  type SendFilesResult,
  type SendTextResult,
} from './model/useMockLanTransfer';
export {
  DeviceTypeIcon,
  type DeviceTypeIconProps,
} from './ui/DeviceTypeIcon';
