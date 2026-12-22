import { AppLayout } from "@app/layout/app-layout";
import { NotFoundPage } from "@pages/not-found";
import { EAppRoutes } from "@shared/constants/appRoutes";
import { lazy, type FC } from "react";
import { Route, Routes } from "react-router";

import { withAuth } from "./with-auth";

const HomePage = lazy(async () => ({ default: (await import("@pages/home")).HomePage }));
const LoginPage = lazy(async () => ({ default: (await import("@pages/login")).LoginPage }));
const RegisterPage = lazy(async () => ({ default: (await import("@pages/register")).RegisterPage }));
const ForgotPasswordPage = lazy(async () => ({ default: (await import("@pages/password-reset")).ForgotPasswordPage }));
const ResetPasswordPage = lazy(async () => ({ default: (await import("@pages/password-reset")).ResetPasswordPage }));
const ProfilePage = lazy(async () => ({ default: (await import("@pages/profile")).ProfilePage }));

const HomePageWithAuth = withAuth(HomePage);
const ProfilePageWithAuth = withAuth(ProfilePage);

export const Pages: FC = () => (
  <Routes>
    <Route element={<AppLayout />}>
      <Route path={EAppRoutes.Home} element={<HomePageWithAuth />} />
      <Route path={EAppRoutes.Login} element={<LoginPage />} />
      <Route path={EAppRoutes.Register} element={<RegisterPage />} />
      <Route path={EAppRoutes.ForgotPassword} element={<ForgotPasswordPage />} />
      <Route path={EAppRoutes.ResetPassword} element={<ResetPasswordPage />} />
      <Route path={EAppRoutes.Profile} element={<ProfilePageWithAuth />} />
      <Route path="*" element={<NotFoundPage />} />
    </Route>
  </Routes>
);
