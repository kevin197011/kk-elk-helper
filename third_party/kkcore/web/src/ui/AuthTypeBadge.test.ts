// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { createElement } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import { AuthTypeBadge } from "./AuthTypeBadge";

describe("AuthTypeBadge", () => {
	it("renders SSO for oidc", () => {
		const html = renderToStaticMarkup(createElement(AuthTypeBadge, { authType: "oidc" }));
		expect(html).toContain("SSO");
		expect(html).toContain("badge-info");
	});

	it("renders local for missing or local", () => {
		expect(renderToStaticMarkup(createElement(AuthTypeBadge, {}))).toContain("badge-default");
		expect(renderToStaticMarkup(createElement(AuthTypeBadge, { authType: "local" }))).toContain(
			"badge-default",
		);
	});
});
