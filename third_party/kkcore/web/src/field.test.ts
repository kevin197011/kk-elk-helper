// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { describe, expect, it } from "vitest";
import { fieldError, fieldErrors } from "./field";
import type { ApiError } from "./types";

function apiErr(fields: { field: string; reason: string }[]): ApiError {
	const e = new Error("bad") as ApiError;
	e.data = { field_errors: fields };
	return e;
}

describe("fieldErrors", () => {
	it("maps first reason per field", () => {
		const err = apiErr([
			{ field: "username", reason: "required" },
			{ field: "username", reason: "dup" },
			{ field: "password", reason: "min 6" },
		]);
		expect(fieldErrors(err)).toEqual({ username: "required", password: "min 6" });
		expect(fieldError(err, "username")).toBe("required");
		expect(fieldError(err, "missing")).toBe("");
	});
	it("empty on junk", () => {
		expect(fieldErrors(null)).toEqual({});
		expect(fieldErrors({ message: "x" })).toEqual({});
	});
	it("accepts raw field_errors body", () => {
		expect(fieldError({ field_errors: [{ field: "title", reason: "必填" }] }, "title")).toBe(
			"必填",
		);
	});
	it("accepts already-mapped fieldErrors", () => {
		const err = new Error("bad") as ApiError;
		err.fieldErrors = { title: "太长" };
		expect(fieldError(err, "title")).toBe("太长");
	});
});
