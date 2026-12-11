// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { useCallback, useEffect, useMemo, useState } from "react";
import { Alert, PageHeader, StatCard, TrendChart, i18nT } from "@kkcore/web";
import { api } from "../lib/api";
import { errMsg, unwrapData } from "../lib/util";
import type { RuleTimeSeriesStats, StatusPayload } from "../lib/types";

const REFRESH_MS = 5 * 60 * 1000;

function esValue(es?: StatusPayload["elasticsearch"]) {
	if (!es || es.total === 0) return i18nT("status.unconfigured");
	if (es.failed_count === 0) return i18nT("tpl.e5c5327de2", { p0: es.total });
	if (es.success_count === 0) return i18nT("tpl.73528af016", { p0: es.total });
	return i18nT("tpl.64005fb22c", { p0: es.success_count, p1: es.total });
}

export function Dashboard() {
	const [status, setStatus] = useState<StatusPayload | null>(null);
	const [series, setSeries] = useState<RuleTimeSeriesStats[]>([]);
	const [err, setErr] = useState("");
	const [loading, setLoading] = useState(true);
	const [refreshing, setRefreshing] = useState(false);

	const load = useCallback(async (silent = false) => {
		if (silent) setRefreshing(true);
		else setLoading(true);
		setErr("");
		try {
			const [st, ts] = await Promise.all([
				api<StatusPayload>("/status").then((r) => unwrapData<StatusPayload>(r)),
				api<RuleTimeSeriesStats[]>(
					"/alerts/rule-timeseries",
					{},
					{ params: { duration: "24h", interval: 60 } },
				).then((r) => unwrapData<RuleTimeSeriesStats[]>(r)),
			]);
			setStatus(st);
			setSeries(ts ?? []);
		} catch (e: unknown) {
			setErr(errMsg(e, i18nT("toast.loadFailed")));
		} finally {
			setLoading(false);
			setRefreshing(false);
		}
	}, []);

	useEffect(() => {
		void load();
		const id = window.setInterval(() => void load(true), REFRESH_MS);
		return () => window.clearInterval(id);
	}, [load]);

	const trendPoints = useMemo(() => {
		const timeOrder = new Map<string, number>();
		for (const rule of series) {
			rule.data_points?.forEach((p, i) => {
				if (!p.time) return;
				const prev = timeOrder.get(p.time);
				if (prev === undefined || i < prev) timeOrder.set(p.time, i);
			});
		}
		const times = Array.from(timeOrder.keys()).sort(
			(a, b) => (timeOrder.get(a) ?? 0) - (timeOrder.get(b) ?? 0),
		);
		return times.map((time) => {
			let alerts = 0;
			for (const rule of series) {
				const hit = rule.data_points?.find((p) => p.time === time);
				alerts += hit?.value || 0;
			}
			return { date: time, values: { alerts } };
		});
	}, [series]);

	const enabled = status?.rules.enabled ?? 0;
	const total = status?.rules.total ?? 0;

	if (loading) return <p className="loading">{i18nT("common.loading")}</p>;

	return (
		<div className="page-stack dashboard-page fade-in">
			<PageHeader
				title={i18nT("page.overview")}
				subtitle={i18nT("u.99c3347d35")}
			/>
			{err ? <Alert tone="error">{err}</Alert> : null}
			<div className="grid-stats dashboard-stats">
				<StatCard
					label={i18nT("nav.rules")}
					value={
						total ? i18nT("tpl.360fd66031", { p0: enabled, p1: total }) : "0"
					}
					hint={refreshing ? i18nT("action.refreshing") : undefined}
				/>
				<StatCard
					label={i18nT("u.46cb35ee68")}
					value={status?.alerts_24h?.total ?? 0}
				/>
				<StatCard
					label={i18nT("nav.sources")}
					value={esValue(status?.elasticsearch)}
				/>
			</div>
			<TrendChart
				title={i18nT("u.2be0b9e08c")}
				series={[{ key: "alerts", label: i18nT("nav.alerts"), tone: "accent" }]}
				points={trendPoints}
				emptyMessage={i18nT("empty.noData")}
				loading={refreshing && trendPoints.length === 0}
			/>
		</div>
	);
}
