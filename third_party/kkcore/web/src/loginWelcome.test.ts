// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { beforeEach, describe, expect, it, vi } from "vitest";
import { setLocalePreference, t } from "./i18n";
import { bootstrapI18n } from "./i18n-bootstrap";
import { noteSessionToken, peekLoginWelcome, takeLoginWelcome, welcomeName } from "./loginWelcome";

const mem = new Map<string, string>();

beforeEach(() => {
	mem.clear();
	vi.stubGlobal("sessionStorage", {
		getItem: (key: string) => mem.get(key) ?? null,
		setItem: (key: string, value: string) => {
			mem.set(key, value);
		},
		removeItem: (key: string) => {
			mem.delete(key);
		},
	});
	bootstrapI18n();
});

describe("login welcome", () => {
	it("arms only when the session token string changes", () => {
		noteSessionToken(null, "");
		expect(peekLoginWelcome()).toBe(false);

		noteSessionToken(null, "jwt-a");
		expect(peekLoginWelcome()).toBe(true);

		expect(takeLoginWelcome()).toBe(true);
		expect(takeLoginWelcome()).toBe(false);

		noteSessionToken("jwt-a", "jwt-a");
		expect(peekLoginWelcome()).toBe(false);

		noteSessionToken("jwt-a", "jwt-b");
		expect(peekLoginWelcome()).toBe(true);
	});

	it("prefers name, then display name, then username", () => {
		expect(welcomeName({ name: " 阿凯 ", username: "kai" })).toBe("阿凯");
		expect(welcomeName({ display_name: "Kai", username: "kai" })).toBe("Kai");
		expect(welcomeName({ username: "kai" })).toBe("kai");
		expect(welcomeName(null)).toBe("");
		setLocalePreference("zh");
		expect(t("auth.welcome", { name: "阿凯" })).toBe("欢迎，阿凯！");
		setLocalePreference("en");
		expect(t("auth.welcome", { name: "Kai" })).toBe("Welcome, Kai!");
	});
});
