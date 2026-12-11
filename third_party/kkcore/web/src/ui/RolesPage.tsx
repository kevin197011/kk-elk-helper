// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { type ReactNode, type SubmitEvent, useCallback, useEffect, useState } from "react";
import { useFeedback } from "../feedback";
import { t } from "../i18n";
import { formatApiError } from "../trace";
import { Button } from "./Button";
import { EmptyState } from "./EmptyState";
import { Input } from "./Input";
import { Modal } from "./Modal";
import { ModalFooter } from "./ModalFooter";
import { PageHeader } from "./PageHeader";
import { SkeletonTable } from "./Skeleton";

export type RoleRow = {
	id: string;
	code: string;
	name: string;
	description?: string;
	is_system?: boolean;
};

export type RoleCreateBody = {
	code: string;
	name: string;
	description?: string;
};

export type RoleUpdateBody = {
	name: string;
	description?: string;
};

export type RolesExtraColumn = {
	header: string;
	render: (row: RoleRow) => ReactNode;
};

export type RolesPageProps = {
	load: () => Promise<RoleRow[]>;
	create: (body: RoleCreateBody) => Promise<void>;
	update: (id: string, body: RoleUpdateBody) => Promise<void>;
	remove: (id: string, code: string) => Promise<void>;
	/** Extra actions before edit/delete (e.g. permissions). */
	rowActions?: (row: RoleRow) => ReactNode;
	extraColumns?: RolesExtraColumn[];
	headerActions?: ReactNode;
	/** Rendered above create-form fields (e.g. ModalCallout). */
	createExtra?: ReactNode;
	/** HTML pattern for role code. Default: lowercase letter start. */
	codePattern?: string;
	codeHint?: string;
	canRemove?: (row: RoleRow) => boolean;
	title?: string;
	subtitle?: string;
	emptyDescription?: string;
};

export function RolesPage({
	load,
	create,
	update,
	remove,
	rowActions,
	extraColumns = [],
	headerActions,
	createExtra,
	codePattern = "[a-z][a-z0-9_-]{1,63}",
	codeHint,
	canRemove = (row) => !row.is_system,
	title,
	subtitle,
	emptyDescription,
}: RolesPageProps) {
	const { toast, confirm } = useFeedback();
	const [items, setItems] = useState<RoleRow[]>([]);
	const [loading, setLoading] = useState(true);
	const [createOpen, setCreateOpen] = useState(false);
	const [edit, setEdit] = useState<RoleRow | null>(null);
	const [busy, setBusy] = useState(false);
	const [form, setForm] = useState({ code: "", name: "", description: "" });
	const pageTitle = title ?? t("page.roles");
	const pageSubtitle = subtitle ?? t("roles.hint");
	const emptyHint = emptyDescription ?? t("empty.rolesHint");
	const createFormId = "kkcore-role-create-form";
	const editFormId = "kkcore-role-edit-form";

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

	function openCreate() {
		setForm({ code: "", name: "", description: "" });
		setCreateOpen(true);
	}

	function openEdit(row: RoleRow) {
		setEdit(row);
		setForm({
			code: row.code,
			name: row.name,
			description: row.description || "",
		});
	}

	async function handleCreate(e: SubmitEvent<HTMLFormElement>) {
		e.preventDefault();
		setBusy(true);
		try {
			await create({
				code: form.code.trim(),
				name: form.name.trim(),
				description: form.description.trim() || undefined,
			});
			setCreateOpen(false);
			toast({ kind: "ok", message: t("toast.roleCreated") });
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

	async function handleSave(e: SubmitEvent<HTMLFormElement>) {
		e.preventDefault();
		if (!edit) return;
		setBusy(true);
		try {
			await update(edit.id, {
				name: form.name.trim(),
				description: form.description.trim() || undefined,
			});
			setEdit(null);
			toast({ kind: "ok", message: t("toast.saved") });
			reload();
		} catch (err) {
			toast({
				kind: "err",
				title: t("toast.saveFailed"),
				message: formatApiError(err),
			});
		} finally {
			setBusy(false);
		}
	}

	async function handleDelete(row: RoleRow) {
		const ok = await confirm({
			title: t("action.deleteRole"),
			message: t("tpl.67d89e9932", { p0: row.code }),
			danger: true,
			confirmLabel: t("action.delete"),
		});
		if (!ok) return;
		setBusy(true);
		try {
			await remove(row.id, row.code);
			toast({ kind: "ok", message: t("toast.deleted") });
			reload();
		} catch (err) {
			toast({
				kind: "err",
				title: t("toast.deleteFailed"),
				message: formatApiError(err),
			});
		} finally {
			setBusy(false);
		}
	}

	return (
		<div className="page-stack">
			<PageHeader
				title={pageTitle}
				subtitle={pageSubtitle}
				actions={
					<>
						{headerActions}
						<Button onClick={openCreate}>{t("action.newRole")}</Button>
					</>
				}
			/>

			{loading ? (
				<SkeletonTable rows={4} cols={5} label={pageTitle} />
			) : items.length === 0 ? (
				<EmptyState title={t("empty.roles")} description={emptyHint} />
			) : (
				<table className="data-table">
					<thead>
						<tr>
							<th>{t("field.code")}</th>
							<th>{t("field.name")}</th>
							<th>{t("field.description")}</th>
							<th>{t("field.system")}</th>
							{extraColumns.map((col) => (
								<th key={col.header}>{col.header}</th>
							))}
							<th />
						</tr>
					</thead>
					<tbody>
						{items.map((r) => (
							<tr key={r.id}>
								<td>
									<code>{r.code}</code>
								</td>
								<td>{r.name}</td>
								<td>{r.description || "—"}</td>
								<td>{r.is_system ? t("common.yes") : t("common.no")}</td>
								{extraColumns.map((col) => (
									<td key={col.header}>{col.render(r)}</td>
								))}
								<td className="table-actions">
									{rowActions?.(r)}
									<Button variant="secondary" className="btn-sm" onClick={() => openEdit(r)}>
										{t("action.edit")}
									</Button>
									{canRemove(r) ? (
										<Button
											variant="danger"
											className="btn-sm"
											onClick={() => void handleDelete(r)}
											disabled={busy}
										>
											{t("action.delete")}
										</Button>
									) : null}
								</td>
							</tr>
						))}
					</tbody>
				</table>
			)}

			<Modal
				open={createOpen}
				title={t("action.newRole")}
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
				{createExtra}
				<form id={createFormId} className="form-stack" onSubmit={handleCreate}>
					<Input
						label={t("field.code")}
						value={form.code}
						onChange={(e) => setForm({ ...form, code: e.target.value })}
						required
						pattern={codePattern}
						hint={codeHint ?? t("roles.codeHint")}
						autoFocus
						autoComplete="off"
					/>
					<Input
						label={t("field.name")}
						value={form.name}
						onChange={(e) => setForm({ ...form, name: e.target.value })}
						required
						autoComplete="off"
					/>
					<Input
						label={t("field.description")}
						value={form.description}
						onChange={(e) => setForm({ ...form, description: e.target.value })}
						autoComplete="off"
					/>
				</form>
			</Modal>

			{edit ? (
				<Modal
					open
					title={t("tpl.2c12c65a70", { p0: edit.code })}
					onClose={() => !busy && setEdit(null)}
					size="md"
					footer={
						<ModalFooter
							formId={editFormId}
							onCancel={() => setEdit(null)}
							submitLabel={t("action.save")}
							loading={busy}
						/>
					}
				>
					<form id={editFormId} className="form-stack" onSubmit={handleSave}>
						<Input
							label={t("field.name")}
							value={form.name}
							onChange={(e) => setForm({ ...form, name: e.target.value })}
							required
							autoFocus
							autoComplete="off"
						/>
						<Input
							label={t("field.description")}
							value={form.description}
							onChange={(e) => setForm({ ...form, description: e.target.value })}
							autoComplete="off"
						/>
					</form>
				</Modal>
			) : null}
		</div>
	);
}
