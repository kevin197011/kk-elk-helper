// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { ReactNode } from "react";
import { ThemeToggle } from "../theme";
import { LocaleToggle } from "./LocaleToggle";
import { t } from "../i18n";

function splitErrorLines(error: string): { body: string; meta: string } {
	const nl = error.indexOf("\n");
	if (nl < 0) return { body: error, meta: "" };
	return { body: error.slice(0, nl), meta: error.slice(nl + 1).trim() };
}

export type LoginShellProps = {
	brandTitle: string;
	brandTagline: string;
	features?: string[];
	logo: ReactNode;
	/** login card body (form, OIDC button, etc.) */
	children: ReactNode;
	cardTitle?: string;
	cardSubtitle?: string;
	error?: string;
	background?: ReactNode;
	footer?: ReactNode;
	/** hide theme toggle in topbar */
	hideThemeToggle?: boolean;
	topbarExtra?: ReactNode;
	className?: string;
};

/**
 * Shared login page chrome. Auth / OIDC / token handling stays in the product.
 * Expects existing `.login-page` / `.login-layout` / `.login-hero` theme styles.
 */
export function LoginShell({
	brandTitle,
	brandTagline,
	features,
	logo,
	children,
	cardTitle,
	cardSubtitle,
	error,
	background,
	footer,
	hideThemeToggle,
	topbarExtra,
	className = "",
}: LoginShellProps) {
	const title = cardTitle ?? t("auth.login");
	return (
		<div className={`login-page ${className}`.trim()}>
			{background}
			<div className="login-topbar">
				{topbarExtra}
				{!hideThemeToggle && (
					<>
						<LocaleToggle />
						<ThemeToggle />
					</>
				)}
			</div>
			<div className="login-layout">
				<div className="login-hero">
					<div className="login-hero-icon">{logo}</div>
					<h1>{brandTitle}</h1>
					<p className="login-hero-tagline">{brandTagline}</p>
					{features && features.length > 0 && (
						<ul className="login-features">
							{features.map((f) => (
								<li key={f}>{f}</li>
							))}
						</ul>
					)}
				</div>
				<div className="login-card card">
					<h2>{title}</h2>
					{cardSubtitle && <p className="login-sub">{cardSubtitle}</p>}
					{error && (
						<p className="login-error" role="alert">
							{(() => {
								const { body, meta } = splitErrorLines(error);
								return (
									<>
										<span className="login-error-body">{body}</span>
										{meta ? <span className="login-error-meta">{meta}</span> : null}
									</>
								);
							})()}
						</p>
					)}
					{children}
				</div>
			</div>
			{footer}
		</div>
	);
}
