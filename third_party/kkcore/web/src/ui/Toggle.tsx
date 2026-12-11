// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { forwardRef, type InputHTMLAttributes, type ReactNode, useId } from "react";

export type ToggleProps = Omit<InputHTMLAttributes<HTMLInputElement>, "type"> & {
	label?: ReactNode;
	hint?: ReactNode;
};

/** Switch-style boolean control (settings / enable flags). */
export function Toggle({ label, hint, className = "", id, ...rest }: ToggleProps) {
	const autoId = useId();
	const inputId = id ?? autoId;
	return (
		<label
			className={`settings-toggle${hint ? " settings-toggle-with-hint" : ""}${className ? ` ${className}` : ""}`}
		>
			<input id={inputId} type="checkbox" {...rest} />
			<span className="settings-toggle-track" aria-hidden />
			{(label != null || hint != null) && (
				<span className="settings-toggle-text">
					{label != null && <span className="settings-toggle-label">{label}</span>}
					{hint != null && <span className="settings-toggle-hint">{hint}</span>}
				</span>
			)}
		</label>
	);
}

export type CheckboxProps = Omit<InputHTMLAttributes<HTMLInputElement>, "type"> & {
	label?: ReactNode;
};

/** Compact custom checkbox with optional label. */
export const Checkbox = forwardRef<HTMLInputElement, CheckboxProps>(function Checkbox(
	{ label, className = "", id, ...rest },
	ref,
) {
	const autoId = useId();
	const inputId = id ?? autoId;
	return (
		<label className={`kk-checkbox${className ? ` ${className}` : ""}`}>
			<input id={inputId} ref={ref} type="checkbox" {...rest} />
			{label != null && <span className="kk-checkbox-label">{label}</span>}
		</label>
	);
});
