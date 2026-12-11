// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

function SearchIcon() {
	return (
		<svg
			className="search-field-icon"
			viewBox="0 0 24 24"
			aria-hidden
			fill="none"
			stroke="currentColor"
			strokeWidth="2"
		>
			<circle cx="11" cy="11" r="7" />
			<path d="M20 20l-3.5-3.5" strokeLinecap="round" />
		</svg>
	);
}

/** Text filter. Uses the shared `.search-field` chrome, not a `.field` wrapper. */
export function SearchField({
	value,
	onChange,
	placeholder,
	className = "",
	"aria-label": ariaLabel,
	clearable = false,
	clearLabel,
}: {
	value: string;
	onChange: (value: string) => void;
	placeholder?: string;
	className?: string;
	"aria-label"?: string;
	/** Show an explicit clear control when value is non-empty (portal toolbars). */
	clearable?: boolean;
	clearLabel?: string;
}) {
	const showClear = clearable && value.length > 0;
	return (
		<div
			className={`search-field${showClear ? " has-clear" : ""}${className ? ` ${className}` : ""}`}
		>
			<SearchIcon />
			<input
				type="search"
				value={value}
				placeholder={placeholder}
				aria-label={ariaLabel}
				onChange={(e) => onChange(e.target.value)}
			/>
			{showClear ? (
				<button
					type="button"
					className="search-field-clear"
					aria-label={clearLabel || "Clear"}
					onClick={() => onChange("")}
				>
					×
				</button>
			) : null}
		</div>
	);
}
