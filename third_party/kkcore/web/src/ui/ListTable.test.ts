// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { createElement } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import { ListTable } from "./ListTable";

type Row = { id: string; name: string };

describe("ListTable", () => {
	it("shows skeleton while not loaded", () => {
		const html = renderToStaticMarkup(
			createElement(ListTable<Row>, {
				items: [],
				loaded: false,
				storageKey: "test-list",
				columns: [{ head: "Name", cell: (r) => r.name }],
				emptyTitle: "None",
			}),
		);
		expect(html).toContain("skeleton-table");
		expect(html).not.toContain("None");
	});

	it("shows EmptyState when loaded and empty", () => {
		const html = renderToStaticMarkup(
			createElement(ListTable<Row>, {
				items: [],
				loaded: true,
				storageKey: "test-list-empty",
				columns: [{ head: "Name", cell: (r) => r.name }],
				emptyTitle: "No rows",
				emptyHint: "Add one",
			}),
		);
		expect(html).toContain("empty-state");
		expect(html).toContain("No rows");
		expect(html).toContain("Add one");
		expect(html).not.toContain("data-table");
	});

	it("renders rows when loaded with items", () => {
		const html = renderToStaticMarkup(
			createElement(ListTable<Row>, {
				items: [{ id: "1", name: "alpha" }],
				loaded: true,
				storageKey: "test-list-rows",
				columns: [{ head: "Name", cell: (r) => r.name }],
				emptyTitle: "No rows",
			}),
		);
		expect(html).toContain("data-table");
		expect(html).toContain("alpha");
		expect(html).not.toContain("No rows");
	});

	it("applies rowClassName to each data row", () => {
		const html = renderToStaticMarkup(
			createElement(ListTable<Row>, {
				items: [{ id: "1", name: "alpha" }],
				loaded: true,
				storageKey: "test-list-row-class",
				columns: [{ head: "Name", cell: (r) => r.name }],
				emptyTitle: "No rows",
				rowClassName: () => "cert-row-warning",
			}),
		);
		expect(html).toContain('class="cert-row-warning"');
	});

	it("serverPagination renders the given page without client slicing", () => {
		const html = renderToStaticMarkup(
			createElement(ListTable<Row>, {
				items: [{ id: "9", name: "page-row" }],
				loaded: true,
				storageKey: "test-list-server",
				columns: [{ head: "Name", cell: (r) => r.name }],
				emptyTitle: "No rows",
				serverPagination: {
					total: 40,
					page: 2,
					pageSize: 10,
					pageSizes: [10, 20],
					totalPages: 4,
					showPagination: true,
					onPageChange: () => {},
					onPageSizeChange: () => {},
				},
			}),
		);
		expect(html).toContain("page-row");
		expect(html).toContain("data-table");
		expect(html).not.toContain("No rows");
	});

	it("serverPagination empty uses total === 0", () => {
		const html = renderToStaticMarkup(
			createElement(ListTable<Row>, {
				items: [],
				loaded: true,
				storageKey: "test-list-server-empty",
				columns: [{ head: "Name", cell: (r) => r.name }],
				emptyTitle: "Server empty",
				serverPagination: {
					total: 0,
					page: 1,
					pageSize: 20,
					pageSizes: [20],
					totalPages: 1,
					showPagination: false,
					onPageChange: () => {},
					onPageSizeChange: () => {},
				},
			}),
		);
		expect(html).toContain("empty-state");
		expect(html).toContain("Server empty");
	});

	it("hidePagination shows all items without a pager", () => {
		const html = renderToStaticMarkup(
			createElement(ListTable<Row>, {
				items: [
					{ id: "1", name: "a" },
					{ id: "2", name: "b" },
				],
				loaded: true,
				storageKey: "test-list-no-page",
				hidePagination: true,
				columns: [{ head: "Name", cell: (r) => r.name }],
				emptyTitle: "No rows",
			}),
		);
		expect(html).toContain("data-table");
		expect(html).toContain(">a<");
		expect(html).toContain(">b<");
		expect(html).not.toContain("table-pagination");
	});

	it("column head accepts a React node with explicit key", () => {
		const html = renderToStaticMarkup(
			createElement(ListTable<Row>, {
				items: [{ id: "1", name: "a" }],
				loaded: true,
				storageKey: "test-list-head-node",
				hidePagination: true,
				columns: [
					{
						key: "name",
						head: createElement("button", { type: "button", className: "th-sort" }, "Name ↑"),
						cell: (r) => r.name,
					},
				],
				emptyTitle: "No rows",
			}),
		);
		expect(html).toContain("th-sort");
		expect(html).toContain("Name ↑");
		expect(html).toContain(">a<");
	});

	it("selection renders leading checkboxes for selectable rows", () => {
		const html = renderToStaticMarkup(
			createElement(ListTable<Row>, {
				items: [
					{ id: "1", name: "a" },
					{ id: "2", name: "b" },
				],
				loaded: true,
				storageKey: "test-list-select",
				columns: [{ head: "Name", cell: (r) => r.name }],
				emptyTitle: "No rows",
				selection: {
					selectedKeys: ["1"],
					onChange: () => {},
					isRowSelectable: (r) => r.id === "1",
					selectAllLabel: "Select page",
					rowAriaLabel: (r) => `Pick ${r.name}`,
				},
			}),
		);
		expect(html).toContain("kk-checkbox");
		expect(html).toContain("Select page");
		expect(html).toContain("Pick a");
		expect(html).toContain('checked=""');
	});

	it("renderExpandedRow adds a colspan detail row", () => {
		const html = renderToStaticMarkup(
			createElement(ListTable<Row>, {
				items: [{ id: "1", name: "alpha" }],
				loaded: true,
				storageKey: "test-list-expand",
				hidePagination: true,
				columns: [{ key: "name", head: "Name", className: "col-name", cell: (r) => r.name }],
				emptyTitle: "No rows",
				wrapClassName: "jobs-table-wrap",
				expandedClassName: "jobs-row-expand",
				renderExpandedRow: (r) =>
					r.id === "1" ? createElement("div", { className: "panel" }, `detail-${r.name}`) : null,
			}),
		);
		expect(html).toContain("jobs-table-wrap");
		expect(html).toContain("jobs-row-expand");
		expect(html).toContain('colSpan="1"');
		expect(html).toContain("detail-alpha");
		expect(html).toContain("col-name");
	});
});
