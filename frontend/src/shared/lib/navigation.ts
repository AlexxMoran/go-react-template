import { EAppRoutes } from "@shared/constants/appRoutes";

export const parseRouteId = (value: string | undefined): number | null => {
  const id = /^[1-9]\d*$/.test(value ?? "") ? Number(value) : NaN;
  return Number.isSafeInteger(id) ? id : null;
};

const SITE = "https://site.invalid";
const SIGN_IN_PAGES: string[] = [EAppRoutes.Login, EAppRoutes.Register];

export const returnPathFrom = (state: unknown): string | null => {
  const from = (state as { from?: unknown } | null)?.from;
  if (typeof from !== "string" || !from.startsWith("/")) {
    return null;
  }
  const url = new URL(from, SITE);
  return url.origin === SITE && !SIGN_IN_PAGES.includes(url.pathname)
    ? `${url.pathname}${url.search}${url.hash}`
    : null;
};

// Where signing in leads: back to the page the person came from, otherwise home.
export const signInDestination = (state: unknown): string => returnPathFrom(state) ?? EAppRoutes.Home;

interface INavigationTarget<TSection extends string> {
  section: TSection;
  // Null when the section cannot be opened yet; it never counts as current.
  to: string | null;
  // Current only on this exact address, not on the addresses below it.
  exact?: boolean;
}

const trimSlash = (path: string) => (path.length > 1 ? path.replace(/\/+$/, "") : path);

// The section the address belongs to: the deepest one whose address it starts with.
export const activeNavigationSection = <TSection extends string>(
  pathname: string,
  items: INavigationTarget<TSection>[]
): TSection | null => {
  const path = trimSlash(pathname);
  let best: INavigationTarget<TSection> | null = null;
  for (const item of items) {
    if (item.to === null) {
      continue;
    }
    const target = trimSlash(item.to);
    const matches = item.exact ? path === target : path === target || path.startsWith(`${target}/`);
    if (matches && (!best || target.length > trimSlash(best.to ?? "").length)) {
      best = item;
    }
  }
  return best?.section ?? null;
};
