// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { t } from "./i18n";
import "./i18n-bootstrap";

/** Canonical correlation header (FR-CORE-WEB-26). Matches kkcore/go/pkg/traceid. */
export const TRACE_HEADER = "X-Trace-ID";
export const TRACE_HEADER_ALIAS = "X-Request-ID";

export function newTraceId(): string {
	const bytes = new Uint8Array(16);
	crypto.getRandomValues(bytes);
	return Array.from(bytes, (b) => b.toString(16).padStart(2, "0")).join("");
}

export function pickTraceId(
	res: { headers: { get(name: string): string | null } },
	body?: unknown,
	sent?: string,
): string {
	const fromBody =
		body && typeof body === "object" && "trace_id" in body
			? String((body as { trace_id?: string }).trace_id || "")
			: "";
	return (
		res.headers.get(TRACE_HEADER) || res.headers.get(TRACE_HEADER_ALIAS) || fromBody || sent || ""
	);
}

/** ZH + EN labels so re-format stays idempotent after LocaleToggle. */
const META_LINE_RE = /^(编号|错误码|错误编号|追踪\s*ID|Trace\s*ID|Error\s*code|Code)\s*[：:]/i;

/** Keep the human message; drop prior meta lines so re-format stays idempotent. */
function primaryMessage(msg: string): string {
	const fallback = t("error.requestFailed");
	const lines = msg
		.split(/\r?\n/)
		.map((l) => l.trim())
		.filter(Boolean)
		.filter((l) => !META_LINE_RE.test(l));
	return (lines.join("\n") || fallback).trim();
}

/** Human message on line 1; trace id alone on a footer line (not error_code). */
export function formatApiError(err: unknown): string {
	const fallback = t("error.requestFailed");
	if (!err) return fallback;
	const e = err as { message?: string; traceId?: string };
	const msg = primaryMessage(e.message || fallback);
	if (!e.traceId) return msg;
	return `${msg}\n${t("error.traceId", { id: e.traceId })}`;
}
