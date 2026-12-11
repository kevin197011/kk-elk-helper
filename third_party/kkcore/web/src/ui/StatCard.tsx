// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import type { FC, ReactNode } from "react";

type StatCardProps = {
	label: string;
	value: string | number;
	/** Plain string or nodes (e.g. `DateTimeText` for absolute times). */
	hint?: ReactNode;
	onClick?: () => void;
	icon?: FC<{ className?: string }>;
	accent?: "accent" | "accent-2" | "accent-3";
	/** Status tone (kkcert dashboard); maps to `.stat-card.ok|warning|expired`. */
	tone?: "ok" | "warning" | "expired";
};

export function StatCard({
	label,
	value,
	hint,
	onClick,
	icon: Icon,
	accent = "accent",
	tone,
}: StatCardProps) {
	const toneClass = tone ? ` ${tone}` : "";
	const body = (
		<>
			{Icon && (
				<div className={`stat-icon stat-icon-${accent}`} aria-hidden>
					<Icon />
				</div>
			)}
			<div className="stat-card-body">
				<div className="stat-label">{label}</div>
				<div className="stat-value">{value}</div>
				{hint && <div className="stat-hint">{hint}</div>}
			</div>
		</>
	);

	if (onClick) {
		return (
			<button
				type="button"
				className={`stat-card stat-card-clickable${toneClass}`}
				onClick={onClick}
			>
				{body}
			</button>
		);
	}
	return <div className={`stat-card${toneClass}`}>{body}</div>;
}
