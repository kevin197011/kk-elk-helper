// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import type { FC } from "react";

type IconProps = { className?: string };

const stroke = {
	fill: "none" as const,
	stroke: "currentColor",
	strokeWidth: 1.75,
	strokeLinecap: "round" as const,
	strokeLinejoin: "round" as const,
};

function IconDashboard({ className }: IconProps) {
	return (
		<svg className={className} viewBox="0 0 24 24" aria-hidden {...stroke}>
			<path d="M4 4h7v7H4zM13 4h7v4h-7zM13 10h7v10h-7zM4 13h7v7H4z" />
		</svg>
	);
}

function IconRules({ className }: IconProps) {
	return (
		<svg className={className} viewBox="0 0 24 24" aria-hidden {...stroke}>
			<circle cx="12" cy="12" r="3" />
			<path d="M12 3v2M12 19v2M4.9 4.9l1.4 1.4M17.7 17.7l1.4 1.4M3 12h2M19 12h2M4.9 19.1l1.4-1.4M17.7 6.3l1.4-1.4" />
		</svg>
	);
}

function IconAlerts({ className }: IconProps) {
	return (
		<svg className={className} viewBox="0 0 24 24" aria-hidden {...stroke}>
			<path d="M12 3a6 6 0 0 0-6 6v3l-1.5 3h15L18 12V9a6 6 0 0 0-6-6z" />
			<path d="M10 19a2 2 0 0 0 4 0" />
		</svg>
	);
}

function IconES({ className }: IconProps) {
	return (
		<svg className={className} viewBox="0 0 24 24" aria-hidden {...stroke}>
			<ellipse cx="12" cy="6" rx="7" ry="3" />
			<path d="M5 6v12c0 1.7 3.1 3 7 3s7-1.3 7-3V6" />
			<path d="M5 12c0 1.7 3.1 3 7 3s7-1.3 7-3" />
		</svg>
	);
}

function IconChannel({ className }: IconProps) {
	return (
		<svg className={className} viewBox="0 0 24 24" aria-hidden {...stroke}>
			<path d="M4 4h16v4H4zM4 10h16v4H4zM4 16h16v4H4z" />
			<circle cx="7" cy="6" r="1" fill="currentColor" />
			<circle cx="7" cy="12" r="1" fill="currentColor" />
			<circle cx="7" cy="18" r="1" fill="currentColor" />
		</svg>
	);
}

function IconUsers({ className }: IconProps) {
	return (
		<svg className={className} viewBox="0 0 24 24" aria-hidden {...stroke}>
			<circle cx="9" cy="8" r="3" />
			<path d="M3 19c0-3 2.5-5 6-5s6 2 6 5" />
			<circle cx="17" cy="9" r="2.5" />
			<path d="M21 19c0-2.2-1.5-3.8-4-4.2" />
		</svg>
	);
}

function IconSettings({ className }: IconProps) {
	return (
		<svg className={className} viewBox="0 0 24 24" aria-hidden {...stroke}>
			<circle cx="12" cy="12" r="3" />
			<path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 0 1-4 0v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06A1.65 1.65 0 0 0 4.68 15a1.65 1.65 0 0 0-1.51-1H3a2 2 0 0 1 0-4h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06A1.65 1.65 0 0 0 9 4.68a1.65 1.65 0 0 0 1-1.51V3a2 2 0 0 1 4 0v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06A1.65 1.65 0 0 0 19.4 9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 0 1 0 4h-.09a1.65 1.65 0 0 0-1.51 1z" />
		</svg>
	);
}

const map: Record<string, FC<IconProps>> = {
	"/": IconDashboard,
	"/rules": IconRules,
	"/alerts": IconAlerts,
	"/sources": IconES,
	"/channels": IconChannel,
	"/users": IconUsers,
	"/roles": IconRoles,
	"/authorizations": IconAuthz,
	"/settings": IconSettings,
};

function IconRoles({ className }: { className?: string }) {
	return (
		<svg
			className={className}
			viewBox="0 0 24 24"
			fill="none"
			stroke="currentColor"
			strokeWidth="1.75"
			aria-hidden
		>
			<circle cx="9" cy="8" r="3.25" />
			<path d="M3.5 19c.8-3 2.9-4.5 5.5-4.5s4.7 1.5 5.5 4.5" />
			<path d="M16 8h5M18.5 5.5v5" />
		</svg>
	);
}
function IconAuthz({ className }: { className?: string }) {
	return (
		<svg
			className={className}
			viewBox="0 0 24 24"
			fill="none"
			stroke="currentColor"
			strokeWidth="1.75"
			aria-hidden
		>
			<rect x="4" y="4" width="16" height="16" rx="2" />
			<path d="M8 9h8M8 13h6M8 17h4" />
		</svg>
	);
}
export function NavIconFor({ href }: { href: string }) {
	const Icon = map[href] ?? IconDashboard;
	return <Icon className="nav-icon" />;
}
