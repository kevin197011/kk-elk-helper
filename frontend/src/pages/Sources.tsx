// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { useCallback, useEffect, useState } from "react";
import {
	ActionMenu,
	Alert,
	Badge,
	Button,
	formatApiError,
	i18nT,
	ListTable,
	PageHeader,
	useFeedback,
} from "@kkcore/web";
import { api } from "../lib/api";
import { unwrapData } from "../lib/util";
import type { ESConfig } from "../lib/types";
import { ESConfigEditDialog } from "../components/ESConfigEditDialog";
import { useRole } from "../lib/role";

export function Sources() {
	const { canWrite } = useRole();
	const { toast, confirm } = useFeedback();
	const [items, setItems] = useState<ESConfig[]>([]);
	const [err, setErr] = useState("");
	const [loaded, setLoaded] = useState(false);
	const [editOpen, setEditOpen] = useState(false);
	const [selected, setSelected] = useState<ESConfig | null>(null);
	const [testingId, setTestingId] = useState<number | null>(null);

	const load = useCallback(async () => {
		const res = await api<{ data: ESConfig[] }>("/es-configs");
		setItems(unwrapData(res) ?? []);
	}, []);

	useEffect(() => {
		void load()
			.catch((e: unknown) => setErr(formatApiError(e) || i18nT("u.46ec5c03e8")))
			.finally(() => setLoaded(true));
	}, [load]);

	async function onTest(id: number) {
		setTestingId(id);
		try {
			const res = await api<{ success: boolean; error?: string }>(
				`/es-configs/${id}/test`,
				{
					method: "POST",
				},
			);
			if (res.success) toast({ kind: "ok", message: i18nT("u.727709208e") });
			else
				toast({
					kind: "err",
					message: res.error || i18nT("toast.connectFailed"),
				});
			await load();
		} catch (e: unknown) {
			toast({
				kind: "err",
				message: formatApiError(e) || i18nT("action.testFailed"),
			});
			await load().catch(() => undefined);
		} finally {
			setTestingId(null);
		}
	}

	async function onSetDefault(id: number) {
		try {
			await api(`/es-configs/${id}/set-default`, { method: "POST" });
			toast({ kind: "ok", message: i18nT("toast.setDefaultOk") });
			await load();
		} catch (e: unknown) {
			toast({
				kind: "err",
				message: formatApiError(e) || i18nT("toast.settingsFailed"),
			});
		}
	}

	async function onDelete(cfg: ESConfig) {
		const ok = await confirm({
			title: i18nT("action.confirmDelete"),
			message: i18nT("tpl.baf0ae2844", { p0: cfg.name }),
			confirmLabel: i18nT("action.delete"),
			danger: true,
		});
		if (!ok) return;
		try {
			await api(`/es-configs/${cfg.id}`, { method: "DELETE" });
			toast({ kind: "ok", message: i18nT("toast.deleted") });
			await load();
		} catch (e: unknown) {
			toast({
				kind: "err",
				message: formatApiError(e) || i18nT("toast.deleteFailed"),
			});
		}
	}

	const openCreate = () => {
		setSelected(null);
		setEditOpen(true);
	};

	return (
		<div className="page-stack fade-in">
			<PageHeader
				title={i18nT("nav.sources")}
				subtitle={i18nT("u.9b7a9c23a9")}
				actions={
					canWrite ? (
						<Button onClick={openCreate}>{i18nT("action.create")}</Button>
					) : undefined
				}
			/>
			{err ? <Alert tone="error">{err}</Alert> : null}
			<div className="card">
				<ListTable
					items={items}
					loaded={loaded}
					storageKey="kkelk-sources"
					emptyTitle={i18nT("u.bb6750d7bc")}
					emptyHint={i18nT("u.964e123844")}
					emptyAction={
						canWrite ? (
							<Button onClick={openCreate}>{i18nT("action.create")}</Button>
						) : undefined
					}
					columns={[
						{
							head: i18nT("field.name"),
							cell: (c) => (
								<>
									<strong>{c.name}</strong>
									{c.is_default ? (
										<>
											{" "}
											<Badge tone="info">{i18nT("u.c8d09cf955")}</Badge>
										</>
									) : null}
								</>
							),
						},
						{
							head: i18nT("field.address"),
							cell: (c) => (
								<code className="cell-ellipsis" title={c.url}>
									{c.url}
								</code>
							),
						},
						{
							head: i18nT("field.status"),
							cell: (c) => (
								<Badge
									tone={
										!c.enabled
											? "default"
											: c.test_status === "failed"
												? "danger"
												: c.test_status === "success"
													? "ok"
													: "default"
									}
								>
									{!c.enabled
										? i18nT("action.deactivate")
										: c.test_status === "success"
											? i18nT("status.ok")
											: c.test_status === "failed"
												? i18nT("status.abnormal")
												: i18nT("status.untested")}
								</Badge>
							),
						},
					]}
					actions={
						canWrite
							? (c) => (
									<>
										<button
											type="button"
											className="btn btn-sm"
											disabled={testingId === c.id}
											onClick={() => void onTest(c.id)}
										>
											{testingId === c.id ? "…" : i18nT("action.test")}
										</button>
										<ActionMenu
											items={[
												...(!c.is_default
													? [
															{
																label: i18nT("action.setDefault"),
																onClick: () => void onSetDefault(c.id),
															},
														]
													: []),
												{
													label: i18nT("action.edit"),
													onClick: () => {
														setSelected(c);
														setEditOpen(true);
													},
												},
												{
													label: i18nT("action.delete"),
													danger: true,
													onClick: () => void onDelete(c),
												},
											]}
										/>
									</>
								)
							: undefined
					}
				/>
			</div>
			<ESConfigEditDialog
				open={editOpen}
				onOpenChange={setEditOpen}
				config={selected}
				onSuccess={() => {
					setEditOpen(false);
					void load();
				}}
			/>
		</div>
	);
}
