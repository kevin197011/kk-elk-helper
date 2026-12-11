// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { KeyboardEvent, ReactNode, useRef } from "react";

export type TabItem = {
	id: string;
	label: ReactNode;
	icon?: ReactNode;
	badge?: ReactNode;
	disabled?: boolean;
	/** id of the panel this tab controls (for aria-controls) */
	panelId?: string;
};

export type TabsProps = {
	tabs: TabItem[];
	active: string;
	onChange: (id: string) => void;
	ariaLabel?: string;
	/** segmented = compact inline switch (filters, view modes) */
	variant?: "tabs" | "segmented";
	className?: string;
};

/**
 * Platform tab strip. Arrow keys / Home / End move between tabs and activate them
 * (automatic activation); only the active tab stays in the page tab order.
 */
export function Tabs({
	tabs,
	active,
	onChange,
	ariaLabel,
	variant = "tabs",
	className = "",
}: TabsProps) {
	const refs = useRef<Record<string, HTMLButtonElement | null>>({});
	const enabled = tabs.filter((t) => !t.disabled);

	function move(current: string, delta: number) {
		if (enabled.length === 0) return;
		const idx = enabled.findIndex((t) => t.id === current);
		const next = enabled[(idx + delta + enabled.length) % enabled.length];
		if (!next) return;
		onChange(next.id);
		refs.current[next.id]?.focus();
	}

	function jump(edge: "first" | "last") {
		const target = edge === "first" ? enabled[0] : enabled[enabled.length - 1];
		if (!target) return;
		onChange(target.id);
		refs.current[target.id]?.focus();
	}

	function onKeyDown(e: KeyboardEvent<HTMLButtonElement>, id: string) {
		switch (e.key) {
			case "ArrowRight":
			case "ArrowDown":
				e.preventDefault();
				move(id, 1);
				break;
			case "ArrowLeft":
			case "ArrowUp":
				e.preventDefault();
				move(id, -1);
				break;
			case "Home":
				e.preventDefault();
				jump("first");
				break;
			case "End":
				e.preventDefault();
				jump("last");
				break;
		}
	}

	const cls = ["tabs", variant === "segmented" ? "tabs-segmented" : "", className]
		.filter(Boolean)
		.join(" ");

	return (
		<div className={cls} role="tablist" aria-label={ariaLabel}>
			{tabs.map((tab) => {
				const isActive = tab.id === active;
				return (
					<button
						key={tab.id}
						type="button"
						role="tab"
						id={`tab-${tab.id}`}
						ref={(el) => {
							refs.current[tab.id] = el;
						}}
						aria-selected={isActive}
						aria-controls={tab.panelId}
						tabIndex={isActive ? 0 : -1}
						disabled={tab.disabled}
						className={`tab${isActive ? " active" : ""}`}
						onClick={() => onChange(tab.id)}
						onKeyDown={(e) => onKeyDown(e, tab.id)}
					>
						{tab.icon && <span className="tab-icon">{tab.icon}</span>}
						<span>{tab.label}</span>
						{tab.badge != null && <span className="tab-badge">{tab.badge}</span>}
					</button>
				);
			})}
		</div>
	);
}

/** Compact two-to-four option switch. Same semantics as Tabs. */
export function SegmentedControl(props: Omit<TabsProps, "variant">) {
	return <Tabs {...props} variant="segmented" />;
}

export type TabPanelProps = {
	id: string;
	tabId: string;
	active: boolean;
	children: ReactNode;
	className?: string;
};

export function TabPanel({ id, tabId, active, children, className = "" }: TabPanelProps) {
	if (!active) return null;
	return (
		<div
			id={id}
			role="tabpanel"
			aria-labelledby={`tab-${tabId}`}
			tabIndex={0}
			className={`tab-panel ${className}`.trim()}
		>
			{children}
		</div>
	);
}
