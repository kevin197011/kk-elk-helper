// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { t } from "../i18n";
import { ReactNode } from "react";
import { Button } from "./Button";
import { Modal } from "./Modal";
import { ModalCallout } from "./ModalCallout";

type Props = {
	open: boolean;
	title: string;
	description: ReactNode;
	detail?: ReactNode;
	confirmLabel?: string;
	cancelLabel?: string;
	tone?: "danger" | "warning" | "info";
	loading?: boolean;
	onConfirm: () => void;
	onClose: () => void;
};

export function ConfirmDialog({
	open,
	title,
	description,
	detail,
	confirmLabel = t("common.confirm"),
	cancelLabel = t("common.cancel"),
	tone = "warning",
	loading,
	onConfirm,
	onClose,
}: Props) {
	const calloutTone = tone === "danger" ? "danger" : tone === "info" ? "info" : "warning";
	return (
		<Modal
			open={open}
			title={title}
			onClose={onClose}
			size="sm"
			footer={
				<div className="modal-footer">
					<Button type="button" variant="secondary" onClick={onClose} disabled={loading}>
						{cancelLabel}
					</Button>
					<Button
						type="button"
						variant={tone === "danger" ? "danger" : "primary"}
						onClick={onConfirm}
						disabled={loading}
					>
						{loading ? t("common.processing") : confirmLabel}
					</Button>
				</div>
			}
		>
			<ModalCallout tone={calloutTone}>
				<p className="modal-callout-text">{description}</p>
				{detail && <div className="modal-callout-detail">{detail}</div>}
			</ModalCallout>
		</Modal>
	);
}
