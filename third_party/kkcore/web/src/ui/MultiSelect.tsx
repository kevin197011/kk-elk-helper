// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import {
	KeyboardEvent,
	ReactNode,
	useEffect,
	useId,
	useLayoutEffect,
	useMemo,
	useRef,
	useState,
} from "react";
import { createPortal } from "react-dom";
import { t } from "../i18n";

export type MultiSelectOption = {
	value: string;
	label: ReactNode;
	/** secondary text inside chip (e.g. code) */
	meta?: ReactNode;
	disabled?: boolean;
};

export type MultiSelectProps = {
	label?: string;
	hint?: string;
	error?: string;
	options: MultiSelectOption[];
	value: string[];
	onChange: (next: string[]) => void;
	/** values that cannot be removed */
	lockedValues?: string[];
	placeholder?: string;
	emptyHint?: string;
	disabled?: boolean;
	className?: string;
	id?: string;
	/** Combobox picker (type to filter; optional remote). Default: native select. */
	searchable?: boolean;
	/** Remote search while typing (searchable only). Empty string is NOT emitted on open. */
	onQueryChange?: (query: string) => void;
	queryDebounceMs?: number;
	loading?: boolean;
};

function optionText(o: MultiSelectOption): string {
	const label = typeof o.label === "string" ? o.label : o.value;
	const meta = typeof o.meta === "string" ? ` ${o.meta}` : "";
	return `${label}${meta}`;
}

/** Chip list + picker (native select or searchable combobox). Domain-agnostic. */
export function MultiSelect({
	label,
	hint,
	error,
	options,
	value,
	onChange,
	lockedValues = [],
	placeholder,
	emptyHint,
	disabled,
	className = "",
	id,
	searchable = false,
	onQueryChange,
	queryDebounceMs = 280,
	loading,
}: MultiSelectProps) {
	const autoId = useId();
	const fieldId = id || autoId;
	const listId = `${fieldId}-list`;
	const [picker, setPicker] = useState("");
	const addPlaceholder = placeholder ?? t("multi.add");
	const noOptions = emptyHint ?? t("multi.none");

	if (!searchable && options.length === 0) {
		return (
			<div className={`field ${className}`.trim()}>
				{label && <label>{label}</label>}
				<p className="field-hint">{noOptions}</p>
			</div>
		);
	}

	const selected = options.filter((o) => value.includes(o.value));
	const available = options.filter((o) => !value.includes(o.value) && !o.disabled);

	function add(v: string) {
		if (!v || value.includes(v)) return;
		onChange([...value, v]);
		setPicker("");
	}

	function remove(v: string) {
		if (lockedValues.includes(v) || disabled) return;
		onChange(value.filter((x) => x !== v));
	}

	return (
		<div className={`field multi-select ${className}`.trim()}>
			{label && <label htmlFor={fieldId}>{label}</label>}
			<div className="multi-select-box">
				{selected.length > 0 ? (
					<div className="multi-select-chips">
						{selected.map((o) => {
							const locked = lockedValues.includes(o.value);
							return (
								<span key={o.value} className={`multi-select-chip${locked ? " locked" : ""}`}>
									<span className="multi-select-chip-label">{o.label}</span>
									{o.meta != null && <span className="multi-select-chip-meta">{o.meta}</span>}
									{locked ? (
										<span className="multi-select-chip-lock" title={t("multi.lockedTitle")}>
											{t("multi.locked")}
										</span>
									) : (
										<button
											type="button"
											className="multi-select-remove"
											disabled={disabled}
											onClick={() => remove(o.value)}
											aria-label={t("tpl.removeNamed", {
												p0: typeof o.label === "string" ? o.label : o.value,
											})}
										>
											×
										</button>
									)}
								</span>
							);
						})}
					</div>
				) : (
					<p className="multi-select-empty">{t("multi.noneSelected")}</p>
				)}
				{searchable ? (
					<SearchablePicker
						fieldId={fieldId}
						listId={listId}
						available={available}
						placeholder={addPlaceholder}
						disabled={disabled}
						error={error}
						loading={loading}
						onQueryChange={onQueryChange}
						queryDebounceMs={queryDebounceMs}
						onPick={add}
						emptyListHint={noOptions}
					/>
				) : available.length > 0 ? (
					<select
						id={fieldId}
						className="multi-select-picker"
						value={picker}
						disabled={disabled}
						aria-invalid={error ? true : undefined}
						onChange={(e) => {
							const v = e.target.value;
							if (v) add(v);
							else setPicker("");
						}}
					>
						<option value="">{addPlaceholder}</option>
						{available.map((o) => (
							<option key={o.value} value={o.value}>
								{typeof o.label === "string" ? o.label : o.value}
								{o.meta != null && typeof o.meta === "string" ? ` (${o.meta})` : ""}
							</option>
						))}
					</select>
				) : selected.length > 0 ? (
					<p className="multi-select-done">{t("multi.allAdded")}</p>
				) : null}
			</div>
			{error ? (
				<span className="field-error" role="alert">
					{error}
				</span>
			) : (
				hint && <span className="field-hint">{hint}</span>
			)}
		</div>
	);
}

function SearchablePicker({
	fieldId,
	listId,
	available,
	placeholder,
	disabled,
	error,
	loading,
	onQueryChange,
	queryDebounceMs,
	onPick,
	emptyListHint,
}: {
	fieldId: string;
	listId: string;
	available: MultiSelectOption[];
	placeholder: string;
	disabled?: boolean;
	error?: string;
	loading?: boolean;
	onQueryChange?: (query: string) => void;
	queryDebounceMs: number;
	onPick: (value: string) => void;
	emptyListHint: string;
}) {
	const rootRef = useRef<HTMLDivElement>(null);
	const controlRef = useRef<HTMLDivElement>(null);
	const inputRef = useRef<HTMLInputElement>(null);
	const onQueryRef = useRef(onQueryChange);
	const lastRemoteQ = useRef<string | null>(null);
	const [open, setOpen] = useState(false);
	const [filtering, setFiltering] = useState(false);
	const [query, setQuery] = useState("");
	const [highlight, setHighlight] = useState(0);
	const [menuBox, setMenuBox] = useState<{ top: number; left: number; width: number } | null>(null);

	onQueryRef.current = onQueryChange;

	function updateMenuBox() {
		const el = controlRef.current ?? rootRef.current;
		if (!el) return;
		const r = el.getBoundingClientRect();
		const pad = 12;
		const maxW = Math.max(200, window.innerWidth - r.left - pad);
		const width = Math.min(Math.max(r.width, 280), Math.min(560, maxW));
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
		const timer = window.setTimeout(() => {
			if (lastRemoteQ.current === q) return;
			lastRemoteQ.current = q;
			onQueryRef.current?.(q);
		}, queryDebounceMs);
		return () => window.clearTimeout(timer);
	}, [query, open, filtering, queryDebounceMs]);

	useEffect(() => {
		if (!open) return;
		// Capture phase: Modal dialog stopPropagation on bubble would otherwise
		// block outside-click close for pickers inside modals.
		function onDoc(e: MouseEvent) {
			const node = e.target as Node;
			if (rootRef.current?.contains(node)) return;
			if (document.getElementById(listId)?.contains(node)) return;
			closeList();
			inputRef.current?.blur();
		}
		document.addEventListener("mousedown", onDoc, true);
		return () => document.removeEventListener("mousedown", onDoc, true);
	}, [open, listId]);

	const filtered = useMemo(() => {
		if (!filtering) return available;
		const q = query.trim().toLowerCase();
		if (!q) return available;
		return available.filter((o) => optionText(o).toLowerCase().includes(q));
	}, [available, query, filtering]);

	useEffect(() => {
		setHighlight(0);
	}, [filtered.length, query, filtering]);

	function pick(next: string) {
		onPick(next);
		setFiltering(true);
		setQuery("");
		lastRemoteQ.current = null;
		// Keep open so operators can add several tickets quickly.
		setOpen(true);
		inputRef.current?.focus();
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
			inputRef.current?.blur();
			return;
		}
		if (e.key === "Enter") {
			e.preventDefault();
			const hit = filtered[highlight];
			if (hit) pick(hit.value);
		}
	}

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
									: filtering && query.trim()
										? t("select.noMatch")
										: emptyListHint}
							</li>
						) : (
							filtered.map((o, i) => (
								<li key={o.value} role="option" aria-selected={false}>
									<button
										type="button"
										className={`searchable-select-option${i === highlight ? " active" : ""}`}
										title={optionText(o)}
										onMouseEnter={() => setHighlight(i)}
										onMouseDown={(e) => e.preventDefault()}
										onClick={() => pick(o.value)}
									>
										{typeof o.label === "string" ? o.label : o.value}
										{o.meta != null && typeof o.meta === "string" ? (
											<span className="multi-select-option-meta"> {o.meta}</span>
										) : null}
									</button>
								</li>
							))
						)}
					</ul>,
					document.body,
				)
			: null;

	return (
		<div className="multi-select-search" ref={rootRef}>
			<div className="searchable-select-control" ref={controlRef}>
				<input
					ref={inputRef}
					id={fieldId}
					role="combobox"
					aria-expanded={open}
					aria-controls={listId}
					aria-autocomplete="list"
					aria-invalid={error ? true : undefined}
					autoComplete="off"
					disabled={disabled}
					placeholder={placeholder}
					value={open && filtering ? query : ""}
					onChange={(e) => {
						setFiltering(true);
						setQuery(e.target.value);
						setOpen(true);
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
						// preventDefault keeps focus races from re-opening via onFocus.
						e.preventDefault();
						if (disabled) return;
						if (open) {
							closeList();
							inputRef.current?.blur();
						} else {
							openList();
							inputRef.current?.focus();
						}
					}}
				>
					{loading ? <span className="searchable-select-spinner" aria-hidden /> : "▾"}
				</button>
			</div>
			{menu}
		</div>
	);
}
