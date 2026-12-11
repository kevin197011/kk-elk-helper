// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { Fragment, type ReactNode } from "react";
import { usePagination, type PaginationOptions } from "../pagination";
import { Checkbox } from "./Toggle";
import { EmptyState } from "./EmptyState";
import { SkeletonTable } from "./Skeleton";
import { Table } from "./Table";
import { TablePagination } from "./TablePagination";

export type ListTableColumn<T> = {
	/** Header label or custom node (e.g. sortable th button). */
	head: ReactNode;
	cell: (row: T) => ReactNode;
	/** Stable key; defaults to string `head`, else `col-${index}`. */
	key?: string;
	/** Applied to both `<th>` and `<td>` (column width / sticky). */
	className?: string;
};

/** One server-fetched page + pager controls (items already sliced by API). */
export type ListTableServerPagination = {
	total: number;
	page: number;
	pageSize: number;
	pageSizes: readonly number[];
	totalPages: number;
	showPagination: boolean;
	onPageChange: (page: number) => void;
	onPageSizeChange: (size: number) => void;
};

/** Leading checkbox column; keys match `rowKey(row)`. */
export type ListTableSelection<T> = {
	selectedKeys: readonly string[];
	onChange: (keys: string[]) => void;
	/** Default: every row on the page is selectable. */
	isRowSelectable?: (row: T) => boolean;
	selectAllLabel?: string;
	rowAriaLabel?: (row: T) => string;
};

export type ListTableProps<T> = {
	items: T[];
	/** False → SkeletonTable (first paint only). */
	loaded: boolean;
	storageKey: string;
	columns: ListTableColumn<T>[];
	/** Row action cell (edit/delete…). Omits the trailing column when unset. */
	actions?: (row: T) => ReactNode;
	emptyTitle: string;
	emptyHint?: string;
	emptyAction?: ReactNode;
	/** Defaults to `String(row.id)` when the row has an `id`. */
	rowKey?: (row: T) => string;
	/** Optional class on each `<tr>` (e.g. urgency tint). */
	rowClassName?: (row: T) => string | undefined;
	/** Optional row click (e.g. navigate to detail). */
	onRowClick?: (row: T) => void;
	paginationOptions?: PaginationOptions;
	/**
	 * When set, `items` is one API page — no client slice.
	 * Empty uses `serverPagination.total === 0`.
	 */
	serverPagination?: ListTableServerPagination;
	/**
	 * When true, render every `items` row and omit `TablePagination`
	 * (caller already paged, e.g. kksec DataTable + separate Pagination).
	 */
	hidePagination?: boolean;
	/** Multi-select leading column (page-scoped select-all). */
	selection?: ListTableSelection<T>;
	/**
	 * When non-null, render a full-width detail row under the data row
	 * (e.g. deploy job expand panel).
	 */
	renderExpandedRow?: (row: T) => ReactNode | null | undefined;
	/** Class on the expand `<tr>` (e.g. `jobs-row-expand`). */
	expandedClassName?: string;
	/** Extra class on Table's `.table-wrap`. */
	wrapClassName?: string;
	className?: string;
};

function defaultRowKey<T>(row: T): string {
	const id = (row as { id?: string | number }).id;
	if (id != null && id !== "") return String(id);
	return JSON.stringify(row);
}

function columnKey<T>(c: ListTableColumn<T>, index: number): string {
	if (c.key) return c.key;
	if (typeof c.head === "string") return c.head;
	return `col-${index}`;
}

/**
 * Resource list shell: skeleton → EmptyState → Table + TablePagination.
 * Prefer this over a bare `data-table` so empty and loading look the same everywhere.
 * Client lists use `usePagination`; API-paged lists pass `serverPagination`.
 */
export function ListTable<T>({
	items,
	loaded,
	storageKey,
	columns,
	actions,
	emptyTitle,
	emptyHint,
	emptyAction,
	rowKey = defaultRowKey,
	rowClassName,
	onRowClick,
	paginationOptions,
	serverPagination,
	hidePagination = false,
	selection,
	renderExpandedRow,
	expandedClassName,
	wrapClassName,
	className = "",
}: ListTableProps<T>) {
	const clientPagination = usePagination(items, storageKey, paginationOptions);
	const colCount = columns.length + (actions ? 1 : 0) + (selection ? 1 : 0);
	const pageRows = serverPagination || hidePagination ? items : clientPagination.pageItems;
	const empty = serverPagination != null ? serverPagination.total === 0 : items.length === 0;

	if (!loaded) {
		return <SkeletonTable rows={5} cols={colCount} className={className} />;
	}
	if (empty) {
		return (
			<EmptyState
				title={emptyTitle}
				description={emptyHint}
				action={emptyAction}
				className={className}
			/>
		);
	}

	const pager = serverPagination
		? {
				page: serverPagination.page,
				pageSize: serverPagination.pageSize,
				total: serverPagination.total,
				totalPages: serverPagination.totalPages,
				pageSizes: serverPagination.pageSizes,
				show: serverPagination.showPagination,
				onPageChange: serverPagination.onPageChange,
				onPageSizeChange: serverPagination.onPageSizeChange,
			}
		: {
				page: clientPagination.page,
				pageSize: clientPagination.pageSize,
				total: clientPagination.total,
				totalPages: clientPagination.totalPages,
				pageSizes: clientPagination.pageSizes,
				show: clientPagination.showPagination,
				onPageChange: clientPagination.setPage,
				onPageSizeChange: clientPagination.setPageSize,
			};

	const selectableOnPage = selection
		? pageRows
				.filter((row) => (selection.isRowSelectable ? selection.isRowSelectable(row) : true))
				.map((row) => rowKey(row))
		: [];
	const selectedSet = selection ? new Set(selection.selectedKeys) : null;
	const allOnPage =
		!!selection &&
		selectableOnPage.length > 0 &&
		selectableOnPage.every((k) => selectedSet!.has(k));
	const someOnPage = !!selection && selectableOnPage.some((k) => selectedSet!.has(k));

	function togglePage(on: boolean) {
		if (!selection) return;
		const pageSet = new Set(selectableOnPage);
		if (on) {
			selection.onChange([...new Set([...selection.selectedKeys, ...selectableOnPage])]);
			return;
		}
		selection.onChange(selection.selectedKeys.filter((k) => !pageSet.has(k)));
	}

	function toggleRow(key: string, on: boolean) {
		if (!selection) return;
		if (on) {
			selection.onChange(
				selection.selectedKeys.includes(key)
					? [...selection.selectedKeys]
					: [...selection.selectedKeys, key],
			);
			return;
		}
		selection.onChange(selection.selectedKeys.filter((k) => k !== key));
	}

	return (
		<>
			<Table className={className} wrapClassName={wrapClassName}>
				<thead>
					<tr>
						{selection ? (
							<th className="cell-check">
								<Checkbox
									checked={allOnPage}
									disabled={selectableOnPage.length === 0}
									ref={(el) => {
										if (el) el.indeterminate = someOnPage && !allOnPage;
									}}
									onChange={(e) => togglePage(e.target.checked)}
									aria-label={selection.selectAllLabel}
									onClick={(e) => e.stopPropagation()}
								/>
							</th>
						) : null}
						{columns.map((c, i) => (
							<th key={columnKey(c, i)} className={c.className}>
								{c.head}
							</th>
						))}
						{actions ? <th /> : null}
					</tr>
				</thead>
				<tbody>
					{pageRows.map((row) => {
						const key = rowKey(row);
						const selectable = selection
							? selection.isRowSelectable
								? selection.isRowSelectable(row)
								: true
							: false;
						const expanded = renderExpandedRow?.(row);
						return (
							<Fragment key={key}>
								<tr
									className={
										[rowClassName?.(row), onRowClick ? "row-click" : ""]
											.filter(Boolean)
											.join(" ") || undefined
									}
									onClick={onRowClick ? () => onRowClick(row) : undefined}
								>
									{selection ? (
										<td className="cell-check" onClick={(e) => e.stopPropagation()}>
											{selectable ? (
												<Checkbox
													checked={selectedSet!.has(key)}
													onChange={(e) => toggleRow(key, e.target.checked)}
													aria-label={selection.rowAriaLabel?.(row)}
												/>
											) : null}
										</td>
									) : null}
									{columns.map((c, i) => (
										<td key={columnKey(c, i)} className={c.className}>
											{c.cell(row)}
										</td>
									))}
									{actions ? (
										<td>
											<div className="row-actions" onClick={(e) => e.stopPropagation()}>
												{actions(row)}
											</div>
										</td>
									) : null}
								</tr>
								{expanded != null ? (
									<tr className={expandedClassName}>
										<td colSpan={colCount}>{expanded}</td>
									</tr>
								) : null}
							</Fragment>
						);
					})}
				</tbody>
			</Table>
			{hidePagination ? null : (
				<TablePagination
					compact={paginationOptions?.compact}
					page={pager.page}
					pageSize={pager.pageSize}
					total={pager.total}
					totalPages={pager.totalPages}
					pageSizes={pager.pageSizes}
					show={pager.show}
					onPageChange={pager.onPageChange}
					onPageSizeChange={pager.onPageSizeChange}
				/>
			)}
		</>
	);
}
