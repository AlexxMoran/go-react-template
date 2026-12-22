import { IconContext } from "@phosphor-icons/react";
import { ShellBaseline } from "@shared/ui/shell-baseline";
import { Suspense, type FC } from "react";
import { Outlet } from "react-router";

import { AppShell } from "../app-shell";
import { PageFallback } from "../page-fallback";
import { AppHeader } from "./header";
import { AppTabBar } from "./tab-bar";

const ICONS = { weight: "regular", size: 20 } as const;

export const AppLayout: FC = () => (
  <>
    <ShellBaseline />
    <IconContext.Provider value={ICONS}>
      <AppShell header={<AppHeader />} tabBar={<AppTabBar />}>
        <Suspense fallback={<PageFallback />}>
          <Outlet />
        </Suspense>
      </AppShell>
    </IconContext.Provider>
  </>
);
