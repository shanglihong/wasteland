import { ApiError, apiClient, isRecord, readTrimmedString } from '@/shared/api';
import {
  createDefaultReadingConnectors,
  type ReadingConnectorsConfig,
} from '../model/connectors';

const CONNECTORS_ENDPOINT = '/api/reading/connectors';
const WEREAD_IMPORT_ENDPOINT = '/api/reading/connectors/weread-import';
const INVALID_RESPONSE_CODE = 'READING_CONNECTORS_INVALID_RESPONSE';

function parseReadingConnectorsPayload(raw: unknown): ReadingConnectorsConfig {
  if (!isRecord(raw) || !isRecord(raw.wereadImport)) {
    throw new ApiError(
      '服务端返回的连接器配置格式无效',
      502,
      INVALID_RESPONSE_CODE,
    );
  }
  const enabled = raw.wereadImport.enabled;
  if (typeof enabled !== 'boolean') {
    throw new ApiError(
      '服务端返回的连接器开关格式无效',
      502,
      INVALID_RESPONSE_CODE,
    );
  }

  const base = createDefaultReadingConnectors();
  return {
    wereadImport: {
      ...base.wereadImport,
      enabled,
    },
    updatedAt: readTrimmedString(raw.wereadImport.updatedAt),
  };
}

export async function fetchReadingConnectors(
  signal?: AbortSignal,
): Promise<ReadingConnectorsConfig> {
  const data = await apiClient.get<unknown>(CONNECTORS_ENDPOINT, { signal });
  return parseReadingConnectorsPayload(data);
}

export async function updateWeReadImportConnector(
  enabled: boolean,
  signal?: AbortSignal,
): Promise<ReadingConnectorsConfig> {
  const data = await apiClient.put<unknown>(
    WEREAD_IMPORT_ENDPOINT,
    { enabled },
    { signal },
  );
  return parseReadingConnectorsPayload(data);
}
