// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { Fragment, type ReactNode, useCallback, useEffect, useRef, useState } from "react";
import { formatApiError } from "../api";
import { useFeedback } from "../feedback";
import { t } from "../i18n";
import { formatDateTime } from "../datetime";
import { useServerPagination } from "../pagination";
import { AuditDetailToggle, formatAuditDetail } from "./AuditDetail";
import { CodeBlock } from "./CodeBlock";
import { EmptyState } from "./EmptyState";
import { PageHeader } from "./PageHeader";
import { SkeletonTable } from "./Skeleton";
import { TablePagination } from "./TablePagination";

export type AuditRow = {
	id: string;
	created_at: string;
	username?: string;
	action: string;
	ip?: string;
	detail?: unknown;
};

export type AuditsExtraColumn = {
	header: string;
	render: (row: AuditRow) => ReactNode;
};

export type AuditsPageProps = {
	load: (q: { pageSize: number; offset: number }) => Promise<{ items: AuditRow[]; total: number }>;
	paginationKey?: string;
	title?: string;
	subtitle?: string;
	emptyDescription?: string;
	toolbar?: ReactNode;
	/** Map action codes to display labels. */
	formatAction?: (action: string) => ReactNode;
	extraColumns?: AuditsExtraColumn[];
};

export function AuditsPage({
	load,
	paginationKey = "audits",
	title,
	subtitle,
	emptyDescription,
	toolbar,
	formatAction,
	extraColumns = [],
}: AuditsPageProps) {
	const { toast } = useFeedback();
	const [items, setItems] = useState<AuditRow[]>([]);
	const [total, setTotal] = useState(0);
	const [expanded, setExpanded] = useState<string | null>(null);
	const hasLoadedRef = useRef(false);
	const fetchSeq = useRef(0);
	const pagination = useServerPagination(paginationKey, total);
	const { pageSize, offset } = pagination;
	const pageTitle = title ?? t("page.audits");
	const emptyHint = emptyDescription ?? t("empty.audits");

	const reload = useCallback(async () => {
		const seq = ++fetchSeq.current;
		try {
			const res = await load({ pageSize, offset });
			if (seq !== fetchSeq.current) return;
			setItems(res.items ?? []);
			setTotal(res.total ?? 0);
			hasLoadedRef.current = true;
		} catch (err) {
			if (seq !== fetchSeq.current) return;
			toast({
				kind: "err",
				title: t("toast.loadFailed"),
				message: formatApiError(err),
			});
		}
	}, [load, offset, pageSize, toast]);

	useEffect(() => {
		void reload();
	}, [reload]);

	return (
		<div className="page-stack">
			<PageHeader title={pageTitle} subtitle={subtitle} />
			{toolbar}
			{!hasLoadedRef.current ? <SkeletonTable rows={5} cols={5} label={pageTitle} /> : null}
			{hasLoadedRef.current && total === 0 ? (
				<EmptyState title={t("empty.audits")} description={emptyHint} />
			) : null}
			{hasLoadedRef.current && total > 0 ? (
				<>
					<table className="data-table">
						<thead>
							<tr>
								<th>{t("u.89b4aa6364")}</th>
								<th>{t("nav.usersShort")}</th>
								<th>{t("field.action")}</th>
								{extraColumns.map((col) => (
									<th key={col.header}>{col.header}</th>
								))}
								<th>IP</th>
								<th />
							</tr>
						</thead>
						<tbody>
							{items.map((a) => {
								const detail = formatAuditDetail(a.detail);
								const open = expanded === a.id;
								const colSpan = 5 + extraColumns.length;
								return (
									<Fragment key={a.id}>
										<tr>
											<td className="nowrap">{formatDateTime(a.created_at)}</td>
											<td>{a.username || "—"}</td>
											<td>{formatAction ? formatAction(a.action) : a.action}</td>
											{extraColumns.map((col) => (
												<td key={col.header}>{col.render(a)}</td>
											))}
											<td>{a.ip || "—"}</td>
											<td>
												<AuditDetailToggle
													open={open}
													hasDetail={!!detail}
													onToggle={() => setExpanded(open ? null : a.id)}
												/>
											</td>
										</tr>
										{open && detail ? (
											<tr>
												<td colSpan={colSpan}>
													<CodeBlock code={detail} lang="json" maxLines={12} />
												</td>
											</tr>
										) : null}
									</Fragment>
								);
							})}
						</tbody>
					</table>
					<TablePagination
						page={pagination.page}
						pageSize={pagination.pageSize}
						total={total}
						totalPages={pagination.totalPages}
						pageSizes={pagination.pageSizes}
						show={pagination.showPagination}
						onPageChange={pagination.setPage}
						onPageSizeChange={pagination.setPageSize}
					/>
				</>
			) : null}
		</div>
	);
}
