// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { useMemo, type ReactNode } from "react";
import { t } from "../i18n";
import { useLocale } from "../locale";
import { Card } from "./Card";
import { SegmentedControl } from "./Tabs";
import { Skeleton } from "./Skeleton";

export type TrendTone = "ok" | "fail" | "accent" | "accent-3";

export type TrendSeriesDef = {
	key: string;
	label: string;
	tone: TrendTone;
};

export type TrendPoint = {
	date: string;
	values: Record<string, number>;
};

export type TrendChartProps = {
	title: string;
	series: TrendSeriesDef[];
	points: TrendPoint[];
	/** When omitted, totals are summed from points. */
	totals?: Record<string, number>;
	days?: number;
	/** Pass with onDaysChange to show the day-range control. Default [7, 30, 90]. */
	dayOptions?: number[];
	onDaysChange?: (days: number) => void;
	loading?: boolean;
	error?: boolean;
	emptyMessage?: string;
	errorMessage?: string;
	ariaLabel?: string;
	className?: string;
};

function formatDayLabel(date: string): string {
	const parts = date.split("-");
	if (parts.length >= 3) return `${parts[1]}-${parts[2]}`;
	return date;
}

function peakOf(points: TrendPoint[], series: TrendSeriesDef[]): number {
	let max = 0;
	for (const point of points) {
		for (const s of series) {
			max = Math.max(max, point.values[s.key] ?? 0);
		}
	}
	return Math.max(1, max);
}

function sumTotals(points: TrendPoint[], series: TrendSeriesDef[]): Record<string, number> {
	const out: Record<string, number> = {};
	for (const s of series) out[s.key] = 0;
	for (const point of points) {
		for (const s of series) {
			out[s.key] = (out[s.key] ?? 0) + (point.values[s.key] ?? 0);
		}
	}
	return out;
}

function labelStep(pointCount: number, days?: number): number {
	const n = days ?? pointCount;
	if (n <= 7) return 1;
	if (n <= 30) return 5;
	return 10;
}

/** Segment label for 7/30/90 (or any N) — follows zh/en catalog. */
function dayRangeLabel(days: number): string {
	if (days === 7) return t("u.e45a81074f");
	if (days === 30) return t("u.9401eee769");
	if (days === 90) return t("u.3bf6f8e1f1");
	return t("tpl.b430eaf614", { p0: days });
}

export function TrendChart({
	title,
	series,
	points,
	totals: totalsProp,
	days,
	dayOptions = [7, 30, 90],
	onDaysChange,
	loading = false,
	error = false,
	emptyMessage,
	errorMessage,
	ariaLabel,
	className = "",
}: TrendChartProps) {
	useLocale(); // re-render when LocaleToggle flips zh ↔ en
	const empty = emptyMessage ?? t("empty.noData");
	const loadErr = errorMessage ?? t("toast.loadFailed");
	const peak = useMemo(() => peakOf(points, series), [points, series]);
	const mid = Math.ceil(peak / 2);
	const totals = useMemo(
		() => totalsProp ?? sumTotals(points, series),
		[totalsProp, points, series],
	);
	const step = labelStep(points.length, days);
	const showDays = Boolean(onDaysChange) && dayOptions.length > 0;
	const activeDays = String(days ?? dayOptions[0] ?? 7);

	const actions = showDays ? (
		<div className="trend-chart-actions">
			<SegmentedControl
				ariaLabel={t("field.timeRange")}
				active={activeDays}
				onChange={(id) => onDaysChange?.(Number(id))}
				tabs={dayOptions.map((d) => ({
					id: String(d),
					label: dayRangeLabel(d),
				}))}
			/>
		</div>
	) : undefined;

	let body: ReactNode;
	if (error) {
		body = <p className="trend-chart-empty">{loadErr}</p>;
	} else if (loading) {
		body = (
			<div className="trend-chart-loading" role="status" aria-live="polite">
				<span className="sr-only">{t("common.loadingShort")}</span>
				<Skeleton width="100%" height={160} radius={8} />
			</div>
		);
	} else if (points.length === 0) {
		body = <p className="trend-chart-empty">{empty}</p>;
	} else {
		body = (
			<div className="trend-chart-wrap">
				<div className="trend-chart-yaxis" aria-hidden>
					<span className="trend-chart-y">{peak}</span>
					<span className="trend-chart-y">{mid > 0 && mid < peak ? mid : ""}</span>
					<span className="trend-chart-y">0</span>
				</div>
				<div className="trend-chart-plot">
					<div className="trend-chart-bars" role="img" aria-label={ariaLabel ?? title}>
						{points.map((point, index) => {
							const showLabel = index % step === 0 || index === points.length - 1;
							const dayTotal = series.reduce((sum, s) => sum + (point.values[s.key] ?? 0), 0);
							return (
								<div key={point.date} className="trend-chart-group" tabIndex={0}>
									<div className="trend-chart-tooltip" role="tooltip">
										<div className="trend-chart-tooltip-date">{point.date}</div>
										{series.map((s) => (
											<div
												key={s.key}
												className={`trend-chart-tooltip-row trend-chart-tooltip-row--${s.tone}`}
											>
												{s.label} {point.values[s.key] ?? 0}
											</div>
										))}
										{series.length > 1 && (
											<div className="trend-chart-tooltip-total">
												{t("u.92bcbf71cb")} {dayTotal}
											</div>
										)}
									</div>
									<div className="trend-chart-bar-pair">
										{series.map((s) => {
											const value = point.values[s.key] ?? 0;
											const height = value > 0 ? Math.max(2, (value / peak) * 100) : 0;
											return (
												<div
													key={s.key}
													className={`trend-chart-bar trend-chart-bar--${s.tone}${value === 0 ? " trend-chart-bar--empty" : ""}`}
													style={{
														height: value === 0 ? "2px" : `${height}%`,
													}}
												/>
											);
										})}
									</div>
									<span className={`trend-chart-x${showLabel ? "" : " trend-chart-x--hidden"}`}>
										{formatDayLabel(point.date)}
									</span>
								</div>
							);
						})}
					</div>
				</div>
			</div>
		);
	}

	return (
		<Card
			className={`dashboard-panel${className ? ` ${className}` : ""}`}
			title={title}
			actions={actions}
		>
			<div className="trend-chart-summary">
				{series.map((s) => (
					<div key={s.key} className="trend-chart-stat">
						<span className={`trend-chart-dot trend-chart-dot--${s.tone}`} />
						<span className="trend-chart-stat-label">{s.label}</span>
						<strong>{loading ? "—" : (totals[s.key] ?? 0)}</strong>
					</div>
				))}
			</div>
			{body}
		</Card>
	);
}
