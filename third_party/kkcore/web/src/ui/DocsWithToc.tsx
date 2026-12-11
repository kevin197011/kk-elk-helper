// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { ReactNode, useEffect, useState } from "react";
import { t } from "../i18n";

export type DocsTocItem = {
	id: string;
	label: string;
	/** Markdown heading level; used for indent when side="right" knowledge docs. */
	level?: number;
};

type Props = {
	items: DocsTocItem[];
	children: ReactNode;
	/** Default left (usage guides). Knowledge doc detail uses right. */
	side?: "left" | "right";
};

// Outline for online guides / knowledge articles. Headings stay in the page; this only scrolls.
export function DocsWithToc({ items, children, side = "left" }: Props) {
	const [active, setActive] = useState(items[0]?.id ?? "");
	const ids = items.map((item) => item.id).join("\n");
	const right = side === "right";

	useEffect(() => {
		const nodes = ids
			.split("\n")
			.filter(Boolean)
			.map((id) => document.getElementById(id))
			.filter((node): node is HTMLElement => node != null);
		if (nodes.length === 0) return;
		const obs = new IntersectionObserver(
			(entries) => {
				const hit = entries
					.filter((entry) => entry.isIntersecting)
					.sort((a, b) => a.boundingClientRect.top - b.boundingClientRect.top)[0];
				if (hit?.target.id) setActive(hit.target.id);
			},
			{ rootMargin: "-12% 0px -70% 0px", threshold: 0 },
		);
		for (const node of nodes) obs.observe(node);
		return () => obs.disconnect();
	}, [ids]);

	const nav = (
		<nav className="docs-toc" aria-label={t("docs.toc")}>
			{items.map((item) => {
				const nested = (item.level ?? 2) >= 3;
				const cls = [
					"docs-toc-link",
					item.id === active ? "is-active" : "",
					nested ? "is-nested" : "",
				]
					.filter(Boolean)
					.join(" ");
				return (
					<a
						key={item.id}
						href={`#${item.id}`}
						className={cls}
						onClick={(event) => {
							const target = document.getElementById(item.id);
							if (!target) return;
							event.preventDefault();
							target.scrollIntoView({ behavior: "smooth", block: "start" });
							history.replaceState(null, "", `#${item.id}`);
							setActive(item.id);
						}}
					>
						{item.label}
					</a>
				);
			})}
		</nav>
	);
	const main = <div className="docs-toc-main">{children}</div>;

	return (
		<div className={right ? "docs-with-toc is-toc-right" : "docs-with-toc"}>
			{right ? (
				<>
					{main}
					{nav}
				</>
			) : (
				<>
					{nav}
					{main}
				</>
			)}
		</div>
	);
}
