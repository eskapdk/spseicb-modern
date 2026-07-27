/// <reference types="vite/client" />

interface ImportMetaEnv {
  /** Base URL of the API gateway. Empty in dev so the Vite proxy handles /api. */
  readonly VITE_API_BASE_URL?: string;
}

interface ImportMeta {
  readonly env: ImportMetaEnv;
}
