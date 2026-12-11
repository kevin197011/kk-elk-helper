// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { RolesPage, type RoleRow } from "@kkcore/web";
import { api } from "../lib/api";

export function Roles() {
	return (
		<RolesPage
			load={async () => {
				const d = await api<{ items: RoleRow[] }>("/roles");
				return d.items ?? [];
			}}
			create={async (body) => {
				await api("/roles", { method: "POST", body: JSON.stringify(body) });
			}}
			update={async (id, body) => {
				await api(`/roles/${id}`, {
					method: "PATCH",
					body: JSON.stringify(body),
				});
			}}
			remove={async (id) => {
				await api(`/roles/${id}`, { method: "DELETE" });
			}}
		/>
	);
}
