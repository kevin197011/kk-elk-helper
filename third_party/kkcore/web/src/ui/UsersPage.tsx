// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { type ReactNode, type SubmitEvent, useCallback, useEffect, useState } from "react";
import { useFeedback } from "../feedback";
import { t } from "../i18n";
import { usePagination } from "../pagination";
import { formatApiError } from "../trace";
import { AuthTypeBadge } from "./AuthTypeBadge";
import { Badge } from "./Badge";
import { Button } from "./Button";
import { Checkbox } from "./Toggle";
import { EmptyState } from "./EmptyState";
import { Input, Select } from "./Input";
import { Modal } from "./Modal";
import { ModalFooter } from "./ModalFooter";
import { PageHeader } from "./PageHeader";
import { SkeletonTable } from "./Skeleton";
import { TablePagination } from "./TablePagination";

export type ConsoleUserRow = {
	id: string;
	username: string;
	email?: string;
	role: string;
	auth_type?: string;
	disabled?: boolean;
	mfa_enabled?: boolean;
	display_name?: string;
};

export type UsersRoleOption = { code: string; name: string };

export type UsersExtraColumn = {
	header: string;
	render: (row: ConsoleUserRow) => ReactNode;
};

export type UsersPageProps = {
	load: () => Promise<ConsoleUserRow[]>;
	create: (body: Record<string, unknown>) => Promise<void>;
	update: (id: string, body: Record<string, unknown>) => Promise<void>;
	remove?: (id: string, username: string) => Promise<void>;
	/** Initial / fallback ladder. Overridden when loadRoles succeeds. */
	roleOptions?: UsersRoleOption[];
	loadRoles?: () => Promise<UsersRoleOption[]>;
	buildCreateBody?: (form: HTMLFormElement) => Record<string, unknown>;
	buildUpdateBody?: (form: HTMLFormElement, user: ConsoleUserRow) => Record<string, unknown>;
	createForm?: ReactNode | (() => ReactNode);
	editForm?: (user: ConsoleUserRow) => ReactNode;
	extraColumns?: UsersExtraColumn[];
	/** Extra PageHeader actions (left of the create button). */
	headerActions?: ReactNode;
	/** When set, hide edit for rows that return false. */
	canEdit?: (row: ConsoleUserRow) => boolean;
	/** When set, hide delete for rows that return false. */
	canRemove?: (row: ConsoleUserRow) => boolean;
	paginationKey?: string;
	title?: string;
	subtitle?: string;
	emptyDescription?: string;
};

function defaultRoles(): UsersRoleOption[] {
	return [
		{ code: "viewer", name: t("role.viewer") },
		{ code: "operator", name: t("role.operator") },
		{ code: "admin", name: t("role.admin") },
	];
}

function roleLabel(role: string, opts: UsersRoleOption[]) {
	const hit = opts.find((o) => o.code === role);
	if (hit) return hit.name;
	if (role === "admin") return t("role.admin");
	if (role === "operator") return t("role.operator");
	if (role === "viewer") return t("role.viewer");
	return role;
}

function defaultCreateBody(form: HTMLFormElement): Record<string, unknown> {
	const fd = new FormData(form);
	return {
		username: fd.get("username"),
		email: fd.get("email") || "",
		password: fd.get("password"),
		role: fd.get("role") || "viewer",
	};
}

function defaultUpdateBody(form: HTMLFormElement, user: ConsoleUserRow): Record<string, unknown> {
	const fd = new FormData(form);
	const body: Record<string, unknown> = {
		email: fd.get("email") || "",
		disabled: fd.get("disabled") === "on",
	};
	const role = fd.get("role");
	if (role) body.role = role;
	const password = String(fd.get("password") || "");
	if (user.auth_type !== "oidc" && password.length >= 6) body.password = password;
	if (fd.get("reset_mfa") === "on") body.reset_mfa = true;
	return body;
}

export function UsersPage({
	load,
	create,
	update,
	remove,
	roleOptions: roleOptionsProp,
	loadRoles,
	buildCreateBody = defaultCreateBody,
	buildUpdateBody = defaultUpdateBody,
	createForm,
	editForm,
	extraColumns = [],
	headerActions,
	canEdit,
	canRemove,
	paginationKey = "users",
	title,
	subtitle,
	emptyDescription,
}: UsersPageProps) {
	const { toast, confirm } = useFeedback();
	const [items, setItems] = useState<ConsoleUserRow[]>([]);
	const [loading, setLoading] = useState(true);
	const [createOpen, setCreateOpen] = useState(false);
	const [editUser, setEditUser] = useState<ConsoleUserRow | null>(null);
	const [busy, setBusy] = useState(false);
	const [roles, setRoles] = useState<UsersRoleOption[]>(() => roleOptionsProp ?? defaultRoles());
	const pageTitle = title ?? t("page.users");
	const emptyHint = emptyDescription ?? t("empty.usersHint");

	const pagination = usePagination(items, paginationKey);
	const createFormId = "kkcore-create-user-form";
	const editFormId = "kkcore-edit-user-form";

	const reload = useCallback(() => {
		setLoading(true);
		load()
			.then(setItems)
			.catch((err) =>
				toast({
					kind: "err",
					title: t("toast.loadFailed"),
					message: formatApiError(err),
				}),
			)
			.finally(() => setLoading(false));
	}, [load, toast]);

	useEffect(() => {
		reload();
	}, [reload]);

	useEffect(() => {
		if (roleOptionsProp?.length) setRoles(roleOptionsProp);
	}, [roleOptionsProp]);

	useEffect(() => {
		if (!loadRoles) return;
		void loadRoles()
			.then((opts) => {
				if (opts?.length) setRoles(opts);
			})
			.catch(() => {
				/* keep defaults */
			});
	}, [loadRoles]);

	async function handleCreate(e: SubmitEvent<HTMLFormElement>) {
		e.preventDefault();
		setBusy(true);
		try {
			await create(buildCreateBody(e.currentTarget));
			setCreateOpen(false);
			toast({ kind: "ok", message: t("toast.userCreated") });
			reload();
		} catch (err) {
			toast({
				kind: "err",
				title: t("toast.createFailed"),
				message: formatApiError(err),
			});
		} finally {
			setBusy(false);
		}
	}

	async function handleEdit(e: SubmitEvent<HTMLFormElement>) {
		e.preventDefault();
		if (!editUser) return;
		const form = e.currentTarget;
		const body = buildUpdateBody(form, editUser);
		if (body.reset_mfa) {
			const ok = await confirm({
				title: t("u.9415aa2fc2"),
				message: t("tpl.a30e53b3c6", { p0: editUser.username }),
				confirmLabel: t("u.ec7ae06b09"),
				danger: true,
			});
			if (!ok) return;
		}
		setBusy(true);
		try {
			await update(editUser.id, body);
			setEditUser(null);
			toast({ kind: "ok", message: t("toast.userUpdated") });
			reload();
		} catch (err) {
			toast({
				kind: "err",
				title: t("toast.updateFailed"),
				message: formatApiError(err),
			});
		} finally {
			setBusy(false);
		}
	}

	async function handleDelete(row: ConsoleUserRow) {
		if (!remove) return;
		const ok = await confirm({
			title: t("action.deleteUser"),
			message: t("tpl.856cfca259", { p0: row.username }),
			danger: true,
			confirmLabel: t("action.delete"),
		});

		if (!ok) return;
		try {
			await remove(row.id, row.username);
			toast({ kind: "ok", message: t("toast.deleted") });
			reload();
		} catch (err) {
			toast({
				kind: "err",
				title: t("toast.deleteFailed"),
				message: formatApiError(err),
			});
		}
	}

	const defaultCreateFields = (
		<>
			<Input name="username" label={t("field.username")} required autoFocus autoComplete="off" />
			<Input name="email" label={t("field.email")} type="email" autoComplete="off" />
			<Input
				name="password"
				label={t("field.password")}
				type="password"
				required
				minLength={6}
				autoComplete="new-password"
			/>
			<Select name="role" label={t("field.role")} defaultValue="viewer">
				{roles.map((o) => (
					<option key={o.code} value={o.code}>
						{o.name}
					</option>
				))}
			</Select>
		</>
	);

	function defaultEditFields(user: ConsoleUserRow) {
		return (
			<>
				<Input
					name="email"
					label={t("field.email")}
					type="email"
					defaultValue={user.email ?? ""}
					autoComplete="off"
				/>
				<Select name="role" label={t("field.role")} defaultValue={user.role}>
					{roles.map((o) => (
						<option key={o.code} value={o.code}>
							{o.name}
						</option>
					))}
				</Select>
				{user.auth_type === "oidc" ? (
					<p className="field-hint">{t("u.0133a7d8f3")}</p>
				) : (
					<Input
						name="password"
						label={t("field.newPasswordOptional")}
						type="password"
						minLength={6}
						autoComplete="new-password"
						placeholder={t("toast.leaveBlank2")}
					/>
				)}
				{user.mfa_enabled ? <Checkbox name="reset_mfa" label={t("u.4f1c8a7630")} /> : null}
				<Checkbox
					name="disabled"
					label={t("action.disableUser")}
					defaultChecked={!!user.disabled}
				/>
			</>
		);
	}

	const createFields =
		typeof createForm === "function" ? createForm() : (createForm ?? defaultCreateFields);

	return (
		<div className="page-stack">
			<PageHeader
				title={pageTitle}
				subtitle={subtitle}
				actions={
					<>
						{headerActions}
						<Button onClick={() => setCreateOpen(true)}>{t("action.newUser")}</Button>
					</>
				}
			/>

			{loading ? (
				<SkeletonTable rows={4} cols={6} label={pageTitle} />
			) : items.length === 0 ? (
				<EmptyState title={t("empty.users")} description={emptyHint} />
			) : (
				<>
					<table className="data-table">
						<thead>
							<tr>
								<th>{t("nav.usersShort")}</th>
								<th>{t("field.email")}</th>
								<th>{t("field.role")}</th>
								<th>{t("field.type")}</th>
								<th>{t("field.status")}</th>
								{extraColumns.map((col) => (
									<th key={col.header}>{col.header}</th>
								))}
								<th />
							</tr>
						</thead>
						<tbody>
							{pagination.pageItems.map((u) => (
								<tr key={u.id}>
									<td>
										{u.username}
										{u.mfa_enabled ? (
											<>
												{" "}
												<Badge tone="info">{t("u.0303961f9f")}</Badge>
											</>
										) : null}
									</td>
									<td>{u.email || "—"}</td>
									<td>
										<Badge tone={u.role === "admin" ? "info" : "default"}>
											{roleLabel(u.role, roles)}
										</Badge>
									</td>
									<td>
										<AuthTypeBadge authType={u.auth_type} />
									</td>
									<td>
										<Badge tone={u.disabled ? "danger" : "ok"}>
											{u.disabled ? t("action.disable") : t("action.enable")}
										</Badge>
									</td>
									{extraColumns.map((col) => (
										<td key={col.header}>{col.render(u)}</td>
									))}
									<td className="table-actions">
										{!canEdit || canEdit(u) ? (
											<Button variant="secondary" className="btn-sm" onClick={() => setEditUser(u)}>
												{t("action.edit")}
											</Button>
										) : null}
										{remove && (!canRemove || canRemove(u)) ? (
											<Button
												variant="danger"
												className="btn-sm"
												onClick={() => void handleDelete(u)}
											>
												{t("action.delete")}
											</Button>
										) : null}
									</td>
								</tr>
							))}
						</tbody>
					</table>
					<TablePagination
						page={pagination.page}
						pageSize={pagination.pageSize}
						total={pagination.total}
						totalPages={pagination.totalPages}
						pageSizes={pagination.pageSizes}
						show={pagination.showPagination}
						onPageChange={pagination.setPage}
						onPageSizeChange={pagination.setPageSize}
					/>
				</>
			)}

			<Modal
				open={createOpen}
				title={t("action.newUser")}
				onClose={() => !busy && setCreateOpen(false)}
				size="md"
				footer={
					<ModalFooter
						formId={createFormId}
						onCancel={() => setCreateOpen(false)}
						submitLabel={t("action.createVerb")}
						loading={busy}
					/>
				}
			>
				<form id={createFormId} className="form-stack" onSubmit={handleCreate}>
					{createFields}
				</form>
			</Modal>

			{editUser ? (
				<Modal
					open
					title={t("action.editUser")}
					subtitle={editUser.username}
					onClose={() => !busy && setEditUser(null)}
					size="md"
					footer={
						<ModalFooter
							formId={editFormId}
							onCancel={() => setEditUser(null)}
							submitLabel={t("action.save")}
							loading={busy}
						/>
					}
				>
					<form id={editFormId} className="form-stack" onSubmit={handleEdit}>
						{editForm ? editForm(editUser) : defaultEditFields(editUser)}
					</form>
				</Modal>
			) : null}
		</div>
	);
}
