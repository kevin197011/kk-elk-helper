// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { afterEach, beforeEach, describe, expect, it } from "vitest";
import {
	KK_TIMEZONE,
	formatDate,
	formatDateTime,
	getDisplayTimeZonePreference,
	resolveDisplayTimeZone,
	setDisplayTimeZonePreference,
} from "./datetime";
import { setLocalePreference } from "./i18n";

beforeEach(() => {
	setLocalePreference("zh");
});

afterEach(() => {
	setDisplayTimeZonePreference(null);
	setLocalePreference(null);
});

describe("formatDateTime", () => {
	it("formats with explicit Hong Kong 24h", () => {
		expect(formatDateTime("2026-09-04T00:00:00.000Z", "Asia/Hong_Kong")).toBe(
			"2026/09/04 08:00:00",
		);
		expect(KK_TIMEZONE).toBe("Asia/Hong_Kong");
	});
	it("accepts IANA zone (Belgrade winter)", () => {
		expect(formatDateTime("2026-11-03T14:00:00.000Z", "Europe/Belgrade")).toBe(
			"2026/11/03 15:00:00",
		);
	});
	it("uses stored preference when no explicit zone", () => {
		setDisplayTimeZonePreference("Europe/Belgrade");
		expect(formatDateTime("2026-11-03T14:00:00.000Z")).toBe("2026/11/03 15:00:00");
	});
	it("empty is em dash", () => {
		expect(formatDateTime(null)).toBe("—");
		expect(formatDate("not-a-date", "UTC")).toBe("—");
	});
});

describe("formatDate", () => {
	it("date only", () => {
		expect(formatDate("2026-09-04T00:00:00.000Z", "Asia/Hong_Kong")).toBe("2026/09/04");
	});
});

describe("resolveDisplayTimeZone / preference", () => {
	it("prefers explicit IANA", () => {
		setDisplayTimeZonePreference("Asia/Manila");
		expect(resolveDisplayTimeZone("Europe/Belgrade")).toBe("Europe/Belgrade");
	});
	it("reads and clears preference", () => {
		setDisplayTimeZonePreference("Asia/Manila");
		expect(getDisplayTimeZonePreference()).toBe("Asia/Manila");
		setDisplayTimeZonePreference(null);
		expect(getDisplayTimeZonePreference()).toBeNull();
	});
});
