// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { SubmitEvent, useState } from "react";
import { Button } from "./Button";
import { Input } from "./Input";
import { t } from "../i18n";
import { formatApiError } from "../trace";
import { Modal } from "./Modal";
import { ModalFooter } from "./ModalFooter";

export type ChangePasswordModalProps = {
	open: boolean;
	onClose: () => void;
	/** Submit current + new password to product API. */
	onSubmit: (currentPassword: string, newPassword: string) => Promise<void>;
	minLength?: number;
};

/** Shared change-password dialog — wire `onSubmit` to `POST /auth/change-password`. */
export function ChangePasswordModal({
	open,
	onClose,
	onSubmit,
	minLength = 6,
}: ChangePasswordModalProps) {
	const [err, setErr] = useState("");
	const [ok, setOk] = useState(false);
	const [loading, setLoading] = useState(false);

	function handleClose() {
		setErr("");
		setOk(false);
		onClose();
	}

	async function handleSubmit(e: SubmitEvent<HTMLFormElement>) {
		e.preventDefault();
		setErr("");
		setLoading(true);
		const fd = new FormData(e.currentTarget);
		const newPassword = String(fd.get("new_password") || "");
		const confirm = String(fd.get("confirm_password") || "");
		if (newPassword !== confirm) {
			setErr(t("auth.passwordMismatch"));
			setLoading(false);
			return;
		}
		try {
			await onSubmit(String(fd.get("current_password") || ""), newPassword);
			setOk(true);
			e.currentTarget.reset();
		} catch (ex: unknown) {
			setErr(formatApiError(ex) || t("auth.passwordFailed"));
		} finally {
			setLoading(false);
		}
	}

	return (
		<Modal
			open={open}
			onClose={handleClose}
			title={t("auth.changePassword")}
			size="sm"
			className="modal-change-password"
			footer={
				ok ? (
					<div className="modal-footer">
						<Button type="button" onClick={handleClose}>
							{t("common.close")}
						</Button>
					</div>
				) : (
					<ModalFooter
						formId="kk-change-password-form"
						onCancel={handleClose}
						submitLabel={t("common.save")}
						loading={loading}
					/>
				)
			}
		>
			{ok ? (
				<p>{t("auth.passwordUpdated")}</p>
			) : (
				<form
					id="kk-change-password-form"
					className="form-stack change-password-form"
					onSubmit={handleSubmit}
				>
					<Input
						id="kk-pw-current"
						label={t("auth.currentPassword")}
						name="current_password"
						type="password"
						required
						autoComplete="current-password"
						autoFocus
					/>
					<Input
						id="kk-pw-new"
						label={t("auth.newPassword")}
						name="new_password"
						type="password"
						required
						minLength={minLength}
						autoComplete="new-password"
						hint={t("auth.minLength", { n: minLength })}
					/>
					<Input
						id="kk-pw-confirm"
						label={t("auth.confirmPassword")}
						name="confirm_password"
						type="password"
						required
						minLength={minLength}
						autoComplete="new-password"
					/>
					{err ? <p className="login-error">{err}</p> : null}
				</form>
			)}
		</Modal>
	);
}

export type SsoPasswordHintModalProps = {
	open: boolean;
	onClose: () => void;
	issuer?: string;
};

/** Hint when SSO accounts have no local password. */
export function SsoPasswordHintModal({ open, onClose, issuer }: SsoPasswordHintModalProps) {
	return (
		<Modal
			open={open}
			onClose={onClose}
			title={t("auth.changePassword")}
			footer={
				<div className="modal-footer">
					{issuer ? (
						<a className="btn" href={issuer} target="_blank" rel="noreferrer">
							{t("auth.openSso")}
						</a>
					) : null}
					<Button type="button" variant="secondary" onClick={onClose}>
						{t("common.close")}
					</Button>
				</div>
			}
		>
			<p>{t("auth.ssoHint")}</p>
		</Modal>
	);
}
