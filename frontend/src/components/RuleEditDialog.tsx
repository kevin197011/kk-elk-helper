// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { SubmitEvent, useEffect, useState } from "react";
import {
	Button,
	Collapsible,
	Input,
	Modal,
	ModalFooter,
	MultiSelect,
	Select,
	Textarea,
	Toggle,
	useFeedback,
	i18nT,
} from "@kkcore/web";
import { api } from "../lib/api";
import { errMsg, unwrapData } from "../lib/util";
import type {
	Channel,
	ESConfig,
	QueryCondition,
	Rule,
	RuleTestResult,
} from "../lib/types";

function escapeRegex(s: string) {
	return s.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
}

function extractHitKeywords(queries: QueryCondition[]): string[] {
	const values: string[] = [];
	for (const q of queries || []) {
		const op = q.operator || q.op;
		if (op !== "contains") continue;
		if (typeof q.value !== "string") continue;
		const v = q.value.trim();
		if (!v) continue;
		values.push(v);
	}
	return Array.from(new Set(values)).sort((a, b) => b.length - a.length);
}

function highlightText(text: string, keywords: string[]) {
	if (!text || keywords.length === 0) return text;
	const pattern = new RegExp(`(${keywords.map(escapeRegex).join("|")})`, "gi");
	const parts = text.split(pattern);
	if (parts.length <= 1) return text;
	const keywordSet = new Set(keywords.map((k) => k.toLowerCase()));
	return parts.map((part, idx) =>
		keywordSet.has(part.toLowerCase()) ? (
			<span key={idx} className="app-highlight-hit">
				{part}
			</span>
		) : (
			<span key={idx}>{part}</span>
		),
	);
}

function queryTemplates() {
	return [
		{
			label: i18nT("status.non200"),
			value: JSON.stringify(
				[{ field: "response_code", operator: "!=", value: 200 }],
				null,
				2,
			),
		},
		{
			label: "≥400",
			value: JSON.stringify(
				[{ field: "response_code", operator: ">=", value: 400 }],
				null,
				2,
			),
		},
		{
			label: i18nT("status.slowReq"),
			value: JSON.stringify(
				[
					{ field: "responsetime", operator: ">", value: 3, logic: "and" },
					{ field: "response_code", operator: "=", value: 200, logic: "and" },
				],
				null,
				2,
			),
		},
	];
}

function parseQueries(raw: string): QueryCondition[] {
	let queries: unknown;
	try {
		queries = JSON.parse(raw);
	} catch (e: unknown) {
		throw new Error(
			i18nT("tpl.e4f83c60d4", { p0: errMsg(e, i18nT("status.parseFailed")) }),
		);
	}
	if (!Array.isArray(queries))
		throw new Error(i18nT("validate.queryJsonArray"));
	for (let i = 0; i < queries.length; i++) {
		const q = queries[i] as QueryCondition;
		if (!q.field) throw new Error(i18nT("tpl.8844a2ae20", { p0: i + 1 }));
		if (!q.operator && !q.op)
			throw new Error(i18nT("tpl.f5ef9825ba", { p0: i + 1 }));
	}
	return queries as QueryCondition[];
}

export function RuleEditDialog({
	open,
	ruleId,
	onOpenChange,
}: {
	open: boolean;
	ruleId?: number;
	onOpenChange: (open: boolean) => void;
}) {
	const isEdit = typeof ruleId === "number";
	const { toast } = useFeedback();
	const [loading, setLoading] = useState(false);
	const [busy, setBusy] = useState(false);
	const [testing, setTesting] = useState(false);
	const [esConfigs, setEsConfigs] = useState<ESConfig[]>([]);
	const [channels, setChannels] = useState<Channel[]>([]);
	const [name, setName] = useState("");
	const [indexPattern, setIndexPattern] = useState("");
	const [description, setDescription] = useState("");
	const [enabled, setEnabled] = useState(true);
	const [interval, setInterval] = useState(60);
	const [esConfigId, setEsConfigId] = useState("");
	const [channelIds, setChannelIds] = useState<string[]>([]);
	const [larkWebhook, setLarkWebhook] = useState("");
	const [queries, setQueries] = useState("[]");
	const [testOpen, setTestOpen] = useState(false);
	const [testResult, setTestResult] = useState<RuleTestResult | null>(null);
	const [testHits, setTestHits] = useState<string[]>([]);

	useEffect(() => {
		if (!open) return;
		let alive = true;
		setLoading(true);
		Promise.all([
			api<ESConfig[]>("/es-configs").then((r) => unwrapData<ESConfig[]>(r)),
			api<Channel[]>("/channels").then((r) => unwrapData<Channel[]>(r)),
			isEdit
				? api<Rule>(`/rules/${ruleId}`).then((r) => unwrapData<Rule>(r))
				: Promise.resolve(null),
		])
			.then(([es, chans, rule]) => {
				if (!alive) return;
				setEsConfigs(es ?? []);
				setChannels(chans ?? []);
				if (rule) {
					let q: unknown = rule.queries;
					if (typeof q === "string") {
						try {
							q = JSON.parse(q);
						} catch {
							q = [];
						}
					}
					setName(rule.name);
					setIndexPattern(rule.index_pattern);
					setDescription(rule.description || "");
					setEnabled(rule.enabled);
					setInterval(rule.interval);
					setEsConfigId(rule.es_config_id ? String(rule.es_config_id) : "");
					setChannelIds((rule.channel_ids ?? []).map(String));
					setLarkWebhook(rule.lark_webhook || "");
					setQueries(JSON.stringify(Array.isArray(q) ? q : [], null, 2));
				} else {
					setName("");
					setIndexPattern("");
					setDescription("");
					setEnabled(true);
					setInterval(60);
					setEsConfigId("");
					setChannelIds([]);
					setLarkWebhook("");
					setQueries("[]");
				}
			})
			.catch((e: unknown) =>
				toast({ kind: "err", message: errMsg(e, i18nT("toast.loadFailed")) }),
			)
			.finally(() => {
				if (alive) setLoading(false);
			});
		return () => {
			alive = false;
		};
	}, [open, isEdit, ruleId]);

	function collectPayload() {
		if (!name.trim()) throw new Error(i18nT("validate.ruleName"));
		if (!indexPattern.trim()) throw new Error(i18nT("validate.indexPattern"));
		if (channelIds.length === 0 && !larkWebhook.trim()) {
			throw new Error(i18nT("elk.rule.channelOrWebhook"));
		}
		return {
			name,
			index_pattern: indexPattern,
			description,
			enabled,
			interval,
			es_config_id: esConfigId ? Number(esConfigId) : undefined,
			channel_ids: channelIds.map(Number),
			lark_webhook: channelIds.length > 0 ? "" : larkWebhook,
			queries: parseQueries(queries),
		};
	}

	async function onSave(e: SubmitEvent) {
		e.preventDefault();
		setBusy(true);
		try {
			const body = collectPayload();
			if (isEdit) {
				await api(`/rules/${ruleId}`, {
					method: "PUT",
					body: JSON.stringify(body),
				});
				toast({ kind: "ok", message: i18nT("toast.updateOk") });
			} else {
				await api("/rules", { method: "POST", body: JSON.stringify(body) });
				toast({ kind: "ok", message: i18nT("toast.createOk") });
			}
			onOpenChange(false);
		} catch (ex: unknown) {
			toast({ kind: "err", message: errMsg(ex, i18nT("toast.saveFailed")) });
		} finally {
			setBusy(false);
		}
	}

	function formatQueries() {
		try {
			setQueries(JSON.stringify(JSON.parse(queries), null, 2));
			toast({ kind: "ok", message: i18nT("toast.formatOk") });
		} catch (e: unknown) {
			toast({
				kind: "err",
				message: i18nT("tpl.e5381be2d4", { p0: errMsg(e) }),
			});
		}
	}

	async function handleTest() {
		setTesting(true);
		try {
			const body = collectPayload();
			const res = await api<RuleTestResult>("/rules/test", {
				method: "POST",
				body: JSON.stringify(body),
			});
			setTestResult(res);
			setTestHits(extractHitKeywords(body.queries));
			setTestOpen(true);
			if (res.success) {
				toast({
					kind: "ok",
					message: i18nT("tpl.2d9c845a97", { p0: res.data?.count ?? 0 }),
				});
			} else {
				toast({
					kind: "err",
					message: res.error || i18nT("action.testFailed"),
				});
			}
		} catch (e: unknown) {
			toast({ kind: "err", message: errMsg(e, i18nT("action.testFailed")) });
		} finally {
			setTesting(false);
		}
	}

	return (
		<>
			<Modal
				open={open}
				title={isEdit ? i18nT("action.editRule") : i18nT("action.newRule")}
				onClose={() => !busy && onOpenChange(false)}
				size="xl"
				footer={
					<ModalFooter
						formId="kkelk-rule-form"
						onCancel={() => onOpenChange(false)}
						submitLabel={i18nT("action.save")}
						loading={busy}
						leading={
							<Button
								type="button"
								variant="secondary"
								onClick={() => void handleTest()}
								disabled={loading || busy || testing}
							>
								{testing ? i18nT("action.testing") : i18nT("action.testRule")}
							</Button>
						}
					/>
				}
			>
				{loading ? (
					<p className="loading">{i18nT("common.loading")}</p>
				) : (
					<form id="kkelk-rule-form" className="form-stack" onSubmit={onSave}>
						<Input
							label={i18nT("field.name")}
							value={name}
							onChange={(e) => setName(e.target.value)}
							required
							placeholder={i18nT("rule.nginxError")}
						/>
						<Input
							label={i18nT("field.index")}
							value={indexPattern}
							onChange={(e) => setIndexPattern(e.target.value)}
							required
							placeholder="prod-nginx-access-*-*-*"
						/>
						<Textarea
							label={i18nT("field.description")}
							value={description}
							onChange={(e) => setDescription(e.target.value)}
							rows={2}
							placeholder={i18nT("common.optional")}
						/>
						<div className="cleanup-row">
							<Toggle
								label={i18nT("action.enable")}
								checked={enabled}
								onChange={(e) => setEnabled(e.target.checked)}
							/>
							<Input
								label={i18nT("field.intervalSec")}
								type="number"
								min={10}
								value={interval}
								onChange={(e) => setInterval(Number(e.target.value))}
								required
							/>
						</div>
						<Select
							label={i18nT("nav.sources")}
							value={esConfigId}
							onChange={(e) => setEsConfigId(e.target.value)}
						>
							<option value="">{i18nT("u.b4dd8debed")}</option>
							{esConfigs
								.filter((c) => c.enabled)
								.map((c) => (
									<option key={c.id} value={c.id}>
										{c.name}
										{c.is_default ? i18nT("u.a0f74e32e9") : ""}
									</option>
								))}
						</Select>
						<MultiSelect
							label={i18nT("nav.channels")}
							hint={i18nT("elk.rule.channelsHint")}
							value={channelIds}
							onChange={(next) => {
								setChannelIds(next);
								if (next.length > 0) setLarkWebhook("");
							}}
							options={channels
								.filter((c) => c.enabled || channelIds.includes(String(c.id)))
								.map((c) => ({
									value: String(c.id),
									label: `${c.name}${c.is_default ? i18nT("u.a0f74e32e9") : ""}`,
									meta: i18nT(
										c.type === "teams"
											? "elk.channel.teams"
											: "elk.channel.lark",
									),
								}))}
						/>
						{channelIds.length === 0 ? (
							<Input
								label="Webhook"
								value={larkWebhook}
								onChange={(e) => setLarkWebhook(e.target.value)}
								placeholder={i18nT("field.larkTeamsUrl")}
								required
							/>
						) : null}
						<div>
							<div className="toolbar" style={{ marginBottom: 6 }}>
								<span>{i18nT("u.d798f65f80")}</span>
								<button
									type="button"
									className="btn btn-sm btn-ghost"
									onClick={formatQueries}
								>
									{i18nT("u.7cc2d4ca96")}
								</button>
							</div>
							<Textarea
								value={queries}
								onChange={(e) => setQueries(e.target.value)}
								rows={8}
								required
								style={{
									fontFamily:
										"ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace",
								}}
							/>
						</div>
						<div className="query-templates">
							{queryTemplates().map((tpl) => (
								<button
									key={tpl.label}
									type="button"
									className="btn btn-sm btn-ghost"
									onClick={() => setQueries(tpl.value)}
								>
									{tpl.label}
								</button>
							))}
						</div>
						<Collapsible title={i18nT("hint.operators")}>
							<p className="muted">
								{i18nT("u.1ec8c3e812")}
								<code>=</code> <code>!=</code> <code>&gt;</code>{" "}
								<code>&gt;=</code> <code>&lt;</code> <code>&lt;=</code>
								<br />
								{i18nT("u.969ef849d7")}
								<code>contains</code> <code>not_contains</code>{" "}
								<code>exists</code>
							</p>
						</Collapsible>
					</form>
				)}
			</Modal>

			<Modal
				open={testOpen}
				title={i18nT("field.testResult")}
				onClose={() => setTestOpen(false)}
				size="xl"
				footer={
					<ModalFooter
						onCancel={() => setTestOpen(false)}
						cancelLabel={i18nT("common.close")}
					/>
				}
			>
				{testResult &&
					(testResult.success ? (
						<>
							<div className="detail-grid">
								<div>
									<div className="muted">{i18nT("u.8472f23b6f")}</div>
									<div style={{ fontSize: "1.6rem", fontWeight: 700 }}>
										{testResult.data?.count ?? 0}
									</div>
								</div>
								<div>
									<div className="muted">{i18nT("field.timeRange")}</div>
									<div>
										{testResult.data?.time_range.from}
										<br />~ {testResult.data?.time_range.to}
									</div>
								</div>
							</div>
							{(testResult.data?.logs?.length ?? 0) > 0 && (
								<div>
									<div className="muted">{i18nT("u.2bb30fe541")}</div>
									{testResult.data!.logs.slice(0, 10).map((log, idx) => {
										const msg =
											typeof log?.message === "string" ? log.message : "";
										return (
											<div key={idx} className="cleanup-last">
												<div className="toolbar">
													<span className="muted">#{idx + 1}</span>
													{log?.["@timestamp"] ? (
														<span className="muted">
															{String(log["@timestamp"])}
														</span>
													) : null}
												</div>
												{msg ? (
													<>
														<div
															style={{
																fontFamily:
																	"ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace",
																fontSize: 12,
																lineHeight: 1.6,
															}}
														>
															{highlightText(msg, testHits)}
														</div>
														<details>
															<summary className="muted">
																{i18nT("u.e542ba8dfb")}
															</summary>
															<pre
																className="app-code-block"
																style={{ maxHeight: 260 }}
															>
																{JSON.stringify(log, null, 2)}
															</pre>
														</details>
													</>
												) : (
													<pre
														className="app-code-block"
														style={{ maxHeight: 260 }}
													>
														{JSON.stringify(log, null, 2)}
													</pre>
												)}
											</div>
										);
									})}
								</div>
							)}
						</>
					) : (
						<AlertError text={testResult.error || i18nT("action.testFailed")} />
					))}
			</Modal>
		</>
	);
}

function AlertError({ text }: { text: string }) {
	return <div className="alert alert-error">{text}</div>;
}
