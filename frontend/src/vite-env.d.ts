/// <reference types="vite/client" />

interface ImportMetaEnv {
  readonly VITE_HOME_BG_URL?: string;
}

interface ImportMeta {
  readonly env: ImportMetaEnv;
}
