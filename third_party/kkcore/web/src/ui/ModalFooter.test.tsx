// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { describe, expect, it } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import { ModalFooter } from "./ModalFooter";

describe("ModalFooter", () => {
	it("renders cancel and submit without leading", () => {
		const html = renderToStaticMarkup(
			<ModalFooter formId="demo-form" onCancel={() => {}} submitLabel="Save" />,
		);
		expect(html).toContain("modal-footer");
		expect(html).not.toContain("modal-footer-leading");
		expect(html).toContain("Save");
		expect(html).toContain('form="demo-form"');
	});

	it("renders leading slot before primary actions", () => {
		const html = renderToStaticMarkup(
			<ModalFooter
				formId="demo-form"
				onCancel={() => {}}
				submitLabel="Save"
				leading={<button type="button">Test</button>}
			/>,
		);
		expect(html).toContain("modal-footer-leading");
		expect(html).toContain(">Test</button>");
		const leadingAt = html.indexOf("modal-footer-leading");
		const saveAt = html.indexOf("Save");
		expect(leadingAt).toBeGreaterThan(-1);
		expect(saveAt).toBeGreaterThan(leadingAt);
	});

	it("omits submit when submitLabel is absent", () => {
		const html = renderToStaticMarkup(
			<ModalFooter
				onCancel={() => {}}
				cancelLabel="Close"
				leading={<button type="button">Test</button>}
			/>,
		);
		expect(html).toContain("Close");
		expect(html).toContain(">Test</button>");
		expect(html).not.toContain('type="submit"');
	});

	it("uses type=button when onSubmit without formId", () => {
		const html = renderToStaticMarkup(
			<ModalFooter
				onCancel={() => {}}
				cancelLabel="Close"
				submitLabel="Edit"
				onSubmit={() => {}}
			/>,
		);
		expect(html).toContain("Edit");
		expect(html).toContain('type="button"');
		expect(html).not.toContain('type="submit"');
	});

	it("applies cancelVariant for single-action dismiss", () => {
		const html = renderToStaticMarkup(
			<ModalFooter onCancel={() => {}} cancelLabel="Got it" cancelVariant="ghost" />,
		);
		expect(html).toContain("Got it");
		expect(html).toContain("btn-ghost");
		expect(html).not.toContain('type="submit"');
	});
});
