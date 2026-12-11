// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { useEffect, useState } from "react";
import { useNavigate, useSearchParams } from "react-router-dom";
import {
	Alert,
	Button,
	LoginShell,
	AnimatedBackground,
	PageFooter,
	i18nT,
} from "@kkcore/web";
import { setToken } from "../lib/api";
import { Logo } from "../Logo";
import { brandTagline, PRODUCT_NAME } from "../brand/product";

function oauthErrorMessage(code: string) {
	if (code === "disabled") return i18nT("status.accountDisabled");
	if (code === "oidc") return i18nT("toast.ssoLoginFailed");
	return code;
}

export function SsoCallback() {
	const [params] = useSearchParams();
	const nav = useNavigate();
	const [err, setErr] = useState("");

	useEffect(() => {
		const oauthErr = params.get("error");
		if (oauthErr) {
			setErr(oauthErrorMessage(oauthErr));
			return;
		}
		const token = params.get("token");
		if (!token) {
			setErr(i18nT("u.44656ef2a7"));
			return;
		}
		setToken(token);
		nav("/", { replace: true });
	}, [params, nav]);

	if (err) {
		return (
			<LoginShell
				className="fade-in"
				brandTitle={PRODUCT_NAME}
				brandTagline={brandTagline()}
				logo={<Logo />}
				background={<AnimatedBackground className="ambient-bg-login" />}
				footer={<PageFooter />}
				error={err}
				cardSubtitle={i18nT("toast.ssoLoginFailed")}
			>
				<div className="form-stack">
					<Alert tone="error">{err}</Alert>
					<Button
						className="btn-block"
						onClick={() => nav("/login", { replace: true })}
					>
						{i18nT("u.f2fe4ecc0f")}
					</Button>
				</div>
			</LoginShell>
		);
	}

	return <p className="loading">{i18nT("u.33573b2fbf")}</p>;
}
