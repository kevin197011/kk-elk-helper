// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { formatApiError, i18nT } from "@kkcore/web";

export function errMsg(e: unknown, fallback = i18nT("action.opFailed")): string {
	const msg = formatApiError(e);
	return msg || fallback;
}

/** Unwrap `{ items }`, `{ data }`, or a bare object. */
export function unwrapData<T>(body: unknown): T {
	if (body == null) throw new Error(i18nT("u.27fe9e5d80"));
	if (typeof body !== "object") return body as T;
	const o = body as Record<string, unknown>;
	if (Array.isArray(o.items)) return o.items as T;
	if (o.data !== undefined) return o.data as T;
	return body as T;
}
