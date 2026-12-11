// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

/**
 * Thin locale layer for KK consoles (FR-CORE-WEB-34).
 * Preference → browser → zh. Structured keys; missing key returns the key itself.
 */

export type Locale = "zh" | "en";

export const KK_LOCALE_KEY = "kk_locale";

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
		/* fall through */
	}
	if (value === null) memoryPref.delete(key);
	else memoryPref.set(key, value);
}

const catalogs: Record<Locale, Record<string, string>> = {
	zh: {},
	en: {},
};

/** Merge messages for a locale (product packs call this at boot). */
export function registerMessages(locale: Locale, dict: Record<string, string>): void {
	catalogs[locale] = { ...catalogs[locale], ...dict };
}

export function getLocalePreference(): Locale | null {
	const v = storageGet(KK_LOCALE_KEY);
	if (v === "zh" || v === "en") return v;
	return null;
}

const listeners = new Set<(locale: Locale) => void>();

/** Listen for effective-locale changes (React provider, i18next bridge). Returns unsubscribe. */
export function subscribeLocale(cb: (locale: Locale) => void): () => void {
	listeners.add(cb);
	return () => {
		listeners.delete(cb);
	};
}

/** Persist preference and notify subscribers. Pass null to clear (follow browser). */
export function setLocalePreference(locale: Locale | null): void {
	storageSet(KK_LOCALE_KEY, locale);
	const next = resolveLocale();
	applyDocumentLang(next);
	listeners.forEach((cb) => cb(next));
}

/** Flip zh ↔ en. No picker, no page reload. */
export function toggleLocale(): void {
	setLocalePreference(resolveLocale() === "en" ? "zh" : "en");
}

function browserLocale(): Locale {
	try {
		const lang = (typeof navigator !== "undefined" && navigator.language) || "";
		if (lang.toLowerCase().startsWith("en")) return "en";
	} catch {
		/* ignore */
	}
	return "zh";
}

/** Effective UI locale: preference → browser → zh. */
export function resolveLocale(): Locale {
	return getLocalePreference() ?? browserLocale();
}

/** BCP 47 tag for Intl / datetime. */
export function resolveIntlLocale(locale: Locale = resolveLocale()): string {
	return locale === "en" ? "en-US" : "zh-CN";
}

export function applyDocumentLang(locale: Locale = resolveLocale()): void {
	try {
		if (typeof document !== "undefined" && document.documentElement) {
			document.documentElement.lang = resolveIntlLocale(locale);
		}
	} catch {
		/* ignore */
	}
}

/**
 * Translate a structured key. Optional `{name}` placeholders.
 * Missing entry → returns key (so unmigrated Chinese literals still render).
 */
export function t(key: string, vars?: Record<string, string | number>): string {
	const locale = resolveLocale();
	let out = catalogs[locale][key] ?? catalogs.zh[key] ?? key;
	if (vars) {
		for (const [k, v] of Object.entries(vars)) {
			out = out.split(`{${k}}`).join(String(v));
		}
	}
	return out;
}

/** Accept-Language value for API clients. */
export function acceptLanguageHeader(locale: Locale = resolveLocale()): string {
	return locale === "en" ? "en" : "zh-CN";
}

/** Alias of t — prefer when `t` is a local variable (token/target). */
export const i18nT = t;
