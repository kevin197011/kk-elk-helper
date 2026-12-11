// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { fieldErrors } from "./field";
import type { ApiError } from "./types";
import { TRACE_HEADER, formatApiError, newTraceId, pickTraceId } from "./trace";
import { acceptLanguageHeader, t } from "./i18n";
import { clearLoginWelcome, noteSessionToken } from "./loginWelcome";
import "./i18n-bootstrap";

export type { ApiError } from "./types";
export { formatApiError } from "./trace";

export type ApiAuth = "cookie" | "bearer" | "none";

export type ApiClientOptions = {
	/** API prefix (default `/api/v1`; kkcert uses `/api`). */
	basePath?: string;
	auth?: ApiAuth;
	/** Bearer token localStorage key (default `kk_session_token`). */
	tokenKey?: string;
	loginPath?: string;
	/** Redirect to login on 401 (default: bearer yes, cookie/no false). */
	redirectOn401?: boolean;
	credentials?: RequestCredentials;
	/** Extra cleanup after token clear on 401 (e.g. remove cached user JSON). */
	onUnauthorized?: () => void;
};

export type RequestOptions = {
	params?: Record<string, string | number | boolean | undefined | null>;
	responseType?: "json" | "blob";
	signal?: AbortSignal;
};

export function loginErrorMessage(message?: string): string {
	const invalid = t("auth.invalidCredentials");
	const lines = (message || "").split("\n");
	const raw = lines[0].trim();
	const rest = lines.slice(1).join("\n").trim();
	if (!raw) return invalid;
	const m = raw.toLowerCase();
	if (m === "invalid credentials" || m === "invalid username or password" || m === "unauthorized") {
		return rest ? `${invalid}\n${rest}` : invalid;
	}
	return message || invalid;
}

/** Resolve VITE_API_URL-style base to `/api/v1` prefix. */
export function resolveApiBaseURL(apiUrl = "/"): string {
	if (apiUrl === "/" || apiUrl === "") return "/api/v1";
	if (apiUrl.endsWith("/api/v1")) return apiUrl;
	return `${apiUrl.replace(/\/$/, "")}/api/v1`;
}

function parseApiError(
	data: unknown,
	status: number,
	statusText: string,
	traceId?: string,
): ApiError {
	const body = data as {
		message?: string;
		error_code?: string;
		confirmation_id?: string;
		trace_id?: string;
	} | null;
	const err = new Error(body?.message || statusText) as ApiError;
	err.status = status;
	err.data = data;
	err.errorCode = body?.error_code;
	err.traceId = traceId || body?.trace_id || "";
	err.fieldErrors = fieldErrors(err);
	if (err.traceId) {
		err.message = formatApiError(err);
	}
	return err;
}

function appendParams(path: string, params?: RequestOptions["params"]): string {
	if (!params) return path;
	const q = new URLSearchParams();
	for (const [k, v] of Object.entries(params)) {
		if (v !== undefined && v !== null) q.set(k, String(v));
	}
	const qs = q.toString();
	return qs ? `${path}${path.includes("?") ? "&" : "?"}${qs}` : path;
}

function bodyInit(body: unknown, headers: HeadersInit): BodyInit | undefined {
	if (body === undefined || body === null) return undefined;
	if (typeof FormData !== "undefined" && body instanceof FormData) {
		const h = headers as Record<string, string>;
		delete h["Content-Type"];
		delete h["content-type"];
		return body;
	}
	if (typeof body === "string" || body instanceof Blob || body instanceof URLSearchParams) {
		return body;
	}
	(headers as Record<string, string>)["Content-Type"] = "application/json";
	return JSON.stringify(body);
}

import { SESSION_TOKEN_KEY, adoptRenewedToken } from "./session";

export function createApiClient(opts: ApiClientOptions = {}) {
	const base = opts.basePath ?? "/api/v1";
	const auth = opts.auth ?? "bearer";
	const tokenKey = opts.tokenKey ?? SESSION_TOKEN_KEY;
	const loginPath = opts.loginPath ?? "/login";
	const redirectOn401 = opts.redirectOn401 ?? auth === "bearer";
	const credentials = opts.credentials ?? (auth === "cookie" ? "include" : "omit");

	function headers(extra?: HeadersInit, json = true): HeadersInit {
		const h: Record<string, string> = { ...(extra as Record<string, string>) };
		if (json && !h["Content-Type"]) h["Content-Type"] = "application/json";
		if (auth === "bearer") {
			const token = localStorage.getItem(tokenKey);
			if (token) h.Authorization = `Bearer ${token}`;
		}
		if (!h[TRACE_HEADER] && !h["x-trace-id"]) {
			h[TRACE_HEADER] = newTraceId();
		}
		if (!h["Accept-Language"] && !h["accept-language"]) {
			h["Accept-Language"] = acceptLanguageHeader();
		}
		return h;
	}

	function onUnauthorized() {
		if (auth === "bearer") localStorage.removeItem(tokenKey);
		opts.onUnauthorized?.();
		if (redirectOn401 && !window.location.pathname.startsWith(loginPath)) {
			window.location.href = loginPath;
		}
	}

	async function request<T>(
		path: string,
		init: RequestInit = {},
		reqOpts: RequestOptions = {},
	): Promise<{ data: T }> {
		const url = base + appendParams(path, reqOpts.params);
		const isBlob = reqOpts.responseType === "blob";
		const body = init.body;
		const isForm = typeof FormData !== "undefined" && body instanceof FormData;
		const hdrs = headers(init.headers, !isBlob && !isForm && body !== undefined);
		const sent =
			(hdrs as Record<string, string>)[TRACE_HEADER] ||
			(hdrs as Record<string, string>)["x-trace-id"];
		const res = await fetch(url, {
			credentials,
			...init,
			signal: reqOpts.signal ?? init.signal,
			headers: hdrs,
		});
		if (auth === "bearer") adoptRenewedToken(res.headers, tokenKey);

		if (res.status === 401) {
			onUnauthorized();
			if (!isBlob) {
				const text = await res.text();
				const data = text ? JSON.parse(text) : null;
				throw parseApiError(data, res.status, res.statusText, pickTraceId(res, data, sent));
			}
			throw parseApiError(null, res.status, res.statusText, pickTraceId(res, null, sent));
		}

		if (isBlob) {
			if (!res.ok)
				throw parseApiError(null, res.status, res.statusText, pickTraceId(res, null, sent));
			return { data: (await res.blob()) as T };
		}

		const text = await res.text();
		const data = text ? JSON.parse(text) : null;
		if (res.status === 204) return { data: null as T };
		if (res.status === 202 && (data as { confirmation_id?: string })?.confirmation_id) {
			throw parseApiError(data, res.status, res.statusText, pickTraceId(res, data, sent));
		}
		if (!res.ok)
			throw parseApiError(data, res.status, res.statusText, pickTraceId(res, data, sent));
		return { data: data as T };
	}

	async function api<T>(
		path: string,
		init: RequestInit = {},
		reqOpts?: RequestOptions,
	): Promise<T> {
		const { data } = await request<T>(path, init, reqOpts);
		return data;
	}

	function get<T>(path: string, reqOpts?: RequestOptions) {
		return request<T>(path, { method: "GET" }, reqOpts);
	}

	function post<T>(path: string, body?: unknown, reqOpts?: RequestOptions) {
		const isForm = typeof FormData !== "undefined" && body instanceof FormData;
		const h = headers(undefined, !isForm);
		return request<T>(path, { method: "POST", headers: h, body: bodyInit(body, h) }, reqOpts);
	}

	function put<T>(path: string, body?: unknown, reqOpts?: RequestOptions) {
		const isForm = typeof FormData !== "undefined" && body instanceof FormData;
		const h = headers(undefined, !isForm);
		return request<T>(path, { method: "PUT", headers: h, body: bodyInit(body, h) }, reqOpts);
	}

	function patch<T>(path: string, body?: unknown, reqOpts?: RequestOptions) {
		const isForm = typeof FormData !== "undefined" && body instanceof FormData;
		const h = headers(undefined, !isForm);
		return request<T>(path, { method: "PATCH", headers: h, body: bodyInit(body, h) }, reqOpts);
	}

	function del<T = void>(path: string, reqOpts?: RequestOptions) {
		return request<T>(path, { method: "DELETE" }, reqOpts);
	}

	async function download(path: string, fallbackName: string) {
		const url = base + path;
		const h: Record<string, string> = { [TRACE_HEADER]: newTraceId() };
		if (auth === "bearer") {
			const token = localStorage.getItem(tokenKey);
			if (token) h.Authorization = `Bearer ${token}`;
		}
		const res = await fetch(url, { credentials, headers: h });
		if (auth === "bearer") adoptRenewedToken(res.headers, tokenKey);
		if (res.status === 401) {
			onUnauthorized();
			throw new Error("unauthorized");
		}
		if (!res.ok)
			throw parseApiError(
				null,
				res.status,
				res.statusText,
				pickTraceId(res, null, h[TRACE_HEADER]),
			);
		const blob = await res.blob();
		const disp = res.headers.get("Content-Disposition") || "";
		const star = /filename\*=(?:UTF-8''|utf-8'')([^;]+)/i.exec(disp);
		const plain = /filename="?([^";]+)"?/.exec(disp);
		let name = fallbackName;
		if (star?.[1]) {
			try {
				name = decodeURIComponent(star[1].trim());
			} catch {
				name = star[1].trim() || fallbackName;
			}
		} else if (plain?.[1]) {
			try {
				name = decodeURIComponent(plain[1]);
			} catch {
				name = plain[1];
			}
		}
		const objUrl = URL.createObjectURL(blob);
		const a = document.createElement("a");
		a.href = objUrl;
		a.download = name;
		a.rel = "noopener";
		a.style.display = "none";
		document.body.appendChild(a);
		a.click();
		// Delay revoke so the browser can finish starting the download (PDF blobs otherwise blank the tab).
		window.setTimeout(() => {
			URL.revokeObjectURL(objUrl);
			a.remove();
		}, 1500);
	}

	const tokenApi =
		auth === "bearer"
			? {
					getToken: () => localStorage.getItem(tokenKey) || "",
					setToken: (t: string) => {
						const prev = localStorage.getItem(tokenKey);
						localStorage.setItem(tokenKey, t);
						noteSessionToken(prev, t);
					},
					clearToken: () => {
						localStorage.removeItem(tokenKey);
						clearLoginWelcome();
					},
				}
			: {
					getToken: () => "",
					setToken: (_t: string) => {},
					clearToken: () => {},
				};

	return {
		api,
		get,
		post,
		put,
		patch,
		delete: del,
		download,
		...tokenApi,
	};
}

/** Default session JWT client for all KK console products. */
export const sessionClient = createApiClient({
	auth: "bearer",
	redirectOn401: true,
});

export const { api, setToken, getToken, clearToken, download } = sessionClient;
