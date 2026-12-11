// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { formatDateTime } from "../datetime";

type Props = {
	value?: string | null;
	/** IANA zone override; omit → display preference / browser / KK_TIMEZONE. */
	timeZone?: string;
	className?: string;
};

/**
 * Absolute-time cell for tables/lists. Always goes through `formatDateTime`
 * so LocaleToggle / display-timezone preference stay consistent.
 */
export function DateTimeText({ value, timeZone, className = "num text-muted" }: Props) {
	return <span className={className}>{formatDateTime(value, timeZone)}</span>;
}
