// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { Navigate, useLocation } from "react-router-dom";

/** Bookmark redirect: `/admin/*` → `/*` for pure-console SPAs (kk-spa-routes). */
export function StripAdminPrefix() {
	const { pathname, search } = useLocation();
	const next = pathname.replace(/^\/admin/, "") || "/";
	return <Navigate to={`${next}${search}`} replace />;
}
