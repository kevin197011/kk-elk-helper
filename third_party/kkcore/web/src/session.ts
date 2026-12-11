// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { useEffect, useLayoutEffect, useRef, useState } from "react";
import { useLocation } from "react-router-dom";

/** Unified UI session JWT localStorage key. */
export const SESSION_TOKEN_KEY = "kk_session_token";

/** Response header carrying a renewed session JWT (sliding idle window). */
export const SESSION_RENEW_HEADER = "X-Session-Token";

/**
 * Store a renewed session JWT silently: no `noteSessionToken`, so no welcome toast.
 * Ignores anything that is not JWT-shaped.
 */
export function adoptRenewedToken(headers: Headers, tokenKey = SESSION_TOKEN_KEY) {
	const next = headers.get(SESSION_RENEW_HEADER)?.trim();
	if (next && next.startsWith("eyJ") && next.split(".").length === 3) {
		localStorage.setItem(tokenKey, next);
	}
}

/** Migrate legacy per-product token keys. */
export function migrateLegacyTokenKeys() {
	for (const key of ["kkcert_token", "kk_bearer_token", "token"]) {
		const legacy = localStorage.getItem(key);
		if (legacy && !localStorage.getItem(SESSION_TOKEN_KEY)) {
			localStorage.setItem(SESSION_TOKEN_KEY, legacy);
		}
	}
}

/** Read `?token=` from OIDC callback URL into storage. */
export function applyLoginTokenFromURL(
	params: URLSearchParams,
	setToken: (t: string) => void,
): boolean {
	const token = params.get("token");
	if (!token) return false;
	setToken(token);
	return true;
}

/** Bootstrap session once; do not refetch on in-app navigation. */
export function useSession<T>(fetchMe: () => Promise<T>, loginPath = "/login") {
	const [user, setUser] = useState<T | null>(null);
	const [booting, setBooting] = useState(true);
	const sessionReady = useRef(false);
	const loc = useLocation();

	useLayoutEffect(() => {
		if (loc.pathname !== loginPath && !sessionReady.current) {
			setBooting(true);
		}
	}, [loc.pathname, loginPath]);

	useEffect(() => {
		if (loc.pathname === loginPath) {
			setBooting(false);
			return;
		}
		if (sessionReady.current) {
			setBooting(false);
			return;
		}
		let alive = true;
		setBooting(true);
		fetchMe()
			.then((u) => {
				if (!alive) return;
				setUser(u);
				sessionReady.current = true;
			})
			.catch(() => {
				if (!alive) return;
				setUser(null);
			})
			.finally(() => {
				if (alive) setBooting(false);
			});
		return () => {
			alive = false;
		};
	}, [loc.pathname, loginPath, fetchMe]);

	function clearSession() {
		setUser(null);
		sessionReady.current = false;
	}

	return { user, setUser, booting, clearSession };
}
