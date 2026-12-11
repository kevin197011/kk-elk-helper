// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import {
	InputHTMLAttributes,
	ReactNode,
	TextareaHTMLAttributes,
	useEffect,
	useRef,
	useState,
} from "react";
import { t } from "../i18n";

type Props = InputHTMLAttributes<HTMLInputElement> & {
	label?: string;
	hint?: string;
	error?: string;
	/** Password fields show a reveal toggle. Default true when type=password. */
	reveal?: boolean;
};

function EyeIcon({ off }: { off: boolean }) {
	if (off) {
		return (
			<svg
				viewBox="0 0 24 24"
				aria-hidden
				fill="none"
				stroke="currentColor"
				strokeWidth="2"
				strokeLinecap="round"
				strokeLinejoin="round"
			>
				<path d="M3 3l18 18" />
				<path d="M10.6 10.6a2 2 0 002.8 2.8" />
				<path d="M9.4 5.1A10.5 10.5 0 0112 5c7 0 10 7 10 7a17.9 17.9 0 01-3.2 4.4" />
				<path d="M6.7 6.7C3.1 8.8 2 12 2 12s3 7 10 7c1.7 0 3.2-.4 4.5-1" />
			</svg>
		);
	}
	return (
		<svg
			viewBox="0 0 24 24"
			aria-hidden
			fill="none"
			stroke="currentColor"
			strokeWidth="2"
			strokeLinecap="round"
			strokeLinejoin="round"
		>
			<path d="M2 12s3-7 10-7 10 7 10 7-3 7-10 7-10-7-10-7z" />
			<circle cx="12" cy="12" r="3" />
		</svg>
	);
}

export function Input({
	label,
	hint,
	error,
	className = "",
	id,
	type = "text",
	reveal = true,
	autoComplete,
	autoFocus,
	...rest
}: Props) {
	const inputId = id || label?.toLowerCase().replace(/\s+/g, "-");
	const errorId = inputId ? `${inputId}-error` : undefined;
	const hintId = inputId ? `${inputId}-hint` : undefined;
	const describedBy = error && errorId ? errorId : !error && hint && hintId ? hintId : undefined;
	const isPassword = type === "password";
	const [visible, setVisible] = useState(false);
	const inputType = isPassword && reveal ? (visible ? "text" : "password") : type;
	// Verification code: caret jumps into this box when it appears. autoFocus={false} opts out.
	const codeLock = autoComplete === "one-time-code" && autoFocus !== false;
	const nodeRef = useRef<HTMLInputElement>(null);
	useEffect(() => {
		if (!codeLock) return;
		const el = nodeRef.current;
		if (!el) return;
		const place = () => el.focus();
		place();
		const id = window.setTimeout(place, 0);
		return () => window.clearTimeout(id);
	}, [codeLock]);
	const inputEl = (
		<input
			ref={nodeRef}
			id={inputId}
			type={inputType}
			className={error ? "input-error" : ""}
			aria-invalid={error ? true : undefined}
			aria-describedby={describedBy}
			autoComplete={autoComplete}
			autoFocus={codeLock || autoFocus}
			{...rest}
		/>
	);
	return (
		<div className={`field${codeLock ? " field-code-lock" : ""} ${className}`.trim()}>
			{label && <label htmlFor={inputId}>{label}</label>}
			{isPassword && reveal ? (
				<div className="password-field">
					{inputEl}
					<button
						type="button"
						className="password-toggle"
						aria-label={visible ? t("password.hide") : t("password.show")}
						aria-pressed={visible}
						onClick={() => setVisible((v) => !v)}
					>
						<EyeIcon off={visible} />
					</button>
				</div>
			) : (
				inputEl
			)}
			{error && (
				<span id={errorId} className="field-error" role="alert">
					{error}
				</span>
			)}
			{hint && !error && (
				<span id={hintId} className="field-hint">
					{hint}
				</span>
			)}
		</div>
	);
}

export function Textarea({
	label,
	hint,
	error,
	className = "",
	id,
	...rest
}: TextareaHTMLAttributes<HTMLTextAreaElement> & {
	label?: string;
	hint?: string;
	error?: string;
}) {
	const inputId = id || label?.toLowerCase().replace(/\s+/g, "-");
	const errorId = inputId ? `${inputId}-error` : undefined;
	const hintId = inputId ? `${inputId}-hint` : undefined;
	const describedBy = error && errorId ? errorId : !error && hint && hintId ? hintId : undefined;
	return (
		<div className={`field ${className}`.trim()}>
			{label && <label htmlFor={inputId}>{label}</label>}
			<textarea
				id={inputId}
				className={error ? "input-error" : ""}
				aria-invalid={error ? true : undefined}
				aria-describedby={describedBy}
				{...rest}
			/>
			{error && (
				<span id={errorId} className="field-error" role="alert">
					{error}
				</span>
			)}
			{hint && !error && (
				<span id={hintId} className="field-hint">
					{hint}
				</span>
			)}
		</div>
	);
}

export function Select({
	label,
	hint,
	error,
	children,
	className = "",
	id,
	...rest
}: React.SelectHTMLAttributes<HTMLSelectElement> & {
	label?: string;
	hint?: string;
	error?: string;
	children: ReactNode;
}) {
	const selectId = id || label?.toLowerCase().replace(/\s+/g, "-");
	const errorId = selectId ? `${selectId}-error` : undefined;
	const hintId = selectId ? `${selectId}-hint` : undefined;
	const describedBy = error && errorId ? errorId : !error && hint && hintId ? hintId : undefined;
	return (
		<div className={`field ${className}`.trim()}>
			{label && <label htmlFor={selectId}>{label}</label>}
			<div className="select-wrap">
				<select
					id={selectId}
					aria-invalid={error ? true : undefined}
					aria-describedby={describedBy}
					className={error ? "input-error" : undefined}
					{...rest}
				>
					{children}
				</select>
			</div>
			{error && (
				<span id={errorId} className="field-error" role="alert">
					{error}
				</span>
			)}
			{hint && !error && (
				<span id={hintId} className="field-hint">
					{hint}
				</span>
			)}
		</div>
	);
}
