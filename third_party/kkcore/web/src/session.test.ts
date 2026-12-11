// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { beforeEach, describe, expect, it, vi } from "vitest";
import { peekLoginWelcome } from "./loginWelcome";
import { SESSION_TOKEN_KEY, adoptRenewedToken } from "./session";

const local = new Map<string, string>();
const jwt = "eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiJ1MSJ9.sig";

beforeEach(() => {
	local.clear();
	vi.stubGlobal("localStorage", {
		getItem: (k: string) => local.get(k) ?? null,
		setItem: (k: string, v: string) => void local.set(k, v),
		removeItem: (k: string) => void local.delete(k),
	});
	vi.stubGlobal("sessionStorage", {
		getItem: () => null,
		setItem: () => {},
		removeItem: () => {},
	});
});

describe("adoptRenewedToken", () => {
	it("stores a renewed JWT silently (no welcome toast)", () => {
		local.set(SESSION_TOKEN_KEY, "old");
		adoptRenewedToken(new Headers({ "X-Session-Token": jwt }));
		expect(local.get(SESSION_TOKEN_KEY)).toBe(jwt);
		expect(peekLoginWelcome()).toBe(false);
	});

	it("ignores missing or non-JWT values", () => {
		local.set(SESSION_TOKEN_KEY, "old");
		adoptRenewedToken(new Headers());
		adoptRenewedToken(new Headers({ "X-Session-Token": "kkdns_api_abc" }));
		expect(local.get(SESSION_TOKEN_KEY)).toBe("old");
	});
});
