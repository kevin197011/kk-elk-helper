// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { describe, expect, it } from "vitest";
import { overlayGestureCloses } from "./overlay";

describe("overlayGestureCloses", () => {
	it("both on overlay", () => {
		expect(overlayGestureCloses(true, true)).toBe(true);
	});
	it("mousedown on dialog then mouseup on overlay", () => {
		expect(overlayGestureCloses(false, true)).toBe(false);
	});
	it("mousedown on overlay then mouseup on dialog", () => {
		expect(overlayGestureCloses(true, false)).toBe(false);
	});
});
