// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { SubmitEvent, useCallback, useEffect, useState } from "react";
import {
	OtelSettingsCard,
	OTEL_SETTINGS_TABS,
	SSO_SETTINGS_TABS,
	Tabs,
	Alert,
	Button,
	Input,
	OIDCSettingsFields,
	PageHeader,
	Toggle,
	type OIDCSettingsValue,
	i18nT,
} from "@kkcore/web";
import { api } from "../lib/api";
import { errMsg, unwrapData } from "../lib/util";
import type { SSOAdminProvider, SSOProviderConfig } from "../lib/types";
import { CleanupSettingsPanel } from "../components/CleanupSettingsPanel";

type FormState = {
	providerId: number | null;
	name: string;
	oidc: OIDCSettingsValue;
	secretSet: boolean;
	scopesStr: string;
	usernameClaim: string;
	skipTls: boolean;
};

const EMPTY: FormState = {
	providerId: null,
	name: "KKSSO",
	oidc: {
		enabled: false,
		issuer: "",
		clientId: "",
		redirectUrl: "",
		defaultRole: "viewer",
		bootstrapAdminSub: "",
	},
	secretSet: false,
	scopesStr: "openid,profile,email",
	usernameClaim: "preferred_username",
	skipTls: false,
};

function fromProvider(p: SSOAdminProvider): FormState {
	const cfg = (p.config || {}) as SSOProviderConfig;
	return {
		providerId: p.id,
		name: p.name || "KKSSO",
		oidc: {
			enabled: p.enabled,
			issuer: cfg.issuer || "",
			clientId: cfg.client_id || "",
			redirectUrl: cfg.redirect_url || "",
			defaultRole: "viewer",
			bootstrapAdminSub: "",
		},
		secretSet: !!cfg.client_secret_set || !!cfg.client_secret,
		scopesStr: (cfg.scopes || ["openid", "profile", "email"]).join(","),
		usernameClaim: cfg.username_claim || "preferred_username",
		skipTls: !!cfg.skip_tls_verify,
	};
}

/** Prefer lowest id as the single OIDC config (platform RP style). */
function pickPrimary(list: SSOAdminProvider[]): SSOAdminProvider | null {
	if (!list.length) return null;
	return [...list].sort((a, b) => a.id - b.id)[0];
}

export function Settings() {
	const [settingsTab, setSettingsTab] = useState<
		"main" | "sso" | "otel" | "oo-logs"
	>("main");
	const [st, setSt] = useState<FormState | null>(null);
	const [extras, setExtras] = useState<SSOAdminProvider[]>([]);
	const [oidcSecret, setOidcSecret] = useState("");
	const [err, setErr] = useState("");
	const [ok, setOk] = useState("");
	const [saving, setSaving] = useState(false);

	const load = useCallback(async () => {
		const res = await api<{
			data?: SSOAdminProvider[];
			items?: SSOAdminProvider[];
		}>("/sso/providers");
		const list = unwrapData<SSOAdminProvider[]>(res) ?? [];
		const primary = pickPrimary(list);
		setExtras(primary ? list.filter((p) => p.id !== primary.id) : []);
		setSt(primary ? fromProvider(primary) : { ...EMPTY });
		setOidcSecret("");
	}, []);

	useEffect(() => {
		void load().catch((e: unknown) =>
			setErr(errMsg(e, i18nT("toast.loadFailed"))),
		);
	}, [load]);

	async function onSave(e: SubmitEvent) {
		e.preventDefault();
		if (!st) return;
		setErr("");
		setOk("");
		setSaving(true);
		const secret = oidcSecret.trim();
		if (!st.providerId && !secret) {
			setErr(i18nT("u.150e89eed5"));
			setSaving(false);
			return;
		}
		const scopes = st.scopesStr
			.split(",")
			.map((s) => s.trim())
			.filter(Boolean);
		const payload = {
			type: "oidc" as const,
			name: st.name.trim() || "KKSSO",
			enabled: st.oidc.enabled,
			config: {
				issuer: st.oidc.issuer.trim(),
				client_id: st.oidc.clientId.trim(),
				client_secret: secret || "********",
				redirect_url: st.oidc.redirectUrl.trim(),
				scopes,
				username_claim: st.usernameClaim.trim() || "preferred_username",
				skip_tls_verify: st.skipTls,
			},
		};
		try {
			if (st.providerId) {
				await api(`/sso/providers/${st.providerId}`, {
					method: "PUT",
					body: JSON.stringify(payload),
				});
			} else {
				await api("/sso/providers", {
					method: "POST",
					body: JSON.stringify({
						...payload,
						config: { ...payload.config, client_secret: secret },
					}),
				});
			}
			// Drop leftover multi-IdP rows so console stays single-OIDC.
			for (const p of extras) {
				await api(`/sso/providers/${p.id}`, { method: "DELETE" }).catch(
					() => undefined,
				);
			}
			setOk(i18nT("toast.settingsSaved"));
			await load();
		} catch (ex: unknown) {
			setErr(errMsg(ex, i18nT("toast.saveFailed")));
		} finally {
			setSaving(false);
		}
	}

	if (!st) return <p className="loading">{i18nT("common.loading")}</p>;

	const callbackHint = st.providerId
		? `/api/v1/auth/sso/oidc/${st.providerId}/callback`
		: i18nT("u.8e360dcb30");

	return (
		<div className="page-stack fade-in">
			<PageHeader
				title={i18nT("nav.settingsShort")}
				subtitle={i18nT("u.87b029c9f7")}
			/>
			<div className="settings-nav">
				<Tabs
					ariaLabel={i18nT("page.settings")}
					active={settingsTab}
					onChange={(id) =>
						setSettingsTab(id as "main" | "sso" | "otel" | "oo-logs")
					}
					tabs={[
						{ id: "main", label: i18nT("settings.generalTab") },
						...SSO_SETTINGS_TABS,
						...OTEL_SETTINGS_TABS,
					]}
				/>
			</div>
			{settingsTab === "otel" ? (
				<OtelSettingsCard api={api} section="otel" />
			) : null}
			{settingsTab === "oo-logs" ? (
				<OtelSettingsCard api={api} section="oo" />
			) : null}
			{settingsTab === "sso" ? (
				<>
					{err ? <Alert tone="error">{err}</Alert> : null}
					{ok ? <Alert tone="ok">{ok}</Alert> : null}
					{extras.length > 0 ? (
						<Alert tone="info">
							{i18nT("settings.elk.oidcPrune", { p0: extras.length })}
						</Alert>
					) : null}

					<form onSubmit={(e) => void onSave(e)} className="page-stack">
						<div className="card settings-panel">
							<OIDCSettingsFields
								value={st.oidc}
								onChange={(oidc) => setSt({ ...st, oidc })}
								secret={oidcSecret}
								onSecretChange={setOidcSecret}
								secretSet={st.secretSet}
								redirectPlaceholder="https://kkelk.example.com/api/v1/auth/sso/oidc/1/callback"
								showRole={false}
								showBootstrap={false}
								extra={
									<>
										<Input
											label={i18nT("field.displayNameAlt")}
											value={st.name}
											onChange={(e) => setSt({ ...st, name: e.target.value })}
											placeholder="KKSSO"
											hint={i18nT("tpl.cecda4091a", { p0: callbackHint })}
										/>
										<details className="settings-advanced">
											<summary>{i18nT("u.378a54082a")}</summary>
											<div
												className="form-stack"
												style={{ marginTop: "0.75rem" }}
											>
												<Input
													label="Scopes"
													value={st.scopesStr}
													onChange={(e) =>
														setSt({ ...st, scopesStr: e.target.value })
													}
												/>
												<Input
													label={i18nT("u.eab0b29fe7")}
													value={st.usernameClaim}
													onChange={(e) =>
														setSt({ ...st, usernameClaim: e.target.value })
													}
												/>
												<Toggle
													label={i18nT("u.176de2e9fe")}
													checked={st.skipTls}
													onChange={(e) =>
														setSt({ ...st, skipTls: e.target.checked })
													}
												/>
											</div>
										</details>
									</>
								}
							/>
						</div>

						<div className="settings-save-bar">
							<Button type="submit" disabled={saving}>
								{saving ? i18nT("action.saving") : i18nT("action.saveOidc")}
							</Button>
						</div>
					</form>
				</>
			) : null}
			{settingsTab === "main" ? <CleanupSettingsPanel /> : null}
		</div>
	);
}
