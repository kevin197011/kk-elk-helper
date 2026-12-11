// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

const KEY = "kk_login_welcome";

export type WelcomeIdentity = {
	name?: string;
	display_name?: string;
	username?: string;
};

function storage(): Storage | null {
	try {
		if (typeof sessionStorage === "undefined") return null;
		return sessionStorage;
	} catch {
		return null;
	}
}

/** Remember that this tab just received a new session token. */
export function armLoginWelcome() {
	storage()?.setItem(KEY, "1");
}

export function clearLoginWelcome() {
	storage()?.removeItem(KEY);
}

export function peekLoginWelcome(): boolean {
	return storage()?.getItem(KEY) === "1";
}

export function takeLoginWelcome(): boolean {
	if (!peekLoginWelcome()) return false;
	clearLoginWelcome();
	return true;
}

/**
 * Arm only when the stored token string changes.
 * Refresh and hydrate write the same token and must stay quiet.
 */
export function noteSessionToken(prev: string | null, next: string) {
	if (next && next !== (prev || "")) armLoginWelcome();
}

/** Display name for the welcome toast. First non-empty wins. */
export function welcomeName(user: WelcomeIdentity | null | undefined): string {
	for (const value of [user?.name, user?.display_name, user?.username]) {
		const text = typeof value === "string" ? value.trim() : "";
		if (text) return text;
	}
	return "";
}
