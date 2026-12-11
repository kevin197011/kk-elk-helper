// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { useCallback, useEffect, useMemo, useState } from "react";
import {
	ActionMenu,
	Alert,
	Badge,
	Button,
	DateTimeText,
	FileDrop,
	formatApiError,
	i18nT,
	Input,
	ListTable,
	Modal,
	ModalFooter,
	PageHeader,
	SearchField,
	Select,
	Toggle,
	useFeedback,
} from "@kkcore/web";
import { api } from "../lib/api";
import { unwrapData } from "../lib/util";
import type { Rule, RuleExportPayload, RuleImportResult } from "../lib/types";
import { RuleEditDialog } from "../components/RuleEditDialog";
import { useRole } from "../lib/role";

/** Derive last-run outcome from last_run_time + run_count (backend: run_count only increments on success). */
function ruleRunStatus(r: Rule): {
	label: string;
	tone: "default" | "ok" | "danger";
} {
	if (!r.last_run_time)
		return { label: i18nT("status.notRun"), tone: "default" };
	if (r.run_count > 0) return { label: i18nT("status.ok"), tone: "ok" };
	return { label: i18nT("toast.failed"), tone: "danger" };
}

export function Rules() {
	const { canWrite } = useRole();
	const { toast, confirm } = useFeedback();
	const [items, setItems] = useState<Rule[]>([]);
	const [err, setErr] = useState("");
	const [loading, setLoading] = useState(true);
	const [searchQuery, setSearchQuery] = useState("");
	const [statusFilter, setStatusFilter] = useState<
		"all" | "enabled" | "disabled"
	>("all");
	const [importOpen, setImportOpen] = useState(false);
	const [importFile, setImportFile] = useState<File | null>(null);
	const [cloneOpen, setCloneOpen] = useState(false);
	const [ruleToClone, setRuleToClone] = useState<{
		id: number;
		name: string;
	} | null>(null);
	const [clonedName, setClonedName] = useState("");
	const [busy, setBusy] = useState(false);
	const [editOpen, setEditOpen] = useState(false);
	const [editingRuleId, setEditingRuleId] = useState<number | undefined>(
		undefined,
	);

	const load = useCallback(async () => {
		const res = await api<{ data: Rule[] }>("/rules");
		setItems(unwrapData(res) ?? []);
	}, []);

	useEffect(() => {
		void load()
			.catch((e: unknown) =>
				setErr(formatApiError(e) || i18nT("toast.loadRulesFailed")),
			)
			.finally(() => setLoading(false));
	}, [load]);

	const filtered = useMemo(() => {
		let list = [...items];
		if (statusFilter !== "all") {
			list = list.filter((r) =>
				statusFilter === "enabled" ? r.enabled : !r.enabled,
			);
		}
		if (searchQuery.trim()) {
			const q = searchQuery.toLowerCase();
			list = list.filter(
				(r) =>
					r.name.toLowerCase().includes(q) ||
					r.index_pattern.toLowerCase().includes(q) ||
					(r.description && r.description.toLowerCase().includes(q)),
			);
		}
		list.sort((a, b) => b.id - a.id);
		return list;
	}, [items, searchQuery, statusFilter]);

	async function onToggle(id: number) {
		try {
			const res = await api<{ data: Rule }>(`/rules/${id}/toggle`, {
				method: "POST",
			});
			const rule = unwrapData<Rule>(res);
			toast({
				kind: "ok",
				message: rule.enabled
					? i18nT("toast.ruleEnabled")
					: i18nT("toast.ruleDisabled"),
			});
			await load();
		} catch (e: unknown) {
			toast({
				kind: "err",
				message: formatApiError(e) || i18nT("action.opFailed"),
			});
		}
	}

	async function onDelete(rule: Rule) {
		const ok = await confirm({
			title: i18nT("action.confirmDelete"),
			message: i18nT("tpl.029c72abc2", { p0: rule.name }),
			confirmLabel: i18nT("action.confirmDelete"),
			danger: true,
		});
		if (!ok) return;
		try {
			await api(`/rules/${rule.id}`, { method: "DELETE" });
			toast({ kind: "ok", message: i18nT("toast.deleteOk") });
			await load();
		} catch (e: unknown) {
			toast({
				kind: "err",
				message: formatApiError(e) || i18nT("toast.deleteFailed"),
			});
		}
	}

	async function onExport() {
		setBusy(true);
		try {
			const data = await api<RuleExportPayload>("/rules/export");
			const blob = new Blob([JSON.stringify(data, null, 2)], {
				type: "application/json",
			});
			const url = window.URL.createObjectURL(blob);
			const a = document.createElement("a");
			a.href = url;
			a.download = `rules_export_${new Date().toISOString().slice(0, 19).replace(/:/g, "-")}.json`;
			a.click();
			window.URL.revokeObjectURL(url);
			toast({ kind: "ok", message: i18nT("toast.ruleExported") });
		} catch (e: unknown) {
			toast({
				kind: "err",
				message: formatApiError(e) || i18nT("toast.ruleExportFailed"),
			});
		} finally {
			setBusy(false);
		}
	}

	async function onImport() {
		if (!importFile) {
			toast({ kind: "err", message: i18nT("validate.selectImportFile") });
			return;
		}
		setBusy(true);
		try {
			const text = await importFile.text();
			const parsed: unknown = JSON.parse(text);
			let rules: Rule[] = [];
			if (Array.isArray(parsed)) rules = parsed as Rule[];
			else if (
				parsed &&
				typeof parsed === "object" &&
				"rules" in parsed &&
				Array.isArray((parsed as RuleExportPayload).rules)
			) {
				rules = (parsed as RuleExportPayload).rules;
			} else {
				toast({ kind: "err", message: i18nT("validate.badRuleFile") });
				return;
			}
			if (rules.length === 0) {
				toast({ kind: "err", message: i18nT("validate.emptyRuleFile") });
				return;
			}
			const res = await api<RuleImportResult>("/rules/import", {
				method: "POST",
				body: JSON.stringify({ rules }),
			});
			const parts: string[] = [];
			if (res.created_count > 0)
				parts.push(i18nT("tpl.294e33d7b6", { p0: res.created_count }));
			if (res.updated_count > 0)
				parts.push(i18nT("tpl.715e12046d", { p0: res.updated_count }));
			if (res.skipped_count > 0)
				parts.push(i18nT("tpl.5f9cbdf1c5", { p0: res.skipped_count }));
			if (res.error_count === 0) {
				toast({
					kind: "ok",
					message: i18nT("tpl.eb1c61571a", {
						p0: parts.join("，") || i18nT("status.noChange"),
					}),
				});
			} else {
				toast({
					kind: "err",
					message: i18nT("tpl.23e86c6143", {
						p0: parts.join("，"),
						p1: res.error_count,
						p2: (res.errors ?? []).slice(0, 3).join("; "),
					}),
				});
			}
			setImportOpen(false);
			setImportFile(null);
			await load();
		} catch (e: unknown) {
			toast({
				kind: "err",
				message: formatApiError(e) || i18nT("u.50c3f7e6ad"),
			});
		} finally {
			setBusy(false);
		}
	}

	async function onClone() {
		if (!ruleToClone) return;
		if (!clonedName.trim()) {
			toast({ kind: "err", message: i18nT("u.f4f48bea27") });
			return;
		}
		setBusy(true);
		try {
			await api(`/rules/${ruleToClone.id}/clone`, {
				method: "POST",
				body: JSON.stringify({ name: clonedName.trim() }),
			});
			toast({ kind: "ok", message: i18nT("u.6cd15e807c") });
			setCloneOpen(false);
			setRuleToClone(null);
			setClonedName("");
			await load();
		} catch (e: unknown) {
			toast({
				kind: "err",
				message: formatApiError(e) || i18nT("u.8b9b37c1e9"),
			});
		} finally {
			setBusy(false);
		}
	}

	const noRulesAtAll = !loading && items.length === 0;
	const loaded = !loading;

	return (
		<div className="page-stack fade-in">
			<PageHeader
				title={i18nT("nav.rules")}
				subtitle={i18nT("u.6b8351604f")}
				actions={
					<div className="toolbar" style={{ marginBottom: 0 }}>
						{canWrite ? (
							<Button
								onClick={() => {
									setEditingRuleId(undefined);
									setEditOpen(true);
								}}
							>
								{i18nT("action.newRule")}
							</Button>
						) : null}
						<ActionMenu
							label={i18nT("action.more")}
							summaryVariant="secondary"
							items={[
								{
									label: i18nT("u.3b9ec1c412"),
									onClick: () => void onExport(),
									disabled: busy,
								},
								...(canWrite
									? [
											{
												label: i18nT("u.d2045dd3b8"),
												onClick: () => setImportOpen(true),
											},
										]
									: []),
							]}
						/>
					</div>
				}
			/>
			{err ? <Alert tone="error">{err}</Alert> : null}
			{!noRulesAtAll ? (
				<div className="toolbar">
					<SearchField
						className="rules-search"
						placeholder={i18nT("u.084b6152e4")}
						value={searchQuery}
						onChange={setSearchQuery}
						aria-label={i18nT("u.084b6152e4")}
						clearable
						clearLabel={i18nT("u.7b15e5e8e7")}
					/>
					<Select
						value={statusFilter}
						onChange={(e) =>
							setStatusFilter(e.target.value as typeof statusFilter)
						}
					>
						<option value="all">{i18nT("common.all")}</option>
						<option value="enabled">{i18nT("action.enable")}</option>
						<option value="disabled">{i18nT("action.deactivate")}</option>
					</Select>
				</div>
			) : null}
			<div className="card">
				<ListTable
					items={filtered}
					loaded={loaded}
					storageKey="kkelk-rules"
					emptyTitle={
						noRulesAtAll ? i18nT("u.dfd623fe3f") : i18nT("u.3a2b3375ed")
					}
					emptyHint={noRulesAtAll ? i18nT("u.f688830089") : undefined}
					emptyAction={
						noRulesAtAll && canWrite ? (
							<Button
								onClick={() => {
									setEditingRuleId(undefined);
									setEditOpen(true);
								}}
							>
								{i18nT("action.newRule")}
							</Button>
						) : undefined
					}
					columns={[
						{
							head: i18nT("nav.rules"),
							cell: (r) => (
								<>
									<strong>{r.name}</strong>
									<div className="muted">
										<code>{r.index_pattern}</code>
									</div>
								</>
							),
						},
						{ head: i18nT("u.940c88657e"), cell: (r) => `${r.interval}s` },
						{
							head: i18nT("u.434c6bf57e"),
							cell: (r) =>
								r.last_run_time ? (
									<DateTimeText value={r.last_run_time} />
								) : (
									"—"
								),
						},
						{
							head: i18nT("field.status"),
							cell: (r) => {
								const run = ruleRunStatus(r);
								return <Badge tone={run.tone}>{run.label}</Badge>;
							},
						},
						{ head: i18nT("nav.alerts"), cell: (r) => r.alert_count },
						{
							head: i18nT("action.enable"),
							cell: (r) => (
								<Toggle
									checked={r.enabled}
									onChange={() => canWrite && void onToggle(r.id)}
									disabled={!canWrite}
									aria-label={
										r.enabled ? i18nT("action.disable") : i18nT("action.enable")
									}
								/>
							),
						},
					]}
					actions={
						canWrite
							? (r) => (
									<ActionMenu
										items={[
											{
												label: i18nT("action.edit"),
												onClick: () => {
													setEditingRuleId(r.id);
													setEditOpen(true);
												},
											},
											{
												label: i18nT("action.clone"),
												onClick: () => {
													setRuleToClone({ id: r.id, name: r.name });
													setClonedName(
														i18nT("tpl.a487d46f91", { p0: r.name }),
													);
													setCloneOpen(true);
												},
											},
											{
												label: i18nT("action.delete"),
												danger: true,
												onClick: () => void onDelete(r),
											},
										]}
									/>
								)
							: undefined
					}
				/>
			</div>

			<Modal
				open={importOpen}
				title={i18nT("u.819d0c3699")}
				onClose={() => {
					if (busy) return;
					setImportOpen(false);
					setImportFile(null);
				}}
				footer={
					<ModalFooter
						onCancel={() => {
							setImportOpen(false);
							setImportFile(null);
						}}
						submitLabel={i18nT("u.de6433b70d")}
						loading={busy}
						formId="kkelk-rule-import-form"
					/>
				}
			>
				<form
					id="kkelk-rule-import-form"
					onSubmit={(e) => {
						e.preventDefault();
						void onImport();
					}}
				>
					<p className="muted">{i18nT("u.ac9b155d52")}</p>
					<FileDrop
						accept=".json,application/json"
						onFiles={(files) => setImportFile(files[0] ?? null)}
						hint={i18nT("u.5ac1556f9b")}
					/>
					{importFile ? <p className="hint">{importFile.name}</p> : null}
				</form>
			</Modal>

			<Modal
				open={cloneOpen}
				title={i18nT("u.69c80fcc93")}
				onClose={() => {
					if (busy) return;
					setCloneOpen(false);
					setRuleToClone(null);
					setClonedName("");
				}}
				footer={
					<ModalFooter
						onCancel={() => {
							setCloneOpen(false);
							setRuleToClone(null);
							setClonedName("");
						}}
						submitLabel={i18nT("u.2455cc4353")}
						loading={busy}
						formId="kkelk-rule-clone-form"
					/>
				}
			>
				<form
					id="kkelk-rule-clone-form"
					className="form-stack"
					onSubmit={(e) => {
						e.preventDefault();
						void onClone();
					}}
				>
					<p className="muted">
						{i18nT("u.62e955fb33")}
						<strong>{ruleToClone?.name}</strong>
						{i18nT("u.0acef9ca12")}
					</p>
					<Input
						label={i18nT("u.b8659855b0")}
						value={clonedName}
						onChange={(e) => setClonedName(e.target.value)}
						required
					/>
				</form>
			</Modal>

			<RuleEditDialog
				open={editOpen}
				ruleId={editingRuleId}
				onOpenChange={(next) => {
					setEditOpen(next);
					if (!next) {
						setEditingRuleId(undefined);
						void load().catch(() => undefined);
					}
				}}
			/>
		</div>
	);
}
