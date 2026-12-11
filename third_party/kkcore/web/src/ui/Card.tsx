// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { ReactNode } from "react";

type Props = {
	children: ReactNode;
	className?: string;
	title?: string;
	actions?: ReactNode;
};

export function Card({ children, className = "", title, actions }: Props) {
	return (
		<div className={`card ${className}`.trim()}>
			{(title || actions) && (
				<div className="card-header">
					{title && <h3>{title}</h3>}
					{actions && <div className="card-actions">{actions}</div>}
				</div>
			)}
			{children}
		</div>
	);
}
