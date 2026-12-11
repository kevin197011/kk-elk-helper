// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { useState } from "react";
import { t } from "../i18n";

function CopyIcon({ done }: { done: boolean }) {
	if (done) {
		return (
			<svg viewBox="0 0 24 24" aria-hidden fill="none" stroke="currentColor" strokeWidth="2">
				<path d="M5 12l5 5L20 7" strokeLinecap="round" strokeLinejoin="round" />
			</svg>
		);
	}
	return (
		<svg viewBox="0 0 24 24" aria-hidden fill="none" stroke="currentColor" strokeWidth="2">
			<rect x="9" y="9" width="11" height="11" rx="2" />
			<path d="M5 15V5a2 2 0 012-2h10" strokeLinecap="round" />
		</svg>
	);
}

/** Copies a string and briefly shows a check. For ids shown in tables. */
export function CopyButton({ text, className = "" }: { text: string; className?: string }) {
	const [copied, setCopied] = useState(false);
	if (!text) return null;
	return (
		<button
			type="button"
			className={`btn btn-ghost copy-btn${copied ? " is-copied" : ""}${className ? ` ${className}` : ""}`}
			title={copied ? t("common.copied") : t("common.copy")}
			aria-label={copied ? t("common.copied") : t("common.copy")}
			onClick={(e) => {
				e.stopPropagation();
				void navigator.clipboard?.writeText(text).then(() => {
					setCopied(true);
					window.setTimeout(() => setCopied(false), 1500);
				});
			}}
		>
			<CopyIcon done={copied} />
		</button>
	);
}
