// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { t } from "../i18n";

export type SkeletonProps = {
	width?: string | number;
	height?: string | number;
	radius?: string | number;
	className?: string;
};

/** Single shimmer block. Purely decorative: announce loading via a live region instead. */
export function Skeleton({ width, height = 14, radius, className = "" }: SkeletonProps) {
	return (
		<span
			className={`skeleton ${className}`.trim()}
			aria-hidden
			style={{ width, height, borderRadius: radius }}
		/>
	);
}

export function SkeletonText({
	lines = 3,
	className = "",
}: {
	lines?: number;
	className?: string;
}) {
	return (
		<div className={`skeleton-text ${className}`.trim()} aria-hidden>
			{Array.from({ length: lines }, (_, i) => (
				<Skeleton key={i} width={i === lines - 1 && lines > 1 ? "60%" : "100%"} />
			))}
		</div>
	);
}

export type SkeletonTableProps = {
	rows?: number;
	cols?: number;
	/** accessible loading message for screen readers */
	label?: string;
	className?: string;
};

export function SkeletonTable({ rows = 5, cols = 4, label, className = "" }: SkeletonTableProps) {
	return (
		<div className={`skeleton-table ${className}`.trim()} role="status" aria-live="polite">
			<span className="sr-only">{label ?? t("common.loadingShort")}</span>
			{Array.from({ length: rows }, (_, r) => (
				<div key={r} className="skeleton-row" aria-hidden>
					{Array.from({ length: cols }, (_, c) => (
						<Skeleton key={c} width={c === 0 ? "22%" : undefined} />
					))}
				</div>
			))}
		</div>
	);
}
