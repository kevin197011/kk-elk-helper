// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { t } from "../i18n";
import { ReactNode } from "react";
import { Button } from "./Button";

type BtnVariant = "primary" | "secondary" | "danger" | "ghost";

type Props = {
	onCancel: () => void;
	cancelLabel?: string;
	/** Default secondary. Use primary/ghost for single-action dismiss footers. */
	cancelVariant?: BtnVariant;
	/** Omit for close-only or leading+close footers. */
	submitLabel?: string;
	submitVariant?: "primary" | "danger";
	/** Non-form primary (e.g. Edit). Prefer formId for real submits. */
	onSubmit?: () => void;
	loading?: boolean;
	formId?: string;
	/** Optional actions on the left (e.g. Test) while cancel/submit stay right. */
	leading?: ReactNode;
};

export function ModalFooter({
	onCancel,
	cancelLabel = t("common.cancel"),
	cancelVariant = "secondary",
	submitLabel,
	submitVariant = "primary",
	onSubmit,
	loading,
	formId,
	leading,
}: Props) {
	return (
		<div className="modal-footer">
			{leading ? <div className="modal-footer-leading">{leading}</div> : null}
			<Button type="button" variant={cancelVariant} onClick={onCancel} disabled={loading}>
				{cancelLabel}
			</Button>
			{submitLabel ? (
				<Button
					type={onSubmit && !formId ? "button" : "submit"}
					variant={submitVariant}
					form={formId}
					disabled={loading}
					onClick={onSubmit && !formId ? onSubmit : undefined}
				>
					{loading ? t("common.processing") : submitLabel}
				</Button>
			) : null}
		</div>
	);
}

export function ModalActions({ children }: { children: ReactNode }) {
	return <div className="modal-footer">{children}</div>;
}
