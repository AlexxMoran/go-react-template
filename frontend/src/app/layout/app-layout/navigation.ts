import { EAppRoutes } from "@shared/constants/appRoutes";

export type TAppSection = "home" | "profile";

export interface IAppNavigationItem {
  section: TAppSection;
  labelKey: string;
  to: string;
  exact?: boolean;
}

const HOME: IAppNavigationItem = { section: "home", labelKey: "nav_home", to: EAppRoutes.Home, exact: true };
const PROFILE: IAppNavigationItem = { section: "profile", labelKey: "nav_profile", to: EAppRoutes.Profile };

// The header carries the main sections; on a phone the tab bar also holds the
// profile. A guest only sees the sign-in screens, so gets neither.
export const appNavigation = (isSignedIn: boolean) => ({
  header: isSignedIn ? [HOME] : [],
  tabBar: isSignedIn ? [HOME, PROFILE] : []
});
