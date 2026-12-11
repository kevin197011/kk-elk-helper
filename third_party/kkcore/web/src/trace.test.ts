// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { beforeEach, describe, expect, it } from "vitest";
import { setLocalePreference } from "./i18n";
import { bootstrapI18n } from "./i18n-bootstrap";
import { formatApiError, pickTraceId } from "./trace";

beforeEach(() => {
	setLocalePreference("zh");
	bootstrapI18n();
});

describe("formatApiError", () => {
	it("puts Trace ID on a footer line (zh)", () => {
		expect(formatApiError({ message: "失败", traceId: "abc123" })).toBe("失败\n追踪 ID：abc123");
	});
	it("ignores errorCode in the footer", () => {
		expect(
			formatApiError({
				message: "用户名或密码错误",
				errorCode: "UNAUTHORIZED",
				traceId: "864c72a7781954f70723c0778510b07a",
			}),
		).toBe("用户名或密码错误\n追踪 ID：864c72a7781954f70723c0778510b07a");
	});
	it("rebuilds footer without duplicating prior meta lines", () => {
		expect(
			formatApiError({
				message: "失败\n追踪 ID：old\n编号：X",
				traceId: "new",
			}),
		).toBe("失败\n追踪 ID：new");
	});
	it("empty defaults to request failed", () => {
		expect(formatApiError(null)).toBe("请求失败");
	});
	it("flips footer with locale (FR-CORE-WEB-34)", () => {
		setLocalePreference("en");
		bootstrapI18n();
		expect(formatApiError({ message: "boom", traceId: "abc" })).toBe("boom\nTrace ID: abc");
		expect(formatApiError(null)).toBe("Request failed");
		expect(
			formatApiError({
				message: "boom\nTrace ID: old",
				traceId: "new",
			}),
		).toBe("boom\nTrace ID: new");
	});
});

describe("pickTraceId", () => {
	it("prefers response header", () => {
		const headers = {
			get(name: string) {
				return name.toLowerCase() === "x-trace-id" ? "hdr" : null;
			},
		};
		expect(pickTraceId({ headers }, { trace_id: "body" }, "sent")).toBe("hdr");
	});
});
