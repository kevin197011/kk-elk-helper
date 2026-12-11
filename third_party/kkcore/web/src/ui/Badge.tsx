// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

type Tone = "default" | "accent" | "info" | "danger" | "ok" | "warn";

const tones: Record<Tone, string> = {
	default: "badge-default",
	accent: "badge-accent",
	info: "badge-info",
	danger: "badge-danger",
	ok: "badge-ok",
	warn: "badge-warn",
};

export function Badge({ children, tone = "default" }: { children: React.ReactNode; tone?: Tone }) {
	return <span className={`badge ${tones[tone]}`}>{children}</span>;
}
