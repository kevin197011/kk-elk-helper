// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { ChangeEvent, DragEvent, ReactNode, useId, useRef, useState } from "react";
import { t } from "../i18n";

export type FileDropProps = {
	/** called with selected FileList (may be empty after clear) */
	onFiles: (files: File[]) => void;
	accept?: string;
	multiple?: boolean;
	disabled?: boolean;
	label?: string;
	hint?: string;
	/** replace default drop-zone body */
	children?: ReactNode;
	className?: string;
	id?: string;
};

/** Styled file picker + drag-and-drop. Does not upload — parent owns the transfer. */
export function FileDrop({
	onFiles,
	accept,
	multiple,
	disabled,
	label,
	hint,
	children,
	className = "",
	id,
}: FileDropProps) {
	const autoId = useId();
	const inputId = id || autoId;
	const inputRef = useRef<HTMLInputElement>(null);
	const [dragging, setDragging] = useState(false);
	const dropHint = hint ?? t("file.dropHint");

	function emit(list: FileList | null) {
		onFiles(list ? Array.from(list) : []);
	}

	function onChange(e: ChangeEvent<HTMLInputElement>) {
		emit(e.target.files);
		// allow re-selecting the same file
		e.target.value = "";
	}

	function onDrop(e: DragEvent) {
		e.preventDefault();
		setDragging(false);
		if (disabled) return;
		emit(e.dataTransfer.files);
	}

	return (
		<div className={`field ${className}`.trim()}>
			{label && <label htmlFor={inputId}>{label}</label>}
			<div
				className={`file-drop${dragging ? " dragging" : ""}${disabled ? " disabled" : ""}`}
				onDragEnter={(e) => {
					e.preventDefault();
					if (!disabled) setDragging(true);
				}}
				onDragOver={(e) => e.preventDefault()}
				onDragLeave={() => setDragging(false)}
				onDrop={onDrop}
				onClick={() => !disabled && inputRef.current?.click()}
				role="button"
				tabIndex={disabled ? -1 : 0}
				aria-disabled={disabled || undefined}
				onKeyDown={(e) => {
					if (disabled) return;
					if (e.key === "Enter" || e.key === " ") {
						e.preventDefault();
						inputRef.current?.click();
					}
				}}
			>
				<input
					ref={inputRef}
					id={inputId}
					type="file"
					accept={accept}
					multiple={multiple}
					disabled={disabled}
					className="sr-only"
					onChange={onChange}
				/>
				{children ?? <span className="file-drop-hint">{dropHint}</span>}
			</div>
		</div>
	);
}
