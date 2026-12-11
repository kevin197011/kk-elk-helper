// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { SubmitEvent, ReactNode } from "react";
import { t } from "../i18n";
import { Input } from "./Input";

export type LocalLoginFormProps = {
	loading?: boolean;
	onSubmit: (username: string, password: string) => void | Promise<void>;
	/** Single SSO button. Ignored when `oidc` is set. */
	oidcEnabled?: boolean;
	onOidc?: () => void;
	oidcLabel?: string;
	/** Custom SSO block (e.g. multiple providers). Renders after the divider. */
	oidc?: ReactNode;
	/** Extra under the form (public catalog link, etc.). */
	after?: ReactNode;
	submitLabel?: string;
	loadingLabel?: string;
	usernamePlaceholder?: string;
	passwordPlaceholder?: string;
};

/**
 * Shared local username/password form. Token, config fetch, and redirects stay in the product.
 */
export function LocalLoginForm({
	loading,
	onSubmit,
	oidcEnabled,
	onOidc,
	oidcLabel = t("auth.sso"),
	oidc,
	after,
	submitLabel = t("auth.login"),
	loadingLabel = t("auth.loggingIn"),
	usernamePlaceholder = "username",
	passwordPlaceholder = "password",
}: LocalLoginFormProps) {
	async function handleSubmit(e: SubmitEvent<HTMLFormElement>) {
		e.preventDefault();
		const fd = new FormData(e.currentTarget);
		await onSubmit(String(fd.get("username") || ""), String(fd.get("password") || ""));
	}

	const customOidc = Array.isArray(oidc) ? (oidc.length > 0 ? oidc : null) : oidc;
	const oidcBlock =
		customOidc ??
		(oidcEnabled && onOidc ? (
			<button type="button" className="btn btn-secondary btn-block" onClick={onOidc}>
				{oidcLabel}
			</button>
		) : null);

	return (
		<>
			<form onSubmit={(e) => void handleSubmit(e)}>
				<Input
					label={t("auth.username")}
					id="username"
					name="username"
					placeholder={usernamePlaceholder}
					required
					autoComplete="username"
					autoFocus
				/>
				<Input
					label={t("auth.password")}
					id="password"
					name="password"
					type="password"
					placeholder={passwordPlaceholder}
					required
					autoComplete="current-password"
				/>
				<button type="submit" className="btn btn-block" disabled={loading}>
					{loading ? loadingLabel : submitLabel}
				</button>
			</form>
			{oidcBlock && (
				<>
					<div className="login-divider">{t("common.or")}</div>
					{oidcBlock}
				</>
			)}
			{after}
		</>
	);
}
