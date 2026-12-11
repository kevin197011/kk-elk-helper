// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { ReactNode } from "react";

type Props = {
	title: string;
	description?: string;
	action?: ReactNode;
	/** decorative glyph above the title */
	icon?: ReactNode;
	/** tighter padding for in-card / in-table placement */
	compact?: boolean;
	className?: string;
};

export function EmptyState({ title, description, action, icon, compact, className = "" }: Props) {
	const cls = ["empty-state", compact ? "empty-state-compact" : "", className]
		.filter(Boolean)
		.join(" ");
	return (
		<div className={cls}>
			{icon && (
				<div className="empty-icon" aria-hidden>
					{icon}
				</div>
			)}
			<div className="empty-title">{title}</div>
			{description && <p className="text-dim">{description}</p>}
			{action && <div className="mt-1">{action}</div>}
		</div>
	);
}
