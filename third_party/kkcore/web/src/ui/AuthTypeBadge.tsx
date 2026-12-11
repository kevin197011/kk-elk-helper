// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { i18nT } from "../i18n";
import { Badge } from "./Badge";

/** Local vs SSO (OIDC) badge for user lists — keep every product on this component. */
export function AuthTypeBadge({ authType }: { authType?: string | null }) {
	const oidc = authType === "oidc";
	return <Badge tone={oidc ? "info" : "default"}>{oidc ? "SSO" : i18nT("auth.local")}</Badge>;
}
