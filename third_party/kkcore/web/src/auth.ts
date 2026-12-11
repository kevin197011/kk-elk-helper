// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

/** OIDC login entry (RP must expose GET /api/v1/auth/login). */
export function oidcLogin(path = "/api/v1/auth/login") {
	window.location.href = path;
}

/** Thin JSON poster used by UserMenu helpers (product `api()`). */
export type AuthJsonApi = (path: string, init?: RequestInit) => Promise<unknown>;

/** POST /auth/change-password with the platform body keys. */
export async function postChangePassword(
	api: AuthJsonApi,
	currentPassword: string,
	newPassword: string,
): Promise<void> {
	await api("/auth/change-password", {
		method: "POST",
		body: JSON.stringify({
			current_password: currentPassword,
			new_password: newPassword,
		}),
	});
}

/** GET /auth/config → oidc_issuer for SsoPasswordHintModal. */
export async function fetchSsoIssuerFromConfig(api: AuthJsonApi): Promise<string | undefined> {
	const c = (await api("/auth/config")) as { oidc_issuer?: string };
	return c.oidc_issuer;
}

/** Spread onto `<UserMenu>`: `{...userMenuAuth(api)}`. */
export function userMenuAuth(api: AuthJsonApi) {
	return {
		onChangePassword: (current: string, next: string) => postChangePassword(api, current, next),
		fetchSsoIssuer: () => fetchSsoIssuerFromConfig(api),
	};
}
