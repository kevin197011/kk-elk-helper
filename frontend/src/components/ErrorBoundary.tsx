// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { i18nT } from "@kkcore/web";
import { Component, type ErrorInfo, type ReactNode } from "react";

type Props = { children: ReactNode };
type State = { hasError: boolean; error?: Error };

export class ErrorBoundary extends Component<Props, State> {
	state: State = { hasError: false };

	static getDerivedStateFromError(error: Error): State {
		return { hasError: true, error };
	}

	componentDidCatch(error: Error, errorInfo: ErrorInfo) {
		console.error("Uncaught error:", error, errorInfo);
	}

	render() {
		if (this.state.hasError) {
			return (
				<div
					className="page fade-in"
					style={{ padding: "3rem 1.5rem", textAlign: "center" }}
				>
					<h2>{i18nT("u.f0935b9d9d")}</h2>
					<p className="muted">
						{this.state.error?.message || i18nT("toast.unknownRefresh")}
					</p>
					<button
						type="button"
						className="btn"
						onClick={() => window.location.reload()}
					>
						{i18nT("u.5a5a7a890c")}
					</button>
				</div>
			);
		}
		return this.props.children;
	}
}
