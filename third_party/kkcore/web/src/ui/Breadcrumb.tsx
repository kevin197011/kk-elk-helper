// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { ReactNode } from "react";
import { Link } from "react-router-dom";
import { t } from "../i18n";

export type BreadcrumbItem = {
	label: ReactNode;
	href?: string;
	onClick?: () => void;
};

export type BreadcrumbProps = {
	items: BreadcrumbItem[];
	ariaLabel?: string;
	className?: string;
};

/** Path trail. Last item is current (no link). */
export function Breadcrumb({ items, ariaLabel, className = "" }: BreadcrumbProps) {
	if (items.length === 0) return null;
	return (
		<nav
			className={`breadcrumb ${className}`.trim()}
			aria-label={ariaLabel ?? t("aria.breadcrumb")}
		>
			<ol className="breadcrumb-list">
				{items.map((item, i) => {
					const last = i === items.length - 1;
					return (
						<li key={i} className="breadcrumb-item">
							{i > 0 && (
								<span className="breadcrumb-sep" aria-hidden>
									/
								</span>
							)}
							{last ? (
								<span className="breadcrumb-current" aria-current="page">
									{item.label}
								</span>
							) : item.href ? (
								<Link to={item.href} className="breadcrumb-link">
									{item.label}
								</Link>
							) : item.onClick ? (
								<button type="button" className="breadcrumb-link" onClick={item.onClick}>
									{item.label}
								</button>
							) : (
								<span className="breadcrumb-link">{item.label}</span>
							)}
						</li>
					);
				})}
			</ol>
		</nav>
	);
}
