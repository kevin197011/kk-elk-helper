// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { t, toggleLocale } from "../i18n";
import { useLocale } from "../locale";

function IconLocale() {
	return (
		<svg
			viewBox="0 0 24 24"
			width="16"
			height="16"
			aria-hidden
			fill="none"
			stroke="currentColor"
			strokeWidth="1.75"
			strokeLinecap="round"
			strokeLinejoin="round"
		>
			<circle cx="12" cy="12" r="9" />
			<path d="M3 12h18" />
			<path d="M12 3a14 14 0 0 1 0 18a14 14 0 0 1 0-18" />
		</svg>
	);
}

/** Topbar control — same chrome as ThemeToggle. Click flips zh ↔ en in place. */
export function LocaleToggle({ className = "" }: { className?: string }) {
	const locale = useLocale();
	const short = locale === "en" ? "EN" : "中";
	const hint = locale === "en" ? t("locale.switchZh") : t("locale.switchEn");
	return (
		<button
			type="button"
			className={`theme-toggle locale-toggle ${className}`.trim()}
			onClick={() => toggleLocale()}
			title={hint}
			aria-label={hint}
		>
			<IconLocale />
			<span>{short}</span>
		</button>
	);
}
