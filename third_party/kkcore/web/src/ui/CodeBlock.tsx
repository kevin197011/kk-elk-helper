// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { ReactNode, useMemo, useState } from "react";
import { t } from "../i18n";

export type CodeBlockProps = {
	code: string;
	/** language label; "json" also pretty-prints valid JSON */
	lang?: string;
	title?: ReactNode;
	/** collapse beyond this many lines; 0 disables collapsing */
	maxLines?: number;
	copyable?: boolean;
	className?: string;
};

function prettyJson(code: string): string {
	try {
		return JSON.stringify(JSON.parse(code), null, 2);
	} catch {
		return code;
	}
}

export function CodeBlock({
	code,
	lang,
	title,
	maxLines = 20,
	copyable = true,
	className = "",
}: CodeBlockProps) {
	const [expanded, setExpanded] = useState(false);
	const [copied, setCopied] = useState(false);

	const text = useMemo(() => (lang === "json" ? prettyJson(code) : code), [code, lang]);
	const lines = useMemo(() => text.split("\n"), [text]);
	const canCollapse = maxLines > 0 && lines.length > maxLines;
	const shown = canCollapse && !expanded ? lines.slice(0, maxLines).join("\n") : text;

	async function copy() {
		try {
			await navigator.clipboard.writeText(text);
			setCopied(true);
			setTimeout(() => setCopied(false), 1500);
		} catch {
			// clipboard blocked (insecure context / denied) — leave the block selectable
		}
	}

	return (
		<div className={`code-block ${className}`.trim()}>
			{(title || lang || copyable) && (
				<div className="code-block-header">
					{title && <span className="code-block-title">{title}</span>}
					{lang && <span className="code-block-lang">{lang}</span>}
					{copyable && (
						<button type="button" className="code-block-copy" onClick={copy}>
							{copied ? t("common.copied") : t("action.copy")}
						</button>
					)}
				</div>
			)}
			<pre className="code-block-pre">
				<code>{shown}</code>
			</pre>
			{canCollapse && (
				<button
					type="button"
					className="code-block-toggle"
					aria-expanded={expanded}
					onClick={() => setExpanded((v) => !v)}
				>
					{expanded ? t("action.collapse") : t("tpl.expandAllLines", { p0: lines.length })}
				</button>
			)}
		</div>
	);
}
