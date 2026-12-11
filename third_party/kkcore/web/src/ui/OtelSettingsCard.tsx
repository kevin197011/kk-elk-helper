// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { SubmitEvent, useCallback, useEffect, useState } from "react";
import { t } from "../i18n";
import { useLocale } from "../locale";
import { formatApiError } from "../trace";
import { Alert } from "./Alert";
import { Button } from "./Button";
import { Input } from "./Input";
import { Toggle } from "./Toggle";

export type OtelSettingsValue = {
	enabled: boolean;
	endpoint: string;
	service_name: string;
	configured: boolean;
	active: boolean;
	oo_enabled: boolean;
	oo_url: string;
	oo_org: string;
	oo_stream: string;
	oo_user: string;
	oo_password_set: boolean;
	oo_active: boolean;
};

export type OtelSettingsAPI = <T>(path: string, init?: RequestInit) => Promise<T>;

/** Which card(s) to render. Use with settings Tabs (`otelSettingsTabs()` / `OTEL_SETTINGS_TABS`). */
export type OtelSettingsSection = "otel" | "oo" | "all";

export function otelSettingsTabs() {
	return [
		{ id: "otel" as const, label: t("settings.otelTab") },
		{ id: "oo-logs" as const, label: t("settings.ooLogsTab") },
	];
}

/**
 * Spread at render time: `[...OTEL_SETTINGS_TABS]`.
 * Labels resolve on each iteration so LocaleToggle updates without a reload.
 */
export const OTEL_SETTINGS_TABS = {
	*[Symbol.iterator]() {
		yield* otelSettingsTabs();
	},
} as unknown as ReturnType<typeof otelSettingsTabs>;

const path = "/admin/settings/otel";

function normalize(saved: OtelSettingsValue): OtelSettingsValue {
	return {
		...saved,
		oo_enabled: !!saved.oo_enabled,
		oo_url: saved.oo_url || "",
		oo_org: saved.oo_org || "",
		oo_stream: saved.oo_stream || "",
		oo_user: saved.oo_user || "",
		oo_password_set: !!saved.oo_password_set,
		oo_active: !!saved.oo_active,
	};
}

// Two settings-form-card blocks (OpenTelemetry + OpenObserve), same shell as SSO.
// Pass section when hosting each card in its own settings tab.
export function OtelSettingsCard({
	api,
	section = "all",
}: {
	api: OtelSettingsAPI;
	section?: OtelSettingsSection;
}) {
	useLocale();
	const [form, setForm] = useState<OtelSettingsValue | null>(null);
	const [ooPass, setOoPass] = useState("");
	const [err, setErr] = useState("");
	const [otelNote, setOtelNote] = useState("");
	const [ooNote, setOoNote] = useState("");
	const [otelSaving, setOtelSaving] = useState(false);
	const [ooSaving, setOoSaving] = useState(false);

	const showOtel = section === "all" || section === "otel";
	const showOO = section === "all" || section === "oo";

	const load = useCallback(async () => {
		setErr("");
		setForm(normalize(await api<OtelSettingsValue>(path)));
	}, [api]);

	useEffect(() => {
		void load().catch((e: unknown) => setErr(formatApiError(e) || t("settings.loadFailed")));
	}, [load]);

	async function put(body: Record<string, unknown>) {
		return normalize(
			await api<OtelSettingsValue>(path, {
				method: "PUT",
				body: JSON.stringify(body),
			}),
		);
	}

	function payload(next: OtelSettingsValue) {
		return {
			enabled: next.enabled,
			endpoint: next.endpoint.trim(),
			service_name: next.service_name.trim(),
			oo_enabled: next.oo_enabled,
			oo_url: next.oo_url.trim(),
			oo_org: next.oo_org.trim(),
			oo_stream: next.oo_stream.trim(),
			oo_user: next.oo_user.trim(),
			oo_password: ooPass,
		};
	}

	async function saveOtel(e: SubmitEvent) {
		e.preventDefault();
		if (!form) return;
		setErr("");
		setOtelNote("");
		setOtelSaving(true);
		try {
			setForm(await put(payload(form)));
			setOtelNote(t("settings.otelSaved"));
		} catch (ex: unknown) {
			setErr(formatApiError(ex) || t("settings.saveFailed"));
		} finally {
			setOtelSaving(false);
		}
	}

	async function saveOO(e: SubmitEvent) {
		e.preventDefault();
		if (!form) return;
		setErr("");
		setOoNote("");
		setOoSaving(true);
		try {
			setForm(await put(payload(form)));
			setOoPass("");
			setOoNote(t("settings.otelSaved"));
		} catch (ex: unknown) {
			setErr(formatApiError(ex) || t("settings.saveFailed"));
		} finally {
			setOoSaving(false);
		}
	}

	if (!form) {
		const title = showOO && !showOtel ? t("settings.ooTitle") : t("settings.otelTitle");
		return (
			<section className="card settings-form-card">
				<div className="settings-hero">
					<div>
						<h3 className="settings-hero-title">{title}</h3>
						<p className="settings-hero-desc">{err || t("settings.loading")}</p>
					</div>
				</div>
				{err ? (
					<div className="settings-body">
						<div className="settings-section settings-section-last">
							<Alert tone="error">{err}</Alert>
						</div>
					</div>
				) : null}
			</section>
		);
	}

	return (
		<>
			{showOtel ? (
				<form onSubmit={saveOtel}>
					<div className="card settings-form-card">
						<div className="settings-hero">
							<div>
								<h3 className="settings-hero-title">{t("settings.otelTitle")}</h3>
								<p className="settings-hero-desc">{t("settings.otelDesc")}</p>
							</div>
							<div className="settings-hero-actions">
								<Toggle
									checked={form.enabled}
									onChange={(e) => setForm({ ...form, enabled: e.target.checked })}
									label={t("settings.otelEnable")}
									hint={form.active ? t("settings.otelActive") : t("settings.otelInactive")}
								/>
							</div>
						</div>
						<div className="settings-body">
							{err ? <Alert tone="error">{err}</Alert> : null}
							<div
								className={`settings-section settings-section-last${form.enabled ? "" : " settings-body-muted"}`}
							>
								<div className="settings-fields">
									<Input
										className="settings-field-full"
										label={t("settings.otelEndpoint")}
										value={form.endpoint}
										placeholder="http://collector:4318"
										onChange={(e) => setForm({ ...form, endpoint: e.target.value })}
									/>
									<Input
										className="settings-field-full"
										label={t("settings.otelServiceName")}
										value={form.service_name}
										placeholder={t("settings.otelServiceNamePh")}
										onChange={(e) => setForm({ ...form, service_name: e.target.value })}
									/>
									{form.configured ? null : (
										<p className="settings-section-desc settings-field-full">
											{t("settings.otelNotConfigured")}
										</p>
									)}
								</div>
							</div>
							{otelNote ? <Alert tone="ok">{otelNote}</Alert> : null}
						</div>
						<div className="settings-save-bar">
							<Button type="submit" disabled={otelSaving}>
								{otelSaving ? t("settings.saving") : t("settings.otelSave")}
							</Button>
						</div>
					</div>
				</form>
			) : null}

			{showOO ? (
				<form onSubmit={saveOO}>
					<div className="card settings-form-card">
						<div className="settings-hero">
							<div>
								<h3 className="settings-hero-title">{t("settings.ooTitle")}</h3>
								<p className="settings-hero-desc">{t("settings.ooDesc")}</p>
							</div>
							<div className="settings-hero-actions">
								<Toggle
									checked={form.oo_enabled}
									onChange={(e) => setForm({ ...form, oo_enabled: e.target.checked })}
									label={t("settings.ooEnable")}
									hint={form.oo_active ? t("settings.ooActive") : t("settings.ooInactive")}
								/>
							</div>
						</div>
						<div className="settings-body">
							<div
								className={`settings-section settings-section-last${form.oo_enabled ? "" : " settings-body-muted"}`}
							>
								<div className="settings-fields">
									<Input
										className="settings-field-full"
										label={t("settings.ooUrl")}
										value={form.oo_url}
										placeholder="http://openobserve:5080"
										onChange={(e) => setForm({ ...form, oo_url: e.target.value })}
									/>
									<Input
										label={t("settings.ooOrg")}
										value={form.oo_org}
										placeholder="default"
										onChange={(e) => setForm({ ...form, oo_org: e.target.value })}
									/>
									<Input
										label={t("settings.ooStream")}
										value={form.oo_stream}
										placeholder={t("settings.ooStreamPh")}
										onChange={(e) => setForm({ ...form, oo_stream: e.target.value })}
									/>
									<Input
										label={t("settings.ooUser")}
										value={form.oo_user}
										autoComplete="off"
										onChange={(e) => setForm({ ...form, oo_user: e.target.value })}
									/>
									<Input
										label={t("settings.ooPassword")}
										type="password"
										value={ooPass}
										autoComplete="new-password"
										placeholder={form.oo_password_set ? t("settings.ooPasswordSet") : ""}
										onChange={(e) => setOoPass(e.target.value)}
									/>
								</div>
							</div>
							{ooNote ? <Alert tone="ok">{ooNote}</Alert> : null}
						</div>
						<div className="settings-save-bar">
							<Button type="submit" disabled={ooSaving}>
								{ooSaving ? t("settings.saving") : t("settings.ooSave")}
							</Button>
						</div>
					</div>
				</form>
			) : null}
		</>
	);
}
