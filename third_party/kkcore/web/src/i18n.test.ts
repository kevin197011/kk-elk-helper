// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { describe, expect, it, beforeEach, vi } from "vitest";
import { loginErrorMessage } from "./api";
import {
	getLocalePreference,
	registerMessages,
	resolveLocale,
	setLocalePreference,
	subscribeLocale,
	t,
	toggleLocale,
} from "./i18n";
import { bootstrapI18n } from "./i18n-bootstrap";

beforeEach(() => {
	setLocalePreference(null);
	bootstrapI18n();
});

describe("i18n", () => {
	it("defaults to zh without preference when browser not en", () => {
		setLocalePreference("zh");
		expect(resolveLocale()).toBe("zh");
		expect(t("menu.logout")).toBe("退出登录");
	});

	it("translates en", () => {
		setLocalePreference("en");
		expect(t("menu.logout")).toBe("Sign out");
		expect(t("auth.minLength", { n: 6 })).toBe("At least 6 characters");
	});

	it("registers product messages", () => {
		registerMessages("en", { "product.hello": "Hello" });
		registerMessages("zh", { "product.hello": "你好" });
		setLocalePreference("en");
		expect(t("product.hello")).toBe("Hello");
	});

	it("ApiTokensPage / TokenExpiryFields defaults flip with locale (FR-CORE-WEB-34/25)", () => {
		setLocalePreference("zh");
		expect(t("hint.tokenReusable")).toContain("CI");
		expect(t("token.neverExpires")).toBe("永不过期");
		expect(t("token.daysN", { p0: 90 })).toBe("90 天");
		expect(t("tpl.deleteToken", { p0: "ci" })).toContain("ci");
		setLocalePreference("en");
		expect(t("token.neverExpires")).toBe("Never expires");
		expect(t("token.daysN", { p0: 90 })).toBe("90 days");
		expect(t("action.createToken")).toBe("Create token");
		expect(t("field.expiry")).toBe("Validity");
	});

	it("shared chrome defaults flip with locale (CodeBlock/MultiSelect/footer)", () => {
		setLocalePreference("zh");
		expect(t("tpl.expandAllLines", { p0: 12 })).toBe("展开全部（12 行）");
		expect(t("footer.opsDriven")).toBe("系统运维驱动");
		expect(t("multi.noneSelected")).toBe("未选择");
		setLocalePreference("en");
		expect(t("tpl.expandAllLines", { p0: 12 })).toBe("Expand all (12 lines)");
		expect(t("footer.opsDriven")).toBe("Powered by ops");
		expect(t("file.dropHint")).toMatch(/drop/i);
		expect(t("action.more")).toBe("More");
		expect(t("select.noMatch")).toBe("No matches");
	});

	it("timezone zone labels and docs toc flip with locale", () => {
		setLocalePreference("zh");
		expect(t("tz.zone.hongKong")).toContain("香港");
		expect(t("docs.toc")).toBe("目录");
		expect(t("common.loadingShort")).toBe("加载中");
		setLocalePreference("en");
		expect(t("tz.zone.hongKong")).toContain("Hong Kong");
		expect(t("docs.toc")).toBe("Contents");
		expect(t("common.loadingShort")).toBe("Loading");
	});

	it("login and API error defaults flip with locale", () => {
		setLocalePreference("zh");
		expect(t("auth.invalidCredentials")).toBe("用户名或密码错误");
		expect(loginErrorMessage("invalid credentials")).toBe("用户名或密码错误");
		expect(t("error.requestFailed")).toBe("请求失败");
		expect(t("error.traceId", { id: "abc" })).toBe("追踪 ID：abc");
		setLocalePreference("en");
		expect(t("auth.invalidCredentials")).toBe("Invalid username or password");
		expect(loginErrorMessage("unauthorized")).toBe("Invalid username or password");
		expect(t("error.requestFailed")).toBe("Request failed");
		expect(t("error.traceId", { id: "abc" })).toBe("Trace ID: abc");
	});

	it("en catalog has no stray CJK except locale.zh label", async () => {
		const { enCore } = await import("./locales/en");
		const cjk = /[\u4e00-\u9fff]/;
		const bad = Object.entries(enCore).filter(([k, v]) => k !== "locale.zh" && cjk.test(v));
		expect(bad).toEqual([]);
		setLocalePreference("en");
		expect(t("u.9346676ab7")).toMatch(/station number/i);
		expect(t("u.9346676ab7")).not.toMatch(cjk);
	});

	it("stores preference", () => {
		setLocalePreference("en");
		expect(getLocalePreference()).toBe("en");
		setLocalePreference(null);
		expect(getLocalePreference()).toBeNull();
	});
});

describe("toggleLocale", () => {
	it("flips preference and notifies without reloading", () => {
		const reload = vi.fn();
		vi.stubGlobal("window", { location: { reload } });
		const seen: string[] = [];
		const off = subscribeLocale((l) => seen.push(l));
		setLocalePreference("zh");
		toggleLocale();
		toggleLocale();
		off();
		vi.unstubAllGlobals();
		expect(seen).toEqual(["zh", "en", "zh"]);
		expect(getLocalePreference()).toBe("zh");
		expect(reload).not.toHaveBeenCalled();
	});
});
