// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

export function pageQuery(page: number, perPage: number, extra?: Record<string, string>) {
	const p = new URLSearchParams({ page: String(page), per_page: String(perPage) });
	if (extra) {
		for (const [k, v] of Object.entries(extra)) {
			if (v) p.set(k, v);
		}
	}
	return `?${p.toString()}`;
}

export function offsetQuery(limit: number, offset: number, extra?: Record<string, string>) {
	const p = new URLSearchParams({ limit: String(limit), offset: String(offset) });
	if (extra) {
		for (const [k, v] of Object.entries(extra)) {
			if (v) p.set(k, v);
		}
	}
	return `?${p.toString()}`;
}

export function recordQuery(type: string, q: string) {
	const p = new URLSearchParams();
	if (type) p.set("type", type);
	if (q.trim()) p.set("q", q.trim());
	const s = p.toString();
	return s ? `?${s}` : "";
}
