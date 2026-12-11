// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { ReactNode, useId, useState } from "react";

export type CollapsibleProps = {
	title: ReactNode;
	children: ReactNode;
	/** uncontrolled initial state */
	defaultOpen?: boolean;
	/** controlled state; pass with onOpenChange */
	open?: boolean;
	onOpenChange?: (open: boolean) => void;
	/** right-aligned summary (counts, badges, status) */
	meta?: ReactNode;
	className?: string;
};

export function Collapsible({
	title,
	children,
	defaultOpen = false,
	open,
	onOpenChange,
	meta,
	className = "",
}: CollapsibleProps) {
	const [internal, setInternal] = useState(defaultOpen);
	const isOpen = open ?? internal;
	const contentId = useId();

	function toggle() {
		const next = !isOpen;
		if (open === undefined) setInternal(next);
		onOpenChange?.(next);
	}

	return (
		<div className={`collapsible${isOpen ? " open" : ""} ${className}`.trim()}>
			<button
				type="button"
				className="collapsible-trigger"
				aria-expanded={isOpen}
				aria-controls={contentId}
				onClick={toggle}
			>
				<span className="collapsible-chevron" aria-hidden>
					<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2">
						<path d="m9 18 6-6-6-6" />
					</svg>
				</span>
				<span className="collapsible-title">{title}</span>
				{meta && <span className="collapsible-meta">{meta}</span>}
			</button>
			<div id={contentId} className="collapsible-content" hidden={!isOpen}>
				{children}
			</div>
		</div>
	);
}
