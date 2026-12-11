// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import type { ApiError } from "./types";

export type FieldErrorItem = { field: string; reason: string };

function asItems(raw: unknown): FieldErrorItem[] {
	if (!Array.isArray(raw)) return [];
	return raw.filter(
		(x): x is FieldErrorItem => !!x && typeof x.field === "string" && typeof x.reason === "string",
	);
}

/** Accept ApiError, raw `{field_errors}`, or already-mapped `fieldErrors`. */
function fieldErrorList(err: unknown): FieldErrorItem[] {
	if (!err || typeof err !== "object") return [];
	const e = err as ApiError & { field_errors?: FieldErrorItem[] };
	const mapped = e.fieldErrors;
	if (mapped && typeof mapped === "object" && !Array.isArray(mapped)) {
		const items: FieldErrorItem[] = [];
		for (const [field, reason] of Object.entries(mapped)) {
			if (field && typeof reason === "string") items.push({ field, reason });
		}
		if (items.length) return items;
	}
	const data = e.data as { field_errors?: FieldErrorItem[] } | undefined;
	return asItems(data?.field_errors ?? e.field_errors);
}

/** Map API `field_errors` to Input `error=` by field name (first reason wins). */
export function fieldErrors(err: unknown): Record<string, string> {
	const out: Record<string, string> = {};
	for (const item of fieldErrorList(err)) {
		if (item.field && item.reason && out[item.field] == null) {
			out[item.field] = item.reason;
		}
	}
	return out;
}

export function fieldError(err: unknown, field: string): string {
	return fieldErrors(err)[field] ?? "";
}
