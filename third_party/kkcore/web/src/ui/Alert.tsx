// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { ReactNode } from "react";
import { t } from "../i18n";
import { useLocale } from "../locale";

type Tone = "error" | "ok" | "info";

const tones: Record<Tone, string> = {
	error: "alert-error",
	ok: "alert-ok",
	info: "alert-info",
};

export function Alert({
	tone,
	title,
	onClose,
	children,
}: {
	tone: Tone;
	title?: string;
	onClose?: () => void;
	children: ReactNode;
}) {
	useLocale();
	return (
		<div className={`alert ${tones[tone]}`} role="alert">
			<div className="alert-body">
				{title ? <div className="alert-title">{title}</div> : null}
				<div className="alert-content">{children}</div>
			</div>
			{onClose ? (
				<button
					type="button"
					className="alert-close btn btn-ghost btn-sm"
					aria-label={t("common.close")}
					onClick={onClose}
				>
					×
				</button>
			) : null}
		</div>
	);
}
