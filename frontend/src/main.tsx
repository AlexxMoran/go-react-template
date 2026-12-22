import { initErrorTracking } from "@app/error-tracking";
import { App } from "@app/index";
import { reloadOnStaleBuild } from "@app/stale-build-reload";
import { i18nReady } from "@shared/config/i18n/config";
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { BrowserRouter } from "react-router";

initErrorTracking();
reloadOnStaleBuild();

const root = document.getElementById("root");

void i18nReady.then(() =>
  createRoot(root!).render(
    <StrictMode>
      <BrowserRouter>
        <App />
      </BrowserRouter>
    </StrictMode>
  )
);
