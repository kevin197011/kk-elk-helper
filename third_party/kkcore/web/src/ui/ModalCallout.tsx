// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { ReactNode } from "react";

type Tone = "info" | "warning" | "danger" | "ok";

const tones: Record<Tone, string> = {
	info: "modal-callout-info",
	warning: "modal-callout-warning",
	danger: "modal-callout-danger",
	ok: "modal-callout-ok",
};

function CalloutIcon({ tone }: { tone: Tone }) {
	const paths: Record<Tone, ReactNode> = {
		info: <path d="M12 8v4m0 4h.01M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18z" />,
		warning: (
			<path d="M12 9v4m0 4h.01M10.29 3.86L2.82 17a2 2 0 0 0 1.71 3h14.94a2 2 0 0 0 1.71-3L13.71 3.86a2 2 0 0 0-3.42 0z" />
		),
		danger: (
			<path d="M12 8v4m0 4h.01M10.29 3.86L2.82 17a2 2 0 0 0 1.71 3h14.94a2 2 0 0 0 1.71-3L13.71 3.86a2 2 0 0 0-3.42 0z" />
		),
		ok: <path d="M9 12l2 2 4-4m6 2a9 9 0 1 1-18 0 9 9 0 0 1 18 0z" />,
	};
	return (
		<span className="modal-callout-icon" aria-hidden>
			<svg
				viewBox="0 0 24 24"
				fill="none"
				stroke="currentColor"
				strokeWidth="2"
				strokeLinecap="round"
				strokeLinejoin="round"
			>
				{paths[tone]}
			</svg>
		</span>
	);
}

export function ModalCallout({ tone = "info", children }: { tone?: Tone; children: ReactNode }) {
	return (
		<div className={`modal-callout ${tones[tone]}`}>
			<CalloutIcon tone={tone} />
			<div className="modal-callout-content">{children}</div>
		</div>
	);
}
