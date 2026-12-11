// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { DateTimeText, UsersPage, i18nT } from "@kkcore/web";
import { api } from "../lib/api";
import { errMsg, unwrapData } from "../lib/util";
import { type User } from "../lib/types";

type Row = User & {
	id: string;
	disabled?: boolean;
	last_login_at?: string | null;
};

export function Users({ currentUser }: { currentUser: User }) {
	return (
		<UsersPage
			paginationKey="kkelk-users"
			subtitle={i18nT("settings.localAccounts")}
			load={async () => {
				const res = await api<{ data: User[] }>("/users");
				return (unwrapData<User[]>(res) ?? []).map((u) => ({
					...u,
					id: String(u.id),
					disabled: !u.enabled,
				}));
			}}
			loadRoles={async () => {
				const d = await api<{ items: { code: string; name: string }[] }>(
					"/roles",
				);
				return (d.items ?? []).map((r) => ({ code: r.code, name: r.name }));
			}}
			create={async (body) => {
				await api("/users", {
					method: "POST",
					body: JSON.stringify({
						username: String(body.username ?? ""),
						password: String(body.password ?? ""),
						email: body.email ? String(body.email) : "",
						role: String(body.role ?? "viewer"),
					}),
				});
			}}
			update={async (id, body) => {
				const password = typeof body.password === "string" ? body.password : "";
				await api(`/users/${id}`, {
					method: "PUT",
					body: JSON.stringify({
						email: body.email,
						role: body.role,
						enabled: body.enabled,
					}),
				});
				if (password.length >= 6) {
					await api(`/users/${id}/reset-password`, {
						method: "POST",
						body: JSON.stringify({ password }),
					});
				}
			}}
			buildUpdateBody={(form, user) => {
				const fd = new FormData(form);
				const body: Record<string, unknown> = {
					email: fd.get("email") || "",
					enabled: fd.get("disabled") !== "on",
				};
				const role = fd.get("role");
				if (role) body.role = role;
				const password = String(fd.get("password") || "");
				if (user.auth_type !== "oidc" && password.length >= 6)
					body.password = password;
				return body;
			}}
			remove={async (id) => {
				if (id === String(currentUser.id)) {
					throw new Error(i18nT("u.ec88e80773"));
				}
				try {
					await api(`/users/${id}`, { method: "DELETE" });
				} catch (e: unknown) {
					throw new Error(errMsg(e, i18nT("toast.deleteFailed")));
				}
			}}
			canRemove={(row) => row.id !== String(currentUser.id)}
			extraColumns={[
				{
					header: i18nT("u.dafedf630d"),
					render: (row) => {
						const at = (row as Row).last_login_at;
						return at ? <DateTimeText value={at} /> : "—";
					},
				},
			]}
		/>
	);
}
