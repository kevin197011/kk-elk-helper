// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { UserMenu as CoreUserMenu, postChangePassword } from "@kkcore/web";
import { api } from "../lib/api";
import type { User, SSOAdminProvider, SSOProviderPublic } from "../lib/types";
import { unwrapData } from "../lib/util";

async function fetchSsoIssuer(): Promise<string | undefined> {
	try {
		const publicRes = await api<{
			items?: SSOProviderPublic[];
			data?: SSOProviderPublic[];
		}>("/auth/sso/providers");
		const pubs = (publicRes.items ?? publicRes.data ?? []).filter(
			(p) => p.type === "oidc",
		);
		if (pubs.length) {
			const primary = [...pubs].sort((a, b) => a.id - b.id)[0];
			return primary.name || "KKSSO";
		}
	} catch {
		/* ignore */
	}
	try {
		const admin = await api("/sso/providers");
		const list = unwrapData<SSOAdminProvider[]>(admin) ?? [];
		const primary = list.length
			? [...list].sort((a, b) => a.id - b.id)[0]
			: null;
		return primary?.config?.issuer || primary?.name;
	} catch {
		return undefined;
	}
}

export function UserMenu({
	user,
	onLogout,
}: {
	user: User;
	onLogout: () => void;
}) {
	return (
		<CoreUserMenu
			user={user}
			onLogout={onLogout}
			onChangePassword={(current, next) =>
				postChangePassword(api, current, next)
			}
			fetchSsoIssuer={fetchSsoIssuer}
		/>
	);
}
