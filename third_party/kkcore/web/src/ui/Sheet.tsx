// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { ReactNode, useEffect } from "react";
import { createPortal } from "react-dom";
import { t } from "../i18n";
import { useLocale } from "../locale";

export type SheetProps = {
	open: boolean;
	title: string;
	subtitle?: string;
	children: ReactNode;
	onClose: () => void;
	/** optional footer actions (rendered inside body bottom via .sheet-actions) */
	footer?: ReactNode;
	/** panel width hint; CSS still caps at 100vw */
	width?: number | string;
	side?: "right" | "left";
};

function IconClose() {
	return (
		<svg
			viewBox="0 0 24 24"
			width="18"
			height="18"
			aria-hidden
			fill="none"
			stroke="currentColor"
			strokeWidth="2"
			strokeLinecap="round"
		>
			<path d="M6 6l12 12M18 6L6 18" />
		</svg>
	);
}

/** Side panel / drawer. Styles live in theme.css `.sheet-*`. */
export function Sheet({
	open,
	title,
	subtitle,
	children,
	onClose,
	footer,
	width,
	side = "right",
}: SheetProps) {
	useEffect(() => {
		if (!open) return;
		function onKey(e: KeyboardEvent) {
			if (e.key === "Escape") onClose();
		}
		document.addEventListener("keydown", onKey);
		document.body.style.overflow = "hidden";
		return () => {
			document.removeEventListener("keydown", onKey);
			document.body.style.overflow = "";
		};
	}, [open, onClose]);

	useLocale();
	if (!open) return null;

	return createPortal(
		<div className={`sheet-root${side === "left" ? " sheet-root-left" : ""}`} role="presentation">
			<button
				type="button"
				className="sheet-backdrop"
				aria-label={t("common.closePanel")}
				onClick={onClose}
			/>
			<aside
				className="sheet"
				role="dialog"
				aria-modal="true"
				aria-labelledby="sheet-title"
				style={width != null ? { width } : undefined}
			>
				<div className="sheet-header">
					<div>
						<h3 id="sheet-title">{title}</h3>
						{subtitle && <p className="sheet-subtitle">{subtitle}</p>}
					</div>
					<button
						type="button"
						className="sheet-close"
						onClick={onClose}
						aria-label={t("common.close")}
					>
						<IconClose />
					</button>
				</div>
				<div className="sheet-body">
					{children}
					{footer && <div className="sheet-actions">{footer}</div>}
				</div>
			</aside>
		</div>,
		document.body,
	);
}
