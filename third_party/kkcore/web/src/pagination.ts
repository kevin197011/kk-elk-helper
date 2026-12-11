// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { useEffect, useMemo, useRef, useState } from "react";

export const PAGE_SIZES = [10, 20, 50, 100] as const;
export const COMPACT_PAGE_SIZES = [5, 10, 20, 50] as const;

const STORAGE_PREFIX = "kk_page_size_";

export type PaginationOptions = {
	compact?: boolean;
	pageSizes?: readonly number[];
	defaultPageSize?: number;
};

function pickSmartPageSize(
	total: number,
	sizes: readonly number[],
	defaultPageSize?: number,
): number {
	if (defaultPageSize != null && sizes.includes(defaultPageSize)) {
		return defaultPageSize;
	}
	const target = total <= 10 ? 10 : total <= 50 ? 20 : 50;
	return sizes.find((size) => size >= target) ?? sizes[sizes.length - 1] ?? target;
}

function pageSizesFor(options?: PaginationOptions): readonly number[] {
	if (options?.pageSizes?.length) return options.pageSizes;
	return options?.compact ? COMPACT_PAGE_SIZES : PAGE_SIZES;
}

function usePageSizes(options?: PaginationOptions): readonly number[] {
	const customSizes = options?.pageSizes;
	const signature = customSizes?.join(",");
	return useMemo(
		() => [...pageSizesFor(options)],
		// Stabilize inline custom arrays by value; callers need not memoize options.
		// eslint-disable-next-line react-hooks/exhaustive-deps
		[options?.compact, signature],
	);
}

function defaultPageSizeFor(sizes: readonly number[], options?: PaginationOptions): number {
	if (options?.defaultPageSize != null && sizes.includes(options.defaultPageSize)) {
		return options.defaultPageSize;
	}
	return sizes[0] ?? (options?.compact ? 5 : 20);
}

function readStoredPageSize(key: string, sizes: readonly number[]): number | null {
	try {
		const storageKey = `${STORAGE_PREFIX}${key}`;
		const raw = localStorage.getItem(storageKey);
		const stored = raw ? Number.parseInt(raw, 10) : Number.NaN;
		if (sizes.includes(stored)) return stored;

		// One-time migration from former product prefixes such as
		// kkdeploy_page_size_* and kksso_page_size_*.
		const legacySuffix = `_page_size_${key}`;
		for (let index = 0; index < localStorage.length; index += 1) {
			const legacyKey = localStorage.key(index);
			if (!legacyKey?.endsWith(legacySuffix)) continue;
			const legacy = Number.parseInt(localStorage.getItem(legacyKey) ?? "", 10);
			if (!sizes.includes(legacy)) continue;
			localStorage.setItem(storageKey, String(legacy));
			return legacy;
		}
		return null;
	} catch {
		return null;
	}
}

/** Client-side pagination for lists already loaded in memory. */
export function usePagination<T>(items: T[], key: string, options?: PaginationOptions) {
	const pageSizes = usePageSizes(options);
	const defaultPageSize = defaultPageSizeFor(pageSizes, options);
	const [page, setPage] = useState(1);
	const [pageSize, setPageSizeState] = useState(
		() => readStoredPageSize(key, pageSizes) ?? defaultPageSize,
	);
	const seeded = useRef(!!readStoredPageSize(key, pageSizes));

	const total = items.length;
	const totalPages = Math.max(1, Math.ceil(total / pageSize) || 1);
	const effectivePage = Math.min(page, totalPages);

	useEffect(() => {
		if (seeded.current || total === 0) return;
		setPageSizeState(pickSmartPageSize(total, pageSizes, options?.defaultPageSize));
		seeded.current = true;
	}, [options?.defaultPageSize, pageSizes, total]);

	useEffect(() => {
		if (!pageSizes.includes(pageSize)) {
			setPageSizeState(defaultPageSize);
			setPage(1);
		}
	}, [defaultPageSize, pageSize, pageSizes]);

	useEffect(() => {
		if (page !== effectivePage) setPage(effectivePage);
	}, [page, effectivePage]);

	const pageItems = useMemo(() => {
		const start = (effectivePage - 1) * pageSize;
		return items.slice(start, start + pageSize);
	}, [items, effectivePage, pageSize]);

	function setPageSize(size: number) {
		setPageSizeState(size);
		try {
			localStorage.setItem(`${STORAGE_PREFIX}${key}`, String(size));
		} catch {
			/* ignore quota */
		}
		setPage(1);
	}

	function resetPage() {
		setPage(1);
	}

	return {
		pageItems,
		page: effectivePage,
		setPage,
		pageSize,
		setPageSize,
		pageSizes,
		total,
		totalPages,
		showPagination: total > pageSize,
		resetPage,
	};
}

/** Server-side pagination prefs (page / pageSize persisted per list key). */
export function useServerPagination(key: string, total: number, options?: PaginationOptions) {
	const compact = options?.compact ?? false;
	const pageSizes = usePageSizes(options);
	const defaultPageSize = defaultPageSizeFor(pageSizes, options);
	const [page, setPage] = useState(1);
	const [pageSize, setPageSizeState] = useState(
		() => readStoredPageSize(key, pageSizes) ?? defaultPageSize,
	);
	const seeded = useRef(!!readStoredPageSize(key, pageSizes));

	useEffect(() => {
		if (seeded.current || total === 0) return;
		setPageSizeState(pickSmartPageSize(total, pageSizes, options?.defaultPageSize));
		seeded.current = true;
	}, [options?.defaultPageSize, pageSizes, total]);

	useEffect(() => {
		if (!pageSizes.includes(pageSize)) {
			setPageSizeState(defaultPageSize);
			setPage(1);
		}
	}, [defaultPageSize, pageSize, pageSizes]);

	const totalPages = Math.max(1, Math.ceil(total / pageSize) || 1);
	const effectivePage = Math.min(page, totalPages);

	useEffect(() => {
		if (page !== effectivePage) setPage(effectivePage);
	}, [page, effectivePage]);

	function setPageSize(size: number) {
		setPageSizeState(size);
		try {
			localStorage.setItem(`${STORAGE_PREFIX}${key}`, String(size));
		} catch {
			/* ignore */
		}
		setPage(1);
	}

	function resetPage() {
		setPage(1);
	}

	return {
		page: effectivePage,
		setPage,
		pageSize,
		setPageSize,
		pageSizes,
		totalPages,
		showPagination: compact ? total > 0 : total > pageSize,
		resetPage,
		offset: (effectivePage - 1) * pageSize,
	};
}
