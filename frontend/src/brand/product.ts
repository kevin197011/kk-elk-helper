// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { i18nT } from "@kkcore/web";
export const PRODUCT_NAME = "KKELK";

/** Call at render / locale change — do not cache module-load strings. */
export function productSubtitle(): string {
	return i18nT("u.2513248aed");
}

/** Call at render / locale change — do not cache module-load strings. */
export function browserTitle(): string {
	return i18nT("u.d12ef7d7ae");
}
export function brandTagline(): string {
	return i18nT("u.b229ed4bb7");
}
