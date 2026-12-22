import { EAppRoutes } from "@shared/constants/appRoutes";
import { useSession } from "@entities/session";
import { observer } from "mobx-react-lite";
import type { ComponentType, FC, PropsWithChildren } from "react";
import { Navigate, useLocation } from "react-router";

export function withAuth<P extends object>(WrappedComponent: ComponentType<P>): FC<PropsWithChildren<P>> {
  const ProtectedComponent: FC<P> = observer((props) => {
    const session = useSession();
    const { pathname, search, hash } = useLocation();

    if (!session.isAuthenticated) {
      return <Navigate to={EAppRoutes.Login} state={{ from: `${pathname}${search}${hash}` }} replace />;
    }

    return <WrappedComponent {...props} />;
  });

  return ProtectedComponent;
}
