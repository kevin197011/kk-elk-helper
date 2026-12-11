// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { ReactNode } from "react";

type Props = {
	title: string;
	/** Plain string or nodes (e.g. `DateTimeText` for absolute times). */
	subtitle?: ReactNode;
	actions?: ReactNode;
	/** Alias for `actions` (kkcert / older call sites). */
	children?: ReactNode;
};

export function PageHeader({ title, subtitle, actions, children }: Props) {
	const headerActions = actions ?? children;
	return (
		<div className="page-header">
			<div className="page-header-text">
				<h2>{title}</h2>
				{subtitle && <p className="page-subtitle">{subtitle}</p>}
			</div>
			{headerActions && <div className="page-header-actions">{headerActions}</div>}
		</div>
	);
}
