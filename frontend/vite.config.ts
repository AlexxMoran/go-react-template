import { sentryVitePlugin } from "@sentry/vite-plugin";
import react from "@vitejs/plugin-react";
import { resolve } from "path";
import { defineConfig } from "vitest/config";

const apiProxyTarget = process.env.VITE_API_PROXY_TARGET || "http://localhost:3000";

// Only the release image build has the token. Source maps are then made for
// Sentry alone: uploaded, deleted from dist and never served by the site.
const sentryAuthToken = process.env.SENTRY_AUTH_TOKEN;

export default defineConfig({
  plugins: [
    react(),
    sentryAuthToken
      ? sentryVitePlugin({
          authToken: sentryAuthToken,
          org: process.env.SENTRY_ORG,
          project: process.env.SENTRY_PROJECT,
          release: { name: process.env.VITE_SENTRY_RELEASE },
          sourcemaps: { filesToDeleteAfterUpload: ["./dist/**/*.map"] },
          telemetry: false
        })
      : null
  ],
  build: {
    sourcemap: sentryAuthToken ? "hidden" : false
  },
  resolve: {
    alias: {
      "@app": resolve(__dirname, "src/app"),
      "@entities": resolve(__dirname, "src/entities"),
      "@features": resolve(__dirname, "src/features"),
      "@pages": resolve(__dirname, "src/pages"),
      "@shared": resolve(__dirname, "src/shared")
    }
  },
  test: {
    include: ["test/**/*.test.{mjs,ts,tsx}"],
    // Screen tests draw whole screens with the full theme; run side by side
    // they can need more than the default five seconds.
    testTimeout: 15000
  },
  server: {
    proxy: {
      "/api": {
        target: apiProxyTarget,
        changeOrigin: true,
        secure: false
      }
    },
    port: 4200,
    open: !process.env.VITE_API_PROXY_TARGET
  }
});
