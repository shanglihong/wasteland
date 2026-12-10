/// <reference types="vite/client" />

interface ImportMetaEnv {
  readonly VITE_FEISHU_CLIENT_ID?: string;
  readonly VITE_FEISHU_REDIRECT_URI?: string;
  readonly VITE_FEISHU_OAUTH_BASE_URL?: string;
  readonly VITE_FEISHU_QR_GOTO?: string;
}

interface ImportMeta {
  readonly env: ImportMetaEnv;
}
