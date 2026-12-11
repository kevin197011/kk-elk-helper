// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { ReactNode, useEffect, useId, useRef } from "react";
import { createPortal } from "react-dom";
import { overlayGestureCloses } from "./overlay";
import { t } from "../i18n";

type Props = {
	open: boolean;
	title: string;
	subtitle?: string;
	children: ReactNode;
	onClose: () => void;
	footer?: ReactNode;
	size?: "sm" | "md" | "lg" | "xl" | "2xl";
	className?: string;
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

export function Modal({
	open,
	title,
	subtitle,
	children,
	onClose,
	footer,
	size = "md",
	className = "",
}: Props) {
	// Only close when mousedown+click both start on overlay — avoids click-through
	// when dialog shrinks after submit (mouseup lands on overlay).
	const overlayPointerDown = useRef(false);
	const titleId = useId();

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

	useEffect(() => {
		if (!open) overlayPointerDown.current = false;
	}, [open]);

	if (!open) return null;

	return createPortal(
		<div
			className="modal-overlay"
			role="presentation"
			onMouseDown={(e) => {
				overlayPointerDown.current = e.target === e.currentTarget;
			}}
			onClick={(e) => {
				if (overlayGestureCloses(overlayPointerDown.current, e.target === e.currentTarget)) {
					onClose();
				}
				overlayPointerDown.current = false;
			}}
		>
			<div
				className={`modal modal-${size}${className ? ` ${className}` : ""}`}
				onClick={(e) => e.stopPropagation()}
				onMouseDown={(e) => e.stopPropagation()}
				role="dialog"
				aria-modal="true"
				aria-labelledby={titleId}
			>
				<div className="modal-accent" aria-hidden />
				<div className="modal-header">
					<div className="modal-header-text">
						<h3 id={titleId}>{title}</h3>
						{subtitle && <p className="modal-subtitle">{subtitle}</p>}
					</div>
					<button
						type="button"
						className="modal-close"
						onClick={onClose}
						aria-label={t("common.close")}
					>
						<IconClose />
					</button>
				</div>
				<div className="modal-body">{children}</div>
				{footer}
			</div>
		</div>,
		document.body,
	);
}
