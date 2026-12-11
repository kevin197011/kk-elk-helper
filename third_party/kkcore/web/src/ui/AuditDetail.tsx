// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { t } from "../i18n";

/** Pretty-print audit detail / metadata for CodeBlock. Empty → no detail control. */
export function formatAuditDetail(detail: unknown): string {
	if (detail == null || detail === "") return "";
	try {
		if (typeof detail === "string") {
			const trimmed = detail.trim();
			if (!trimmed) return "";
			try {
				return JSON.stringify(JSON.parse(trimmed), null, 2);
			} catch {
				return trimmed;
			}
		}
		return JSON.stringify(detail, null, 2);
	} catch {
		return String(detail);
	}
}

type AuditDetailToggleProps = {
	open: boolean;
	onToggle: () => void;
	hasDetail?: boolean;
};

/** Last-column control for audit tables (FR-CORE-WEB-23). */
export function AuditDetailToggle({ open, onToggle, hasDetail = true }: AuditDetailToggleProps) {
	if (!hasDetail) return <>—</>;
	return (
		<button type="button" className="btn btn-secondary btn-sm" onClick={onToggle}>
			{open ? t("action.collapse") : t("action.details")}
		</button>
	);
}
