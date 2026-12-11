// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { useEffect, useState } from "react";
import { useNavigate, useSearchParams } from "react-router-dom";
import {
	LoginShell,
	AnimatedBackground,
	PageFooter,
	LocalLoginForm,
	oidcLogin,
	i18nT,
	formatApiError,
} from "@kkcore/web";
import { api, loginErrorMessage, setToken } from "../lib/api";
import { Logo } from "../Logo";
import { brandTagline, PRODUCT_NAME } from "../brand/product";
import type { SSOProviderPublic } from "../lib/types";

function oauthErrorMessage(code: string) {
	if (code === "disabled") return i18nT("status.accountDisabled");
	if (code === "oidc") return i18nT("toast.ssoLoginFailed");
	return code;
}

export function Login() {
	const nav = useNavigate();
	const [params] = useSearchParams();
	const [err, setErr] = useState("");
	const [loading, setLoading] = useState(false);
	const [oidc, setOidc] = useState<{ id: number; name: string } | null>(null);

	useEffect(() => {
		const t = params.get("token");
		if (t) {
			setToken(t);
			nav("/", { replace: true });
			return;
		}
		const oauthErr = params.get("error");
		if (oauthErr) {
			setErr(oauthErrorMessage(oauthErr));
			return;
		}
		api<{ items?: SSOProviderPublic[]; data?: SSOProviderPublic[] }>(
			"/auth/sso/providers",
		)
			.then((res) => {
				const list = (res.items ?? res.data ?? []).filter(
					(p) => p.type === "oidc",
				);
				const primary = list.length
					? [...list].sort((a, b) => a.id - b.id)[0]
					: null;
				setOidc(primary ? { id: primary.id, name: primary.name } : null);
			})
			.catch(() => undefined);
	}, [params, nav]);

	async function onSubmit(username: string, password: string) {
		setErr("");
		setLoading(true);
		try {
			const res = await api<{ token?: string; data?: { token?: string } }>(
				"/auth/login",
				{
					method: "POST",
					body: JSON.stringify({ username, password }),
				},
			);
			const token = res.token ?? res.data?.token;
			if (!token) throw new Error(i18nT("toast.loginFailed"));
			setToken(token);
			nav("/", { replace: true });
		} catch (ex: unknown) {
			const msg = formatApiError(ex) || i18nT("toast.loginFailed");
			setErr(loginErrorMessage(msg));
		} finally {
			setLoading(false);
		}
	}

	return (
		<LoginShell
			className="fade-in"
			brandTitle={PRODUCT_NAME}
			brandTagline={brandTagline()}
			features={[
				i18nT("hint.multiEs"),
				i18nT("hint.ruleScheduleWebhook"),
				i18nT("auth.localPlusOidc"),
			]}
			logo={<Logo />}
			background={<AnimatedBackground className="ambient-bg-login" />}
			footer={<PageFooter />}
			error={err}
			cardSubtitle={i18nT("action.enterElk")}
		>
			<LocalLoginForm
				loading={loading}
				onSubmit={onSubmit}
				oidcEnabled={!!oidc}
				oidcLabel={
					oidc ? i18nT("tpl.156c7dead7", { p0: oidc.name }) : i18nT("auth.sso")
				}
				onOidc={
					oidc
						? () => oidcLogin(`/api/v1/auth/sso/oidc/${oidc.id}/login`)
						: undefined
				}
			/>
		</LoginShell>
	);
}
