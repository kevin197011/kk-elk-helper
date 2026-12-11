// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { SubmitEvent, ReactNode, useCallback, useEffect, useState } from "react";
import { formatDateTime } from "../datetime";
import { useFeedback } from "../feedback";
import { t } from "../i18n";
import { formatApiError } from "../trace";
import { Badge } from "./Badge";
import { Button } from "./Button";
import { EmptyState } from "./EmptyState";
import { Modal } from "./Modal";
import { ModalCallout } from "./ModalCallout";
import { ModalFooter } from "./ModalFooter";
import { PageHeader } from "./PageHeader";
import { SkeletonTable } from "./Skeleton";
import { Table } from "./Table";

export type ApiTokenRow = {
	id: string;
	name: string;
	token?: string;
	permissions?: string[];
	expires_at?: string | null;
	created_at: string;
};

export type ApiTokensExtraColumn = {
	header: string;
	render: (row: ApiTokenRow) => ReactNode;
};

export type ApiTokensPageProps = {
	load: () => Promise<ApiTokenRow[]>;
	create: (body: Record<string, unknown>) => Promise<string>;
	remove: (id: string, name: string) => Promise<void>;
	buildCreateBody: (form: HTMLFormElement) => Record<string, unknown>;
	createForm: (formId: string) => ReactNode;
	permissionLabels?: Record<string, string>;
	resolvePermissions?: (row: ApiTokenRow) => string[];
	subtitle?: string;
	emptyDescription?: string;
	extraColumns?: ApiTokensExtraColumn[];
	tokenActions?: (token: string, row: ApiTokenRow) => ReactNode;
	tokenUnavailableMessage?: string;
	/** Shown after create. Defaults assume the list can reveal the secret again. */
	createdSubtitle?: string;
	createdCallout?: string;
};

function maskToken(token: string) {
	if (!token || token.length <= 8) return "****";
	return `${token.slice(0, 4)}${"*".repeat(Math.min(token.length - 8, 24))}${token.slice(-4)}`;
}

function fmtExpires(v?: string | null) {
	if (!v) return t("token.neverExpires");
	return formatDateTime(v);
}

export function ApiTokensPage({
	load,
	create,
	remove,
	buildCreateBody,
	createForm,
	permissionLabels = {},
	resolvePermissions = (row) => row.permissions ?? [],
	subtitle,
	emptyDescription,
	extraColumns = [],
	tokenActions,
	tokenUnavailableMessage,
	createdSubtitle,
	createdCallout,
}: ApiTokensPageProps) {
	const { toast, confirm } = useFeedback();
	const [items, setItems] = useState<ApiTokenRow[]>([]);
	const [loading, setLoading] = useState(true);
	const [showCreate, setShowCreate] = useState(false);
	const [createdToken, setCreatedToken] = useState<string | null>(null);
	const [visibleTokens, setVisibleTokens] = useState<Set<string>>(new Set());
	const [busy, setBusy] = useState(false);
	const formId = "api-token-create-form";

	const pageSubtitle = subtitle ?? t("hint.tokenReusable");
	const emptyHint = emptyDescription ?? t("hint.tokenForAgentCi");
	const unavailable = tokenUnavailableMessage ?? t("token.plainUnavailable");
	const afterCreateSubtitle = createdSubtitle ?? t("hint.tokenListCopy");
	const afterCreateCallout = createdCallout ?? t("token.savedInList");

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

	async function copyText(text: string, message = t("toast.copiedClipboard")) {
		await navigator.clipboard.writeText(text);
		toast({ kind: "ok", message });
	}

	function openCreate() {
		setCreatedToken(null);
		setShowCreate(true);
	}

	function closeCreate() {
		setShowCreate(false);
		setCreatedToken(null);
	}

	async function handleCreate(e: SubmitEvent<HTMLFormElement>) {
		e.preventDefault();
		setBusy(true);
		try {
			const secret = await create(buildCreateBody(e.currentTarget));
			setCreatedToken(secret);
			toast({ kind: "ok", message: t("toast.tokenCreatedOk") });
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

	async function handleDelete(row: ApiTokenRow) {
		const ok = await confirm({
			title: t("confirm.deleteToken"),
			message: t("tpl.deleteToken", { p0: row.name }),
			danger: true,
			confirmLabel: t("action.delete"),
		});
		if (!ok) return;
		try {
			await remove(row.id, row.name);
			toast({ kind: "ok", message: t("toast.tokenDeleted") });
			reload();
		} catch (err) {
			toast({
				kind: "err",
				title: t("toast.deleteFailed"),
				message: formatApiError(err),
			});
		}
	}

	function toggleVisible(id: string) {
		setVisibleTokens((prev) => {
			const next = new Set(prev);
			if (next.has(id)) next.delete(id);
			else next.add(id);
			return next;
		});
	}

	return (
		<div className="page-stack">
			<PageHeader
				title={t("page.tokens")}
				subtitle={pageSubtitle}
				actions={<Button onClick={openCreate}>{t("action.createToken")}</Button>}
			/>

			{loading ? (
				<SkeletonTable rows={4} cols={5} label={t("skel.tokens")} />
			) : items.length === 0 ? (
				<EmptyState title={t("empty.tokens")} description={emptyHint} />
			) : (
				<Table>
					<thead>
						<tr>
							<th>{t("field.name")}</th>
							<th>{t("field.token")}</th>
							{extraColumns.map((col) => (
								<th key={col.header}>{col.header}</th>
							))}
							<th>{t("field.permissions")}</th>
							<th>{t("field.expiresAt")}</th>
							<th>{t("field.createdAt")}</th>
							<th>{t("field.actions")}</th>
						</tr>
					</thead>
					<tbody>
						{items.map((row) => {
							const value = row.token?.trim() ?? "";
							const visible = visibleTokens.has(row.id);
							const display = value ? (visible ? value : maskToken(value)) : unavailable;
							const perms = resolvePermissions(row);
							return (
								<tr key={row.id}>
									<td>
										<strong>{row.name}</strong>
									</td>
									<td>
										<div className="token-field">
											<input
												readOnly
												value={display}
												aria-label={t("aria.tokenNamed", { p0: row.name })}
											/>
											{value && (
												<>
													<Button
														type="button"
														variant="secondary"
														onClick={() => toggleVisible(row.id)}
													>
														{visible ? t("action.hide") : t("action.show")}
													</Button>
													<Button type="button" variant="secondary" onClick={() => copyText(value)}>
														{t("action.copy")}
													</Button>
													{tokenActions?.(value, row)}
												</>
											)}
										</div>
									</td>
									{extraColumns.map((col) => (
										<td key={col.header}>{col.render(row)}</td>
									))}
									<td>
										<div className="row">
											{perms.map((p) => (
												<Badge key={p} tone="accent">
													{permissionLabels[p] || p}
												</Badge>
											))}
										</div>
									</td>
									<td className="text-dim">{fmtExpires(row.expires_at)}</td>
									<td className="text-dim">{formatDateTime(row.created_at)}</td>
									<td>
										<Button variant="danger" onClick={() => handleDelete(row)}>
											{t("action.delete")}
										</Button>
									</td>
								</tr>
							);
						})}
					</tbody>
				</Table>
			)}

			<Modal
				open={showCreate}
				title={createdToken ? t("modal.tokenCreated") : t("action.createToken")}
				subtitle={createdToken ? afterCreateSubtitle : undefined}
				onClose={closeCreate}
				size="md"
				footer={
					createdToken ? (
						<div className="modal-footer">
							<Button onClick={closeCreate}>{t("action.done")}</Button>
						</div>
					) : (
						<ModalFooter
							formId={formId}
							onCancel={closeCreate}
							submitLabel={t("action.createVerb")}
							loading={busy}
						/>
					)
				}
			>
				{createdToken ? (
					<>
						<ModalCallout tone="ok">{afterCreateCallout}</ModalCallout>
						<div className="token-reveal">
							<label className="token-reveal-label" htmlFor="created-api-token">
								{t("field.bearerToken")}
							</label>
							<div className="token-reveal-row">
								<input id="created-api-token" readOnly value={createdToken} />
								<Button variant="secondary" onClick={() => copyText(createdToken)}>
									{t("action.copy")}
								</Button>
							</div>
						</div>
					</>
				) : (
					<form id={formId} className="form-stack" onSubmit={handleCreate}>
						{createForm(formId)}
					</form>
				)}
			</Modal>
		</div>
	);
}
