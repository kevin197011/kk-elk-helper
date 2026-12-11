// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { SubmitEvent, useCallback, useEffect, useMemo, useState } from "react";
import { Alert } from "./Alert";
import { Badge } from "./Badge";
import { Button } from "./Button";
import { EmptyState } from "./EmptyState";
import { PageHeader } from "./PageHeader";
import { Checkbox } from "./Toggle";
import { i18nT } from "../i18n";
import { useFeedback } from "../feedback";
import { formatApiError } from "../trace";

export type AuthzRole = {
	id: string;
	code: string;
	name: string;
	is_system?: boolean;
};

export type AuthzPermDef = {
	code: string;
	name: string;
	group: string;
};

export type RoleAuthorizationsApi = {
	listRoles: () => Promise<{ items: AuthzRole[] }>;
	listCatalog: () => Promise<{ items: AuthzPermDef[] }>;
	getPermissions: (roleId: string) => Promise<{ permissions: string[] }>;
	putPermissions: (roleId: string, permissions: string[]) => Promise<unknown>;
};

export type RoleAuthorizationsProps = {
	api: RoleAuthorizationsApi;
	/** Override toast; defaults to FeedbackProvider. */
	onToast?: (opts: { kind: "ok" | "err" | "info"; message: string }) => void;
};

function permChecked(selected: Set<string>, code: string, admin: boolean): boolean {
	return admin || selected.has("*") || selected.has(code);
}

/**
 * Shared role → permission editor (授权管理).
 * Products pass a thin REST/axios adapter via `api`.
 */
export function RoleAuthorizations({ api, onToast }: RoleAuthorizationsProps) {
	const fb = useFeedback();
	const toast = onToast ?? fb.toast;

	const [roles, setRoles] = useState<AuthzRole[]>([]);
	const [catalog, setCatalog] = useState<AuthzPermDef[]>([]);
	const [roleId, setRoleId] = useState("");
	const [selected, setSelected] = useState<Set<string>>(new Set());
	const [busy, setBusy] = useState(false);
	const [loading, setLoading] = useState(true);

	const loadMeta = useCallback(async () => {
		const [r, c] = await Promise.all([api.listRoles(), api.listCatalog()]);
		const items = r.items ?? [];
		setRoles(items);
		setCatalog(c.items ?? []);
		setRoleId((prev) => prev || items[0]?.id || "");
	}, [api]);

	const loadPerms = useCallback(
		async (id: string) => {
			if (!id) return;
			const d = await api.getPermissions(id);
			setSelected(new Set(d.permissions ?? []));
		},
		[api],
	);

	useEffect(() => {
		setLoading(true);
		void loadMeta()
			.catch((e: unknown) =>
				toast({ kind: "err", message: formatApiError(e) || i18nT("toast.loadFailed") }),
			)
			.finally(() => setLoading(false));
	}, [loadMeta, toast]);

	useEffect(() => {
		if (!roleId) return;
		void loadPerms(roleId).catch((e: unknown) =>
			toast({
				kind: "err",
				message: formatApiError(e) || i18nT("toast.permLoadFailed"),
			}),
		);
	}, [roleId, loadPerms, toast]);

	const groups = useMemo(() => {
		const m = new Map<string, AuthzPermDef[]>();
		for (const p of catalog) {
			const list = m.get(p.group) ?? [];
			list.push(p);
			m.set(p.group, list);
		}
		return [...m.entries()];
	}, [catalog]);

	const current = roles.find((r) => r.id === roleId);
	const isAdminRole = current?.code === "admin";
	const locked = isAdminRole || busy;

	const selectedCount = useMemo(() => {
		if (isAdminRole || selected.has("*")) return catalog.length;
		return catalog.filter((p) => selected.has(p.code)).length;
	}, [catalog, selected, isAdminRole]);

	async function onSave(e: SubmitEvent) {
		e.preventDefault();
		if (!roleId || isAdminRole) return;
		setBusy(true);
		try {
			await api.putPermissions(roleId, [...selected]);
			toast({ kind: "ok", message: i18nT("toast.authzSaved") });
			await loadPerms(roleId);
		} catch (ex: unknown) {
			toast({ kind: "err", message: formatApiError(ex) || i18nT("toast.saveFailed") });
		} finally {
			setBusy(false);
		}
	}

	function toggle(code: string, on: boolean) {
		if (isAdminRole) return;
		setSelected((prev) => {
			const next = new Set(prev);
			next.delete("*");
			if (on) next.add(code);
			else next.delete(code);
			return next;
		});
	}

	function setGroup(perms: AuthzPermDef[], on: boolean) {
		if (isAdminRole) return;
		setSelected((prev) => {
			const next = new Set(prev);
			next.delete("*");
			for (const p of perms) {
				if (on) next.add(p.code);
				else next.delete(p.code);
			}
			return next;
		});
	}

	function groupState(perms: AuthzPermDef[]): "all" | "some" | "none" {
		if (isAdminRole || selected.has("*")) return "all";
		const n = perms.filter((p) => selected.has(p.code)).length;
		if (n === 0) return "none";
		if (n === perms.length) return "all";
		return "some";
	}

	return (
		<div className="page authz-page fade-in">
			<PageHeader title={i18nT("page.authorizations")} subtitle={i18nT("authz.hint")} />

			{loading && roles.length === 0 ? (
				<p className="muted">{i18nT("common.loading")}</p>
			) : roles.length === 0 ? (
				<EmptyState title={i18nT("authz.emptyRoles")} description={i18nT("authz.emptyRolesHint")} />
			) : (
				<form id="authz-form" className="authz-shell" onSubmit={onSave}>
					<aside className="authz-roles" aria-label={i18nT("field.role")}>
						<div className="authz-roles-label">{i18nT("field.role")}</div>
						<ul className="authz-role-list">
							{roles.map((r) => {
								const active = r.id === roleId;
								return (
									<li key={r.id}>
										<button
											type="button"
											className={`authz-role-btn${active ? " is-active" : ""}`}
											aria-current={active ? "true" : undefined}
											onClick={() => setRoleId(r.id)}
											disabled={busy}
										>
											<span className="authz-role-name">{r.name}</span>
											<span className="authz-role-code">{r.code}</span>
										</button>
									</li>
								);
							})}
						</ul>
					</aside>

					<div className="authz-main">
						<div className="authz-toolbar">
							<div className="authz-toolbar-meta">
								<span className="authz-current-role">
									{current?.name}
									{current ? <span className="authz-current-code">{current.code}</span> : null}
								</span>
								{current?.is_system ? <Badge tone="info">{i18nT("roles.system")}</Badge> : null}
								<Badge tone={selectedCount > 0 ? "ok" : "default"}>
									{i18nT("tpl.authzSelected", { p0: selectedCount, p1: catalog.length })}
								</Badge>
							</div>
						</div>

						{isAdminRole ? <Alert tone="info">{i18nT("authz.adminLocked")}</Alert> : null}

						<div className="authz-groups">
							{groups.map(([group, perms]) => {
								const st = groupState(perms);
								const checkedIn = isAdminRole
									? perms.length
									: perms.filter((p) => permChecked(selected, p.code, false)).length;
								return (
									<section key={group} className="authz-group">
										<header className="authz-group-head">
											<div className="authz-group-title">
												<h3>{group}</h3>
												<span className="authz-group-count">
													{checkedIn}/{perms.length}
												</span>
											</div>
											<div className="authz-group-actions">
												<button
													type="button"
													className="authz-link-btn"
													disabled={locked || st === "all"}
													onClick={() => setGroup(perms, true)}
												>
													{i18nT("action.selectAll")}
												</button>
												<button
													type="button"
													className="authz-link-btn"
													disabled={locked || st === "none"}
													onClick={() => setGroup(perms, false)}
												>
													{i18nT("authz.clearGroup")}
												</button>
											</div>
										</header>
										<div className="authz-perm-grid">
											{perms.map((p) => {
												const on = permChecked(selected, p.code, isAdminRole);
												return (
													<div key={p.code} className={`authz-perm${on ? " is-on" : ""}`}>
														<Checkbox
															checked={on}
															disabled={locked}
															onChange={(e) => toggle(p.code, e.target.checked)}
															label={
																<span className="authz-perm-text">
																	<span className="authz-perm-name">{p.name}</span>
																	<code className="authz-perm-code">{p.code}</code>
																</span>
															}
														/>
													</div>
												);
											})}
										</div>
									</section>
								);
							})}
						</div>

						<footer className="authz-footer">
							<Button
								type="button"
								variant="secondary"
								onClick={() => void loadPerms(roleId)}
								disabled={busy || !roleId}
							>
								{i18nT("action.reset")}
							</Button>
							<Button type="submit" disabled={busy || isAdminRole || !roleId}>
								{busy ? i18nT("action.processing") : i18nT("action.saveAuthz")}
							</Button>
						</footer>
					</div>
				</form>
			)}
		</div>
	);
}
