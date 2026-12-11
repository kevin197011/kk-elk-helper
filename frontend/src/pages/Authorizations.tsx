// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import {
	RoleAuthorizations,
	useFeedback,
	type RoleAuthorizationsApi,
} from "@kkcore/web";
import { api } from "../lib/api";

const authzApi: RoleAuthorizationsApi = {
	listRoles: () => api("/roles"),
	listCatalog: () => api("/permissions"),
	getPermissions: (id) => api(`/roles/${id}/permissions`),
	putPermissions: (id, permissions) =>
		api(`/roles/${id}/permissions`, {
			method: "PUT",
			body: JSON.stringify({ permissions }),
		}),
};

export function Authorizations() {
	const { toast } = useFeedback();
	return <RoleAuthorizations api={authzApi} onToast={toast} />;
}
