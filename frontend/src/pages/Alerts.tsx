// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { useCallback, useEffect, useMemo, useState } from "react";
import {
	Alert as AlertBanner,
	Badge,
	Button,
	DateTimeText,
	ListTable,
	Modal,
	ModalFooter,
	PageHeader,
	SearchField,
	Select,
	formatApiError,
	useFeedback,
	i18nT,
} from "@kkcore/web";
import { api } from "../lib/api";
import { unwrapData } from "../lib/util";
import type { Alert, PaginatedResponse } from "../lib/types";

const PAGE_SIZE = 20;

export function Alerts() {
	const { toast } = useFeedback();
	const [page, setPage] = useState(1);
	const [payload, setPayload] = useState<PaginatedResponse<Alert> | null>(null);
	const [err, setErr] = useState("");
	const [loaded, setLoaded] = useState(false);
	const [refreshing, setRefreshing] = useState(false);
	const [selected, setSelected] = useState<Alert | null>(null);
	const [searchQuery, setSearchQuery] = useState("");
	const [statusFilter, setStatusFilter] = useState<"all" | "sent" | "failed">(
		"all",
	);

	const load = useCallback(async (p: number, silent = false) => {
		if (silent) setRefreshing(true);
		try {
			const res = await api<PaginatedResponse<Alert>>(
				"/alerts",
				{},
				{ params: { page: p, page_size: PAGE_SIZE } },
			);
			setPayload({
				items: res.items ?? [],
				total: res.total ?? 0,
				page: res.page ?? p,
				per_page: res.per_page ?? PAGE_SIZE,
			});
			setErr("");
		} catch (e: unknown) {
			setErr(formatApiError(e));
		} finally {
			setLoaded(true);
			setRefreshing(false);
		}
	}, []);

	useEffect(() => {
		void load(page);
	}, [load, page]);

	const filtered = useMemo(() => {
		let list = payload?.items ?? [];
		if (statusFilter !== "all")
			list = list.filter((a) => a.status === statusFilter);
		if (searchQuery.trim()) {
			const q = searchQuery.toLowerCase();
			list = list.filter(
				(a) =>
					a.rule?.name?.toLowerCase().includes(q) ||
					a.index_name.toLowerCase().includes(q),
			);
		}
		return list;
	}, [payload?.items, searchQuery, statusFilter]);

	const serverPaging = !searchQuery && statusFilter === "all";
	const perPage = payload?.per_page ?? PAGE_SIZE;
	const total = serverPaging ? (payload?.total ?? 0) : filtered.length;
	const totalPages = Math.max(
		1,
		Math.ceil(total / (serverPaging ? perPage : PAGE_SIZE)),
	);
	const filtering = !!(searchQuery.trim() || statusFilter !== "all");

	async function handleView(alert: Alert) {
		try {
			const res = await api<Alert>(`/alerts/${alert.id}`);
			setSelected(unwrapData(res));
		} catch (e: unknown) {
			toast({ kind: "err", message: formatApiError(e) });
			setSelected(alert);
		}
	}

	async function handleCopyLogs() {
		if (!selected?.logs) return;
		await navigator.clipboard.writeText(JSON.stringify(selected.logs, null, 2));
		toast({ kind: "ok", message: i18nT("action.copied") });
	}

	return (
		<div className="page-stack fade-in">
			<PageHeader
				title={i18nT("nav.alerts")}
				subtitle={i18nT("u.5d032c9ead")}
			/>
			{err ? <AlertBanner tone="error">{err}</AlertBanner> : null}
			<div className="toolbar">
				<SearchField
					className="alerts-search"
					placeholder={i18nT("u.53ab1d8165")}
					value={searchQuery}
					onChange={setSearchQuery}
					aria-label={i18nT("u.53ab1d8165")}
					clearable
					clearLabel={i18nT("u.7b15e5e8e7")}
				/>
				<Select
					value={statusFilter}
					onChange={(e) =>
						setStatusFilter(e.target.value as typeof statusFilter)
					}
				>
					<option value="all">{i18nT("common.all")}</option>
					<option value="sent">{i18nT("status.sent")}</option>
					<option value="failed">{i18nT("status.failed")}</option>
				</Select>
			</div>
			<div className={refreshing ? "table-wrap-busy" : undefined}>
				<ListTable
					items={filtered}
					loaded={loaded}
					storageKey="kkelk-alerts"
					emptyTitle={filtering ? i18nT("u.2896e616ea") : i18nT("u.187b55b399")}
					emptyHint={filtering ? undefined : i18nT("u.5d032c9ead")}
					serverPagination={
						serverPaging
							? {
									total,
									page,
									pageSize: PAGE_SIZE,
									pageSizes: [PAGE_SIZE],
									totalPages,
									showPagination: total > PAGE_SIZE,
									onPageChange: setPage,
									onPageSizeChange: () => undefined,
								}
							: undefined
					}
					columns={[
						{
							head: i18nT("nav.rules"),
							cell: (a) => (
								<>
									<strong>{a.rule?.name || "—"}</strong>
									<div className="muted cell-ellipsis" title={a.index_name}>
										{a.index_name}
									</div>
								</>
							),
						},
						{ head: i18nT("u.b9ae893190"), cell: (a) => a.log_count },
						{
							head: i18nT("field.status"),
							cell: (a) => (
								<Badge tone={a.status === "sent" ? "ok" : "danger"}>
									{a.status === "sent"
										? i18nT("status.sent")
										: i18nT("toast.failed")}
								</Badge>
							),
						},
						{
							head: i18nT("u.89b4aa6364"),
							cell: (a) => (
								<span className="nowrap">
									<DateTimeText value={a.created_at} />
								</span>
							),
						},
					]}
					actions={(a) => (
						<button
							type="button"
							className="btn btn-sm"
							onClick={() => void handleView(a)}
						>
							{i18nT("action.details")}
						</button>
					)}
				/>
			</div>

			<Modal
				open={!!selected}
				title={
					selected
						? i18nT("tpl.ea6e16a15a", {
								p0: selected.rule?.name || selected.id,
							})
						: i18nT("u.775787f843")
				}
				onClose={() => setSelected(null)}
				size="lg"
				footer={
					<ModalFooter
						onCancel={() => setSelected(null)}
						cancelLabel={i18nT("common.close")}
						leading={
							selected?.logs?.length ? (
								<Button
									variant="secondary"
									onClick={() => void handleCopyLogs()}
								>
									{i18nT("u.c4a79c3aa6")}
								</Button>
							) : null
						}
					/>
				}
			>
				{selected && (
					<>
						<div className="detail-grid">
							<div>
								<div className="muted">{i18nT("field.index")}</div>
								<code>{selected.index_name}</code>
							</div>
							<div>
								<div className="muted">{i18nT("u.e19b18b96f")}</div>
								{selected.log_count} ·{" "}
								<Badge tone={selected.status === "sent" ? "ok" : "danger"}>
									{selected.status === "sent"
										? i18nT("status.sent")
										: i18nT("toast.failed")}
								</Badge>
							</div>
							<div className="span-2">
								<div className="muted">{i18nT("field.timeRange")}</div>
								<div>{selected.time_range}</div>
							</div>
							{selected.error_msg ? (
								<div className="span-2">
									<AlertBanner tone="error">{selected.error_msg}</AlertBanner>
								</div>
							) : null}
						</div>
						{selected.logs?.length ? (
							<pre className="app-code-block" style={{ maxHeight: 360 }}>
								{JSON.stringify(selected.logs, null, 2)}
							</pre>
						) : (
							<p className="muted">{i18nT("u.ca1788dd19")}</p>
						)}
					</>
				)}
			</Modal>
		</div>
	);
}
