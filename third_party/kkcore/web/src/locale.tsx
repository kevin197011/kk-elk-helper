// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { Fragment, ReactNode, useSyncExternalStore } from "react";
import { type Locale, resolveLocale, subscribeLocale } from "./i18n";

/** Current effective locale; re-renders on `setLocalePreference` / `toggleLocale`. */
export function useLocale(): Locale {
	return useSyncExternalStore(
		(onChange) => subscribeLocale(() => onChange()),
		resolveLocale,
		resolveLocale,
	);
}

/**
 * Remounts the subtree on locale change so synchronous `t()` callers re-read the catalog.
 * Keep Auth/session providers *outside* ThemeProvider (which wraps this), or locale toggle
 * remounts auth → loading flash / blank page.
 */
export function LocaleProvider({ children }: { children: ReactNode }) {
	const locale = useLocale();
	return <Fragment key={locale}>{children}</Fragment>;
}
