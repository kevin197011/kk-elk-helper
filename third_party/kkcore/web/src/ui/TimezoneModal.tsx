// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { SubmitEvent, useEffect, useState } from "react";
import {
	getDisplayTimeZonePreference,
	resolveDisplayTimeZone,
	setDisplayTimeZonePreference,
} from "../datetime";
import { resolveIntlLocale, t } from "../i18n";
import { Modal } from "./Modal";
import { ModalFooter } from "./ModalFooter";
import { Select } from "./Input";

/** Common IANA zones — labels via t() at call time (do not freeze at module load). */
export function kkTimezoneOptions(): { value: string; label: string }[] {
	return [
		{ value: "", label: t("tz.follow") },
		{ value: "Asia/Hong_Kong", label: t("tz.zone.hongKong") },
		{ value: "Asia/Shanghai", label: t("tz.zone.shanghai") },
		{ value: "Asia/Manila", label: t("tz.zone.manila") },
		{ value: "Asia/Tokyo", label: t("tz.zone.tokyo") },
		{ value: "Asia/Singapore", label: t("tz.zone.singapore") },
		{ value: "Europe/Belgrade", label: t("tz.zone.belgrade") },
		{ value: "Europe/London", label: t("tz.zone.london") },
		{ value: "America/New_York", label: t("tz.zone.newYork") },
		{ value: "America/Los_Angeles", label: t("tz.zone.losAngeles") },
		{ value: "UTC", label: "UTC" },
	];
}

/** Alias for older imports — must be called: `KK_TIMEZONE_OPTIONS()`. */
export const KK_TIMEZONE_OPTIONS = kkTimezoneOptions;

export type TimezoneModalProps = {
	open: boolean;
	onClose: () => void;
};

/** Display-timezone picker — persists to localStorage (`kk_display_timezone`). */
export function TimezoneModal({ open, onClose }: TimezoneModalProps) {
	const [value, setValue] = useState("");
	const [preview, setPreview] = useState("");

	useEffect(() => {
		if (!open) return;
		const pref = getDisplayTimeZonePreference() ?? "";
		setValue(pref);
		const tz = resolveDisplayTimeZone(pref || undefined);
		setPreview(
			new Intl.DateTimeFormat(resolveIntlLocale(), {
				timeZone: tz,
				dateStyle: "medium",
				timeStyle: "medium",
				hour12: false,
			}).format(new Date()),
		);
	}, [open]);

	function handleSubmit(e: SubmitEvent) {
		e.preventDefault();
		setDisplayTimeZonePreference(value || null);
		onClose();
		// Lists format on render; reload so every page picks up the new zone.
		window.location.reload();
	}

	const effective = resolveDisplayTimeZone(value || undefined);
	const options = kkTimezoneOptions();

	return (
		<Modal
			open={open}
			onClose={onClose}
			title={t("tz.title")}
			size="sm"
			footer={
				<ModalFooter formId="kk-timezone-form" onCancel={onClose} submitLabel={t("tz.save")} />
			}
		>
			<form id="kk-timezone-form" className="form-stack" onSubmit={handleSubmit}>
				<p className="muted">
					{t("tz.hint")}
					<code>{effective}</code>
				</p>
				<Select label={t("tz.label")} value={value} onChange={(e) => setValue(e.target.value)}>
					{options.map((o) => (
						<option key={o.value || "browser"} value={o.value}>
							{o.label}
						</option>
					))}
				</Select>
				{preview ? <p className="hint">{t("tz.preview", { value: preview })}</p> : null}
			</form>
		</Modal>
	);
}
