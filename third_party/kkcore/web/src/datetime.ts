// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { resolveIntlLocale } from "./i18n";

/** Platform fallback when browser/preference unavailable (ops HQ). */
export const KK_TIMEZONE = "Asia/Hong_Kong";

/** localStorage key for user display timezone preference (IANA or empty = follow browser). */
export const KK_DISPLAY_TIMEZONE_KEY = "kk_display_timezone";

function displayLocale(): string {
	return resolveIntlLocale();
}

const DATE_PARTS = {
	year: "numeric",
	month: "2-digit",
	day: "2-digit",
} as const;

const TIME_PARTS = {
	hour: "2-digit",
	minute: "2-digit",
	second: "2-digit",
	hour12: false,
} as const;

function parseISO(iso?: string | null): Date | null {
	if (!iso) return null;
	const d = new Date(iso);
	return Number.isNaN(d.getTime()) ? null : d;
}

/** In-memory fallback when localStorage is missing (Node tests / private mode). */
const memoryPref = new Map<string, string>();

function storageGet(key: string): string | null {
	try {
		if (typeof localStorage !== "undefined" && localStorage?.getItem) {
			return localStorage.getItem(key);
		}
	} catch {
		/* ignore */
	}
	return memoryPref.get(key) ?? null;
}

function storageSet(key: string, value: string | null): void {
	try {
		if (typeof localStorage !== "undefined" && localStorage?.setItem) {
			if (value === null) localStorage.removeItem(key);
			else localStorage.setItem(key, value);
			return;
		}
	} catch {
		/* fall through to memory */
	}
	if (value === null) memoryPref.delete(key);
	else memoryPref.set(key, value);
}

function readStoredPreference(): string | null {
	const v = storageGet(KK_DISPLAY_TIMEZONE_KEY);
	const t = v?.trim();
	return t || null;
}

/** Persist IANA zone, or clear (follow browser). Dispatches `kk-timezone-change`. */
export function setDisplayTimeZonePreference(iana: string | null): void {
	const t = iana?.trim();
	storageSet(KK_DISPLAY_TIMEZONE_KEY, t || null);
	try {
		if (typeof window !== "undefined") {
			window.dispatchEvent(new Event("kk-timezone-change"));
		}
	} catch {
		/* ignore */
	}
}

export function getDisplayTimeZonePreference(): string | null {
	return readStoredPreference();
}

/**
 * Resolve display IANA: explicit arg → stored preference → browser → KK_TIMEZONE.
 */
export function resolveDisplayTimeZone(explicit?: string | null): string {
	const trimmed = explicit?.trim();
	if (trimmed) return trimmed;
	const pref = readStoredPreference();
	if (pref) return pref;
	try {
		const browser = Intl.DateTimeFormat().resolvedOptions().timeZone;
		if (browser) return browser;
	} catch {
		/* ignore */
	}
	return KK_TIMEZONE;
}

/** Format absolute UTC/ISO instant. Omit timeZone → resolveDisplayTimeZone(). */
export function formatDateTime(iso?: string | null, timeZone?: string): string {
	const d = parseISO(iso);
	if (!d) return "—";
	const tz = resolveDisplayTimeZone(timeZone);
	return d.toLocaleString(displayLocale(), { ...DATE_PARTS, ...TIME_PARTS, timeZone: tz });
}

export function formatDate(iso?: string | null, timeZone?: string): string {
	const d = parseISO(iso);
	if (!d) return "—";
	const tz = resolveDisplayTimeZone(timeZone);
	return d.toLocaleDateString(displayLocale(), { ...DATE_PARTS, timeZone: tz });
}
