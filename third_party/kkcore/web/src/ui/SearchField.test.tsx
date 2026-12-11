// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { describe, expect, it } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import { SearchField } from "./SearchField";

describe("SearchField", () => {
	it("forwards aria-label", () => {
		const html = renderToStaticMarkup(
			<SearchField value="" onChange={() => {}} aria-label="Search apps" placeholder="q" />,
		);
		expect(html).toContain('aria-label="Search apps"');
		expect(html).not.toContain("search-field-clear");
	});

	it("shows clear control when clearable and non-empty", () => {
		const html = renderToStaticMarkup(
			<SearchField
				value="kk"
				onChange={() => {}}
				aria-label="Search"
				clearable
				clearLabel="Clear search"
			/>,
		);
		expect(html).toContain("search-field has-clear");
		expect(html).toContain('aria-label="Clear search"');
		expect(html).toContain("search-field-clear");
	});
});
