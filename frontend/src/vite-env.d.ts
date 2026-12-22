/// <reference types="vite/client" />

interface ImportMetaEnv {
  // Both are set when the release image is built; without a DSN nothing is reported.
  readonly VITE_SENTRY_DSN?: string;
  readonly VITE_SENTRY_RELEASE?: string;
}

interface ImportMeta {
  readonly env: ImportMetaEnv;
}
