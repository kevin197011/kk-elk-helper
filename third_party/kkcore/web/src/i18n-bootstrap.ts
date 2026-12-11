// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { applyDocumentLang, registerMessages, resolveLocale } from "./i18n";
import { enCore } from "./locales/en";
import { zhCore } from "./locales/zh";

let booted = false;

/** Idempotent: register core catalogs and set <html lang>. Call from app entry or import side-effect. */
export function bootstrapI18n(): void {
	if (booted) return;
	booted = true;
	registerMessages("zh", zhCore);
	registerMessages("en", enCore);
	applyDocumentLang(resolveLocale());
}

bootstrapI18n();
