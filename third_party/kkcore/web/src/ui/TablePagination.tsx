// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { useCallback, useEffect, useRef } from "react";
import { t } from "../i18n";
import { useLocale } from "../locale";

type Props = {
	page: number;
	pageSize: number;
	total: number;
	totalPages: number;
	pageSizes: readonly number[];
	show: boolean;
	onPageChange: (page: number) => void;
	onPageSizeChange: (size: number) => void;
	compact?: boolean;
	rowsPerPageHint?: string;
};

function scrollParent(el: HTMLElement | null): HTMLElement | Window {
	let node = el?.parentElement ?? null;
	while (node) {
		const overflowY = getComputedStyle(node).overflowY;
		if (overflowY === "auto" || overflowY === "scroll") return node;
		node = node.parentElement;
	}
	return window;
}

/**
 * Keeps the viewport anchored across a page change. Swapping rows for a skeleton
 * shrinks the document, so the scroll container clamps to the top and the user
 * loses their place. Re-applies the offset until the new rows are laid out.
 *
 * ponytail: bounded rAF loop instead of observing layout; any real user scroll
 * cancels it. Upgrade to a ResizeObserver if a list ever loads slower than the
 * deadline below.
 */
function useAnchoredScroll(ref: React.RefObject<HTMLElement | null>) {
	const cancelRef = useRef<(() => void) | null>(null);
	useEffect(() => () => cancelRef.current?.(), []);

	return useCallback(() => {
		cancelRef.current?.();

		const target = scrollParent(ref.current);
		const isWindow = target === window;
		const read = () => (isWindow ? window.scrollY : (target as HTMLElement).scrollTop);
		const write = (top: number) => {
			if (isWindow) window.scrollTo({ top });
			else (target as HTMLElement).scrollTop = top;
		};

		const want = read();
		if (want <= 0) return;

		let raf = 0;
		const stop = () => {
			cancelAnimationFrame(raf);
			window.removeEventListener("wheel", stop);
			window.removeEventListener("touchstart", stop);
			window.removeEventListener("keydown", stop);
			cancelRef.current = null;
		};
		window.addEventListener("wheel", stop, { passive: true });
		window.addEventListener("touchstart", stop, { passive: true });
		window.addEventListener("keydown", stop);

		const deadline = performance.now() + 700;
		const tick = () => {
			if (Math.abs(read() - want) > 1) write(want);
			if (performance.now() < deadline) raf = requestAnimationFrame(tick);
			else stop();
		};
		raf = requestAnimationFrame(tick);
		cancelRef.current = stop;
	}, [ref]);
}

export function TablePagination({
	page,
	pageSize,
	total,
	totalPages,
	pageSizes,
	show,
	onPageChange,
	onPageSizeChange,
	compact,
	rowsPerPageHint,
}: Props) {
	useLocale();
	const rootRef = useRef<HTMLDivElement>(null);
	const anchorScroll = useAnchoredScroll(rootRef);

	const changePage = (next: number) => {
		anchorScroll();
		onPageChange(next);
	};

	const changePageSize = (size: number) => {
		anchorScroll();
		onPageSizeChange(size);
	};

	if (!show) return null;

	const start = total === 0 ? 0 : (page - 1) * pageSize + 1;
	const end = Math.min(page * pageSize, total);
	const pages = paginationPages(page, totalPages);

	return (
		<div ref={rootRef} className={`table-pagination${compact ? " table-pagination-compact" : ""}`}>
			<span className="table-pagination-info">
				{t("pagination.range", { start, end, total })}
				{rowsPerPageHint ? ` · ${rowsPerPageHint}` : ""}
			</span>
			<div className="table-pagination-controls">
				<label className="table-pagination-size">
					{t("pagination.perPage")}
					<select value={pageSize} onChange={(e) => changePageSize(+e.target.value)}>
						{pageSizes.map((n) => (
							<option key={n} value={n}>
								{n}
							</option>
						))}
					</select>
				</label>
				<button
					type="button"
					className="btn btn-sm btn-secondary"
					disabled={page <= 1}
					onClick={() => changePage(page - 1)}
				>
					{t("pagination.prev")}
				</button>
				<div className="table-pagination-pages">
					{pages.map((p, i) =>
						p === "…" ? (
							<span key={`gap-${i}`} className="table-pagination-ellipsis">
								…
							</span>
						) : (
							<button
								key={p}
								type="button"
								className={`table-pagination-page${p === page ? " active" : ""}`}
								onClick={() => changePage(p)}
							>
								{p}
							</button>
						),
					)}
				</div>
				<button
					type="button"
					className="btn btn-sm btn-secondary"
					disabled={page >= totalPages}
					onClick={() => changePage(page + 1)}
				>
					{t("pagination.next")}
				</button>
			</div>
		</div>
	);
}

/** Page buttons with ellipses. Exported for tests and custom pagers. */
export function paginationPages(current: number, total: number): (number | "…")[] {
	if (total <= 7) {
		return Array.from({ length: total }, (_, i) => i + 1);
	}
	const pages: (number | "…")[] = [1];
	if (current > 3) pages.push("…");
	const from = Math.max(2, current - 1);
	const to = Math.min(total - 1, current + 1);
	for (let p = from; p <= to; p++) pages.push(p);
	if (current < total - 2) pages.push("…");
	pages.push(total);
	return pages;
}
