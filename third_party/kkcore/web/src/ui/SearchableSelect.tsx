// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import {
	useEffect,
	useId,
	useLayoutEffect,
	useMemo,
	useRef,
	useState,
	type KeyboardEvent,
	type ReactNode,
} from "react";
import { createPortal } from "react-dom";
import { t } from "../i18n";

export type SearchableOption = { value: string; label?: string };

export type SearchableSelectProps = {
	label?: string;
	hint?: string;
	error?: string;
	value: string;
	onChange: (value: string) => void;
	options: Array<string | SearchableOption>;
	disabled?: boolean;
	placeholder?: string;
	loading?: boolean;
	/**
	 * Remote search while typing. Empty string is NOT emitted on open —
	 * parent should load the initial list itself.
	 */
	onQueryChange?: (query: string) => void;
	queryDebounceMs?: number;
	allowCustom?: boolean;
	className?: string;
	id?: string;
	trailing?: ReactNode;
};

function normalizeOptions(options: Array<string | SearchableOption>): SearchableOption[] {
	return options.map((o) =>
		typeof o === "string" ? { value: o, label: o } : { value: o.value, label: o.label ?? o.value },
	);
}

export function SearchableSelect({
	label,
	hint,
	error,
	value,
	onChange,
	options,
	disabled,
	placeholder,
	loading,
	onQueryChange,
	queryDebounceMs = 280,
	allowCustom = true,
	className = "",
	id,
	trailing,
}: SearchableSelectProps) {
	const autoId = useId();
	const fieldId = id || autoId;
	const listId = `${fieldId}-list`;
	const errorId = `${fieldId}-error`;
	const hintId = `${fieldId}-hint`;
	const rootRef = useRef<HTMLDivElement>(null);
	const controlRef = useRef<HTMLDivElement>(null);
	const inputRef = useRef<HTMLInputElement>(null);
	const onQueryRef = useRef(onQueryChange);
	const lastRemoteQ = useRef<string | null>(null);
	const [open, setOpen] = useState(false);
	const [filtering, setFiltering] = useState(false);
	const [query, setQuery] = useState("");
	const [highlight, setHighlight] = useState(0);
	const [menuBox, setMenuBox] = useState<{
		top: number;
		left: number;
		width: number;
	} | null>(null);

	onQueryRef.current = onQueryChange;
	const normalized = useMemo(() => normalizeOptions(options), [options]);

	function updateMenuBox() {
		const el = controlRef.current ?? rootRef.current;
		if (!el) return;
		const r = el.getBoundingClientRect();
		const pad = 12;
		const maxW = Math.max(200, window.innerWidth - r.left - pad);
		// Prefer room for long Harbor tags; never narrower than the control.
		const width = Math.min(Math.max(r.width, 360), Math.min(560, maxW));
		let left = r.left;
		if (left + width > window.innerWidth - pad) {
			left = Math.max(pad, window.innerWidth - pad - width);
		}
		setMenuBox({ top: r.bottom + 4, left, width });
	}

	function openList() {
		if (disabled) return;
		setFiltering(false);
		setQuery("");
		lastRemoteQ.current = null;
		setOpen(true);
	}

	function closeList() {
		setOpen(false);
		setFiltering(false);
		setQuery("");
		setMenuBox(null);
		lastRemoteQ.current = null;
	}

	useLayoutEffect(() => {
		if (!open) return;
		updateMenuBox();
		function onReposition() {
			updateMenuBox();
		}
		window.addEventListener("resize", onReposition);
		window.addEventListener("scroll", onReposition, true);
		return () => {
			window.removeEventListener("resize", onReposition);
			window.removeEventListener("scroll", onReposition, true);
		};
	}, [open]);

	useEffect(() => {
		if (!open || !filtering) return;
		const q = query.trim();
		const t = window.setTimeout(() => {
			if (lastRemoteQ.current === q) return;
			lastRemoteQ.current = q;
			onQueryRef.current?.(q);
		}, queryDebounceMs);
		return () => window.clearTimeout(t);
	}, [query, open, filtering, queryDebounceMs]);

	useEffect(() => {
		if (!open) return;
		// Capture phase: Modal dialog stopPropagation on bubble would otherwise
		// block outside-click close for pickers inside modals.
		function onDoc(e: MouseEvent) {
			const t = e.target as Node;
			if (rootRef.current?.contains(t)) return;
			if (document.getElementById(listId)?.contains(t)) return;
			closeList();
		}
		document.addEventListener("mousedown", onDoc, true);
		return () => document.removeEventListener("mousedown", onDoc, true);
	}, [open, listId]);

	const filtered = useMemo(() => {
		if (!filtering) return normalized;
		const q = query.trim().toLowerCase();
		if (!q) return normalized;
		return normalized.filter(
			(o) => o.value.toLowerCase().includes(q) || (o.label ?? "").toLowerCase().includes(q),
		);
	}, [normalized, query, filtering]);

	useEffect(() => {
		setHighlight(0);
	}, [filtered.length, query, filtering]);

	function pick(next: string) {
		onChange(next);
		closeList();
		inputRef.current?.blur();
	}

	function onKeyDown(e: KeyboardEvent<HTMLInputElement>) {
		if (e.key === "ArrowDown") {
			e.preventDefault();
			if (!open) openList();
			setHighlight((h) => Math.min(h + 1, Math.max(filtered.length - 1, 0)));
			return;
		}
		if (e.key === "ArrowUp") {
			e.preventDefault();
			setHighlight((h) => Math.max(h - 1, 0));
			return;
		}
		if (e.key === "Escape") {
			e.preventDefault();
			e.stopPropagation();
			closeList();
			return;
		}
		if (e.key === "Enter") {
			e.preventDefault();
			const hit = filtered[highlight];
			if (hit) {
				pick(hit.value);
				return;
			}
			const typed = (filtering ? query : value).trim();
			if (allowCustom && typed) pick(typed);
		}
	}

	const inputValue = open && filtering ? query : value;
	const describedBy = error ? errorId : hint ? hintId : undefined;

	const menu =
		open && !disabled && menuBox
			? createPortal(
					<ul
						id={listId}
						role="listbox"
						className="searchable-select-list"
						style={{
							top: menuBox.top,
							left: menuBox.left,
							width: menuBox.width,
						}}
					>
						{filtered.length === 0 ? (
							<li className="searchable-select-empty">
								{loading
									? t("common.loading")
									: allowCustom && filtering && query.trim()
										? t("tpl.useQuoted", { p0: query.trim() })
										: t("select.noMatch")}
							</li>
						) : (
							filtered.map((o, i) => (
								<li key={o.value} role="option" aria-selected={o.value === value}>
									<button
										type="button"
										className={`searchable-select-option${i === highlight ? " active" : ""}${o.value === value ? " selected" : ""}`}
										title={o.label ?? o.value}
										onMouseEnter={() => setHighlight(i)}
										onMouseDown={(e) => e.preventDefault()}
										onClick={() => pick(o.value)}
									>
										{o.label ?? o.value}
									</button>
								</li>
							))
						)}
					</ul>,
					document.body,
				)
			: null;

	return (
		<div className={`field searchable-select ${className}`.trim()} ref={rootRef}>
			{label && <label htmlFor={fieldId}>{label}</label>}
			<div className="searchable-select-row">
				<div className="searchable-select-control" ref={controlRef}>
					<input
						ref={inputRef}
						id={fieldId}
						role="combobox"
						aria-expanded={open}
						aria-controls={listId}
						aria-autocomplete="list"
						aria-invalid={error ? true : undefined}
						aria-describedby={describedBy}
						autoComplete="off"
						disabled={disabled}
						placeholder={placeholder}
						title={inputValue || undefined}
						className={error ? "input-error" : undefined}
						value={inputValue}
						onChange={(e) => {
							const next = e.target.value;
							setFiltering(true);
							setQuery(next);
							setOpen(true);
							if (allowCustom) onChange(next);
						}}
						onFocus={() => openList()}
						onKeyDown={onKeyDown}
					/>
					<button
						type="button"
						className="searchable-select-chevron"
						tabIndex={-1}
						disabled={disabled}
						aria-label={open ? t("select.collapseOptions") : t("select.expandOptions")}
						onMouseDown={(e) => {
							e.preventDefault();
							if (disabled) return;
							if (open) closeList();
							else openList();
						}}
					>
						{loading ? <span className="searchable-select-spinner" aria-hidden /> : "▾"}
					</button>
				</div>
				{trailing ? <div className="searchable-select-trailing">{trailing}</div> : null}
			</div>
			{menu}
			{error ? (
				<span id={errorId} className="field-error" role="alert">
					{error}
				</span>
			) : (
				hint && (
					<span id={hintId} className="field-hint">
						{hint}
					</span>
				)
			)}
		</div>
	);
}
