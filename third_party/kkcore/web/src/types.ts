// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

/** Aligns with kkcore/go/pkg/apiresponse list + error shapes. */

export type ApiError = Error & {
	status?: number;
	data?: unknown;
	errorCode?: string;
	traceId?: string;
	/** Prefer `fieldErrors(err)` / `fieldError(err, name)` (FR-CORE-WEB-31). */
	fieldErrors?: Record<string, string>;
};

export type ListResponse<T> = {
	items: T[];
	total?: number;
};
