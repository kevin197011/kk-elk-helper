// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { SubmitEvent, useCallback, useEffect, useState } from "react";
import {
	Alert,
	Button,
	DateTimeText,
	Input,
	Toggle,
	useFeedback,
	i18nT,
} from "@kkcore/web";
import { api } from "../lib/api";
import { errMsg, unwrapData } from "../lib/util";
import type { CleanupConfig as CleanupConfigT } from "../lib/types";

/** Alert retention cleanup block for the admin Settings page. */
export function CleanupSettingsPanel() {
	const { toast, confirm } = useFeedback();
	const [cfg, setCfg] = useState<CleanupConfigT | null>(null);
	const [enabled, setEnabled] = useState(true);
	const [hour, setHour] = useState(3);
	const [minute, setMinute] = useState(0);
	const [retention, setRetention] = useState(90);
	const [err, setErr] = useState("");
	const [loading, setLoading] = useState(true);
	const [saving, setSaving] = useState(false);
	const [cleaning, setCleaning] = useState(false);

	const load = useCallback(async () => {
		const res = await api<{ data: CleanupConfigT }>("/system-config/cleanup");
		const data = unwrapData<CleanupConfigT>(res);
		setCfg(data);
		setEnabled(data.enabled);
		setHour(data.hour);
		setMinute(data.minute);
		setRetention(data.retention_days);
	}, []);

	useEffect(() => {
		void load()
			.catch((e: unknown) =>
				setErr(errMsg(e, i18nT("toast.loadCleanupFailed"))),
			)
			.finally(() => setLoading(false));
	}, [load]);

	async function onSave(e: SubmitEvent) {
		e.preventDefault();
		if (hour < 0 || hour > 23) {
			toast({ kind: "err", message: i18nT("validate.hour0to23") });
			return;
		}
		if (minute < 0 || minute > 59) {
			toast({ kind: "err", message: i18nT("validate.minute0to59") });
			return;
		}
		if (retention < 1) {
			toast({ kind: "err", message: i18nT("validate.retainMin1") });
			return;
		}
		setSaving(true);
		try {
			await api("/system-config/cleanup", {
				method: "PUT",
				body: JSON.stringify({
					enabled,
					hour,
					minute,
					retention_days: retention,
				}),
			});
			toast({ kind: "ok", message: i18nT("toast.cleanupUpdated") });
			await load();
		} catch (ex: unknown) {
			toast({
				kind: "err",
				message: errMsg(ex, i18nT("toast.updateConfigError")),
			});
		} finally {
			setSaving(false);
		}
	}

	async function onManual() {
		const ok = await confirm({
			title: i18nT("confirm.cleanupNow"),
			message: i18nT("tpl.94bb7476b6", { p0: retention }),
			confirmLabel: i18nT("confirm.cleanup"),
			danger: true,
		});
		if (!ok) return;
		setCleaning(true);
		try {
			const res = await api<{ deleted_count: number; retention_days: number }>(
				"/system-config/cleanup/manual",
				{ method: "POST" },
			);
			toast({
				kind: "ok",
				message: i18nT("tpl.b1683d9631", {
					p0: res.deleted_count,
					p1: res.retention_days,
				}),
			});
			await load();
		} catch (ex: unknown) {
			toast({ kind: "err", message: errMsg(ex, i18nT("toast.cleanupError")) });
		} finally {
			setCleaning(false);
		}
	}

	if (loading) return <p className="loading">{i18nT("u.409f1fda6f")}</p>;

	return (
		<div className="card settings-panel">
			<div className="settings-hero">
				<div>
					<h3 className="card-title">{i18nT("u.2217a69d34")}</h3>
					<p className="page-subtitle">
						{enabled
							? i18nT("tpl.6126820e57", {
									p0: String(hour).padStart(2, "0"),
									p1: String(minute).padStart(2, "0"),
									p2: retention,
								})
							: i18nT("settings.cleanupAlertsOff")}
					</p>
				</div>
				<div className="settings-hero-actions">
					<Button
						variant="danger"
						onClick={() => void onManual()}
						disabled={cleaning}
					>
						{cleaning ? i18nT("action.cleaning") : i18nT("action.cleanupNow")}
					</Button>
				</div>
			</div>
			{err ? <Alert tone="error">{err}</Alert> : null}
			<form className="form-stack" onSubmit={(e) => void onSave(e)}>
				<Toggle
					label={i18nT("settings.enableScheduledCleanup")}
					checked={enabled}
					onChange={(e) => setEnabled(e.target.checked)}
				/>
				<div className="cleanup-row">
					<Input
						label={i18nT("field.hour")}
						type="number"
						min={0}
						max={23}
						value={hour}
						onChange={(e) => setHour(Number(e.target.value))}
						required
					/>
					<Input
						label={i18nT("field.minute")}
						type="number"
						min={0}
						max={59}
						value={minute}
						onChange={(e) => setMinute(Number(e.target.value))}
						required
					/>
					<Input
						label={i18nT("field.retainDays")}
						type="number"
						min={1}
						value={retention}
						onChange={(e) => setRetention(Number(e.target.value))}
						required
					/>
				</div>
				{cfg &&
				cfg.last_execution_status &&
				cfg.last_execution_status !== "never" ? (
					<p className="muted">
						{i18nT("ui.last")}
						{cfg.last_execution_status === "success"
							? i18nT("status.success")
							: i18nT("toast.failed")}
						{cfg.last_execution_time ? (
							<>
								{" · "}
								<DateTimeText value={cfg.last_execution_time} className="" />
							</>
						) : null}
						{cfg.last_execution_result ? ` · ${cfg.last_execution_result}` : ""}
					</p>
				) : null}
				<div className="settings-save-bar" style={{ marginTop: "0.5rem" }}>
					<Button type="submit" disabled={saving}>
						{saving ? i18nT("action.saving") : i18nT("action.saveCleanup")}
					</Button>
				</div>
			</form>
		</div>
	);
}
