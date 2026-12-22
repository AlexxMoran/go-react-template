import { reportRenderError } from "@app/error-tracking";
import { Component, type ErrorInfo, type ReactNode } from "react";

import { ErrorFallback } from "./error-fallback";

interface IAppErrorBoundaryProps {
  children: ReactNode;
  // Navigating elsewhere clears the error, so one broken screen does not lock the app.
  resetKey: string;
}

interface IAppErrorBoundaryState {
  hasError: boolean;
  resetKey: string;
}

export class AppErrorBoundary extends Component<IAppErrorBoundaryProps, IAppErrorBoundaryState> {
  state: IAppErrorBoundaryState = { hasError: false, resetKey: this.props.resetKey };

  // Runs before rendering the new page, so an error that page throws is kept
  // instead of being cleared after the fact and thrown a second time.
  static getDerivedStateFromProps(
    props: IAppErrorBoundaryProps,
    state: IAppErrorBoundaryState
  ): Partial<IAppErrorBoundaryState> | null {
    return props.resetKey === state.resetKey ? null : { hasError: false, resetKey: props.resetKey };
  }

  static getDerivedStateFromError(): Partial<IAppErrorBoundaryState> {
    return { hasError: true };
  }

  componentDidCatch(error: unknown, errorInfo: ErrorInfo) {
    reportRenderError(error, errorInfo);
  }

  render() {
    return this.state.hasError ? <ErrorFallback /> : this.props.children;
  }
}
