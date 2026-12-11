// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { ReactNode } from "react";

type Props = {
	children: ReactNode;
	className?: string;
	/** Extra class on the outer `.table-wrap` (e.g. jobs layout). */
	wrapClassName?: string;
	/** refetching with rows already on screen: dim instead of collapsing height */
	busy?: boolean;
};

export function Table({ children, className = "", wrapClassName = "", busy }: Props) {
	return (
		<div
			className={`table-wrap${busy ? " table-wrap-busy" : ""}${wrapClassName ? ` ${wrapClassName}` : ""}`}
			aria-busy={busy || undefined}
		>
			<table className={`data-table ${className}`.trim()}>{children}</table>
		</div>
	);
}
