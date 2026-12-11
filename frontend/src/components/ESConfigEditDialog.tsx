// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { SubmitEvent, useEffect, useState } from "react";
import {
	Input,
	Modal,
	ModalFooter,
	Textarea,
	Toggle,
	useFeedback,
	i18nT,
} from "@kkcore/web";
import { api } from "../lib/api";
import { errMsg } from "../lib/util";
import type { ESConfig } from "../lib/types";

export function ESConfigEditDialog({
	open,
	onOpenChange,
	config,
	onSuccess,
}: {
	open: boolean;
	onOpenChange: (open: boolean) => void;
	config?: ESConfig | null;
	onSuccess?: () => void;
}) {
	const { toast } = useFeedback();
	const isEdit = !!config;
	const [busy, setBusy] = useState(false);
	const [name, setName] = useState("");
	const [url, setUrl] = useState("");
	const [username, setUsername] = useState("");
	const [password, setPassword] = useState("");
	const [useSsl, setUseSsl] = useState(false);
	const [skipVerify, setSkipVerify] = useState(false);
	const [ca, setCa] = useState("");
	const [description, setDescription] = useState("");
	const [enabled, setEnabled] = useState(true);
	const [isDefault, setIsDefault] = useState(false);

	useEffect(() => {
		if (!open) return;
		if (config) {
			setName(config.name);
			setUrl(config.url);
			setUsername(config.username || "");
			setPassword("");
			setUseSsl(!!config.use_ssl);
			setSkipVerify(!!config.skip_verify);
			setCa("");
			setDescription(config.description || "");
			setEnabled(config.enabled);
			setIsDefault(config.is_default);
		} else {
			setName("");
			setUrl("");
			setUsername("");
			setPassword("");
			setUseSsl(false);
			setSkipVerify(false);
			setCa("");
			setDescription("");
			setEnabled(true);
			setIsDefault(false);
		}
	}, [open, config]);

	function onUrlChange(value: string) {
		setUrl(value);
		const v = value.trim().toLowerCase();
		if (v.includes("https://")) setUseSsl(true);
		else if (v.startsWith("http://") && !v.includes("https://"))
			setUseSsl(false);
	}

	async function onSave(e: SubmitEvent) {
		e.preventDefault();
		const urls = url
			.split(";")
			.map((u) => u.trim())
			.filter(Boolean);
		for (const u of urls) {
			if (!u.startsWith("http://") && !u.startsWith("https://")) {
				toast({ kind: "err", message: i18nT("tpl.08548cf152", { p0: u }) });
				return;
			}
		}
		setBusy(true);
		const body: Partial<ESConfig> = {
			name,
			url,
			username,
			password: isEdit && password === "" ? undefined : password || "",
			use_ssl: useSsl,
			skip_verify: skipVerify,
			ca_certificate: isEdit && ca === "" ? undefined : ca,
			description,
			enabled,
			is_default: isDefault,
		};
		try {
			if (isEdit && config) {
				await api(`/es-configs/${config.id}`, {
					method: "PUT",
					body: JSON.stringify(body),
				});
				toast({ kind: "ok", message: i18nT("toast.updateOk") });
			} else {
				await api("/es-configs", {
					method: "POST",
					body: JSON.stringify(body),
				});
				toast({ kind: "ok", message: i18nT("toast.createOk") });
			}
			onSuccess?.();
		} catch (ex: unknown) {
			toast({
				kind: "err",
				message: errMsg(
					ex,
					isEdit ? i18nT("toast.updateFailed") : i18nT("toast.createFailed"),
				),
			});
		} finally {
			setBusy(false);
		}
	}

	return (
		<Modal
			open={open}
			title={
				isEdit ? i18nT("action.editDatasource") : i18nT("action.newDatasource")
			}
			onClose={() => !busy && onOpenChange(false)}
			size="lg"
			footer={
				<ModalFooter
					formId="kkelk-es-form"
					onCancel={() => onOpenChange(false)}
					submitLabel={i18nT("action.save")}
					loading={busy}
				/>
			}
		>
			<form id="kkelk-es-form" className="form-stack" onSubmit={onSave}>
				<Input
					label={i18nT("field.name")}
					value={name}
					onChange={(e) => setName(e.target.value)}
					required
					placeholder={i18nT("env.prodEs")}
				/>
				<Textarea
					label={i18nT("field.address")}
					value={url}
					onChange={(e) => onUrlChange(e.target.value)}
					required
					rows={2}
					placeholder={i18nT("hint.esUrls")}
				/>
				<div className="cleanup-row">
					<Input
						label={i18nT("field.username")}
						value={username}
						onChange={(e) => setUsername(e.target.value)}
						placeholder={i18nT("common.optional")}
					/>
					<Input
						label={
							isEdit
								? i18nT("field.passwordLeaveBlank")
								: i18nT("field.password")
						}
						type="password"
						value={password}
						onChange={(e) => setPassword(e.target.value)}
						placeholder={isEdit ? "••••••••" : i18nT("common.optional")}
					/>
				</div>
				<details className="settings-advanced">
					<summary>{i18nT("u.99b807e36a")}</summary>
					<div className="form-stack" style={{ marginTop: "0.75rem" }}>
						<Toggle
							label={i18nT("settings.enableTls")}
							checked={useSsl}
							onChange={(e) => setUseSsl(e.target.checked)}
						/>
						{useSsl ? (
							<Toggle
								label={i18nT("settings.skipTlsVerify")}
								checked={skipVerify}
								onChange={(e) => setSkipVerify(e.target.checked)}
							/>
						) : null}
						{useSsl && !skipVerify ? (
							<Textarea
								label={i18nT("tpl.b1cb292648", {
									p0: isEdit ? i18nT("hint.leaveBlankKeepParen") : "",
								})}
								value={ca}
								onChange={(e) => setCa(e.target.value)}
								rows={3}
								placeholder={i18nT("field.pemOptional")}
							/>
						) : null}
					</div>
				</details>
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
					<Toggle
						label={i18nT("action.setDefault")}
						checked={isDefault}
						onChange={(e) => setIsDefault(e.target.checked)}
					/>
				</div>
			</form>
		</Modal>
	);
}
