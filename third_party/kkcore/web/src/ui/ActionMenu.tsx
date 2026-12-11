// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { ReactNode, useCallback, useEffect, useId, useLayoutEffect, useRef, useState } from "react";
import { createPortal } from "react-dom";
import { t } from "../i18n";

export type ActionMenuItem = {
	id?: string;
	label: string;
	onClick: () => void;
	disabled?: boolean;
	danger?: boolean;
	/** Render as non-button content (e.g. muted hint). */
	hint?: boolean;
};

export type ActionMenuProps = {
	label?: string;
	items: ActionMenuItem[];
	/** summary button style */
	summaryVariant?: "secondary" | "ghost" | "primary";
	className?: string;
	/** Optional custom summary node; default is label button */
	summary?: ReactNode;
};

type MenuBox = {
	top: number;
	right: number;
	minWidth: number;
	/** When true, panel opens upward from the trigger. */
	openUp: boolean;
};

/**
 * Compact overflow menu for PageHeader / table row actions (FR-CORE-WEB-18).
 * Panel portals to document.body so table/card overflow cannot clip it.
 */
export function ActionMenu({
	label,
	items,
	summaryVariant = "secondary",
	className = "",
	summary,
}: ActionMenuProps) {
	const rootRef = useRef<HTMLDivElement>(null);
	const triggerRef = useRef<HTMLButtonElement>(null);
	const panelRef = useRef<HTMLDivElement>(null);
	const menuId = useId();
	const [open, setOpen] = useState(false);
	const [box, setBox] = useState<MenuBox | null>(null);

	const updateBox = useCallback(() => {
		const el = triggerRef.current;
		if (!el) return;
		const r = el.getBoundingClientRect();
		const estimatedH = panelRef.current?.offsetHeight || 160;
		const pad = 8;
		const spaceBelow = window.innerHeight - r.bottom - pad;
		const spaceAbove = r.top - pad;
		// Prefer upward when the panel would not fit below (last table rows).
		const openUp = spaceBelow < estimatedH && spaceAbove >= Math.min(estimatedH, spaceBelow + 1);
		setBox({
			top: openUp ? r.top - 6 : r.bottom + 6,
			right: Math.max(pad, window.innerWidth - r.right),
			minWidth: Math.max(r.width, 11 * 16),
			openUp,
		});
	}, []);

	const close = useCallback(() => {
		setOpen(false);
		setBox(null);
	}, []);

	useLayoutEffect(() => {
		if (!open) return;
		updateBox();
		// Remeasure after panel mounts so flip uses real height.
		const raf = window.requestAnimationFrame(() => updateBox());
		function onReposition() {
			updateBox();
		}
		window.addEventListener("resize", onReposition);
		window.addEventListener("scroll", onReposition, true);
		return () => {
			window.cancelAnimationFrame(raf);
			window.removeEventListener("resize", onReposition);
			window.removeEventListener("scroll", onReposition, true);
		};
	}, [open, updateBox, items.length]);

	useEffect(() => {
		if (!open) return;
		function onDocClick(e: MouseEvent) {
			const t = e.target;
			if (!(t instanceof Node)) return;
			if (rootRef.current?.contains(t)) return;
			if (panelRef.current?.contains(t)) return;
			close();
		}
		function onKey(e: KeyboardEvent) {
			if (e.key === "Escape") close();
		}
		document.addEventListener("mousedown", onDocClick);
		document.addEventListener("keydown", onKey);
		return () => {
			document.removeEventListener("mousedown", onDocClick);
			document.removeEventListener("keydown", onKey);
		};
	}, [open, close]);

	const variantClass =
		summaryVariant === "ghost" ? "btn-ghost" : summaryVariant === "primary" ? "" : "btn-secondary";

	if (!items.length) return null;

	const panel =
		open && box
			? createPortal(
					<div
						ref={panelRef}
						className="kk-action-menu-panel jobs-header-more-menu kk-action-menu-panel--portal"
						id={menuId}
						role="menu"
						style={{
							top: box.openUp ? undefined : box.top,
							bottom: box.openUp ? window.innerHeight - box.top : undefined,
							right: box.right,
							minWidth: box.minWidth,
						}}
					>
						{items.map((item, i) => {
							const key = item.id ?? `${item.label}-${i}`;
							if (item.hint) {
								return (
									<span key={key} className="kk-action-menu-hint text-muted">
										{item.label}
									</span>
								);
							}
							const btnClass = ["btn", item.danger ? "btn-danger" : "btn-ghost"].join(" ");
							return (
								<button
									key={key}
									type="button"
									role="menuitem"
									className={btnClass}
									disabled={item.disabled}
									onClick={() => {
										item.onClick();
										close();
									}}
								>
									{item.label}
								</button>
							);
						})}
					</div>,
					document.body,
				)
			: null;

	return (
		<div ref={rootRef} className={`kk-action-menu jobs-header-more ${className}`.trim()}>
			<button
				ref={triggerRef}
				type="button"
				className={`btn ${variantClass}`.trim()}
				aria-haspopup="menu"
				aria-expanded={open}
				aria-controls={open ? menuId : undefined}
				onClick={() => {
					if (open) close();
					else {
						setOpen(true);
						// box filled in useLayoutEffect
					}
				}}
			>
				{summary ?? label ?? t("action.more")}
			</button>
			{panel}
		</div>
	);
}
