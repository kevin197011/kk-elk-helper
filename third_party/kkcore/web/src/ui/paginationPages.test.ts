// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { describe, expect, it } from "vitest";
import { paginationPages } from "./TablePagination";

describe("paginationPages", () => {
	it("lists all when few pages", () => {
		expect(paginationPages(2, 5)).toEqual([1, 2, 3, 4, 5]);
	});
	it("ellipses around current", () => {
		expect(paginationPages(5, 10)).toEqual([1, "…", 4, 5, 6, "…", 10]);
	});
});
