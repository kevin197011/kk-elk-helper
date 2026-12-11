// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { SubmitEvent, useEffect, useState } from "react";
import {
	Input,
	Modal,
	ModalFooter,
	Select,
	Textarea,
	Toggle,
	useFeedback,
	i18nT,
} from "@kkcore/web";
import { api } from "../lib/api";
import { errMsg } from "../lib/util";
import type { Channel, ChannelType } from "../lib/types";

export function ChannelEditDialog({
	open,
	onOpenChange,
	config,
	onSuccess,
}: {
	open: boolean;
	onOpenChange: (open: boolean) => void;
	config?: Channel | null;
	onSuccess?: () => void;
}) {
	const { toast } = useFeedback();
	const isEdit = !!config;
	const [busy, setBusy] = useState(false);
	const [name, setName] = useState("");
	const [type, setType] = useState<ChannelType | "">("");
	const [webhook, setWebhook] = useState("");
	const [description, setDescription] = useState("");
	const [enabled, setEnabled] = useState(true);
	const [isDefault, setIsDefault] = useState(false);

	useEffect(() => {
		if (!open) return;
		if (config) {
			setName(config.name);
			setType(config.type);
			setWebhook(config.webhook_url);
			setDescription(config.description || "");
			setEnabled(config.enabled);
			setIsDefault(config.is_default);
		} else {
			setName("");
			setType("");
			setWebhook("");
			setDescription("");
			setEnabled(true);
			setIsDefault(false);
		}
	}, [open, config]);

	async function onSave(e: SubmitEvent) {
		e.preventDefault();
		setBusy(true);
		const body = {
			name,
			type,
			webhook_url: webhook,
			description,
			enabled,
			is_default: isDefault,
		};
		try {
			if (isEdit && config) {
				await api(`/channels/${config.id}`, {
					method: "PUT",
					body: JSON.stringify(body),
				});
				toast({ kind: "ok", message: i18nT("toast.updateOk") });
			} else {
				await api("/channels", { method: "POST", body: JSON.stringify(body) });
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
			title={isEdit ? i18nT("action.editChannel") : i18nT("action.newChannel")}
			onClose={() => !busy && onOpenChange(false)}
			footer={
				<ModalFooter
					formId="kkelk-channel-form"
					onCancel={() => onOpenChange(false)}
					submitLabel={i18nT("action.save")}
					loading={busy}
				/>
			}
		>
			<form id="kkelk-channel-form" className="form-stack" onSubmit={onSave}>
				<Input
					label={i18nT("field.name")}
					value={name}
					onChange={(e) => setName(e.target.value)}
					required
					placeholder={i18nT("field.opsGroup")}
				/>
				<Select
					label={i18nT("field.type")}
					value={type}
					onChange={(e) => setType(e.target.value as ChannelType | "")}
				>
					<option value="">{i18nT("elk.channel.auto")}</option>
					<option value="lark">{i18nT("elk.channel.lark")}</option>
					<option value="teams">{i18nT("elk.channel.teams")}</option>
				</Select>
				<Input
					label="Webhook"
					value={webhook}
					onChange={(e) => setWebhook(e.target.value)}
					required
					placeholder={i18nT("field.larkTeamsUrlAuto")}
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
