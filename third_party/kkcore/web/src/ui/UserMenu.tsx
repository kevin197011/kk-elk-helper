// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { type ReactNode, useEffect, useRef, useState } from "react";
import { ChangePasswordModal, SsoPasswordHintModal } from "./ChangePasswordModal";
import { TimezoneModal } from "./TimezoneModal";
import { t } from "../i18n";
import "../i18n-bootstrap";

function defaultRoleLabels(): Record<string, string> {
	return {
		admin: t("role.admin"),
		operator: t("role.operator"),
		editor: t("role.editor"),
		developer: t("role.developer"),
		viewer: t("role.viewer"),
		user: t("role.user"),
	};
}

export type UserMenuUser = {
	username?: string;
	display_name?: string;
	email?: string;
	role?: string;
	auth_type?: string;
};

export type UserMenuProps = {
	user: UserMenuUser;
	onLogout: () => void;
	/** Override badge role code (e.g. kksso `platform_role`). */
	role?: string;
	/** Override badge text; else mapped via `roleLabels`. */
	roleLabel?: string;
	roleLabels?: Record<string, string>;
	/** Prefer username over display_name when composing the label. */
	preferUsername?: boolean;
	/** Local password change. Omit to hide the change-password menu item. */
	onChangePassword?: (currentPassword: string, newPassword: string) => Promise<void>;
	/** Load IdP issuer for SSO password hint. */
	fetchSsoIssuer?: () => Promise<string | undefined>;
	/** Extra items after divider, before password / logout. */
	menuItems?: ReactNode;
	/** Optional leading content in topbar trigger (e.g. quota pill lives outside). */
	className?: string;
};

function resolveName(user: UserMenuUser, preferUsername?: boolean): string {
	if (preferUsername) {
		return user.username || user.display_name || user.email || "?";
	}
	return user.display_name || user.username || user.email || "?";
}

export function roleDisplayLabel(role: string, labels?: Record<string, string>): string {
	return labels?.[role] || defaultRoleLabels()[role] || role;
}

/** Standard topbar user menu — avatar pill, role badge, password, logout. */
export function UserMenu({
	user,
	onLogout,
	role: roleProp,
	roleLabel: roleLabelProp,
	roleLabels,
	preferUsername,
	onChangePassword,
	fetchSsoIssuer,
	menuItems,
	className = "",
}: UserMenuProps) {
	const [open, setOpen] = useState(false);
	const [pwOpen, setPwOpen] = useState(false);
	const [tzOpen, setTzOpen] = useState(false);
	const [ssoIssuer, setSsoIssuer] = useState("");
	const ref = useRef<HTMLDivElement>(null);
	const name = resolveName(user, preferUsername);
	const initial = name.charAt(0).toUpperCase();
	const role = roleProp ?? user.role ?? "";
	const badgeText = roleLabelProp ?? (role ? roleDisplayLabel(role, roleLabels) : "");
	const isLocal = !user.auth_type || user.auth_type === "local";
	const showPassword = !!onChangePassword;

	useEffect(() => {
		function handleClick(e: MouseEvent) {
			if (ref.current && !ref.current.contains(e.target as Node)) {
				setOpen(false);
			}
		}
		if (open) document.addEventListener("mousedown", handleClick);
		return () => document.removeEventListener("mousedown", handleClick);
	}, [open]);

	useEffect(() => {
		if (!fetchSsoIssuer || isLocal) return;
		fetchSsoIssuer()
			.then((issuer) => setSsoIssuer(issuer || ""))
			.catch(() => {});
	}, [fetchSsoIssuer, isLocal]);

	return (
		<div className={`user-menu${className ? ` ${className}` : ""}`} ref={ref}>
			<button
				type="button"
				className="user-menu-trigger"
				onClick={() => setOpen((v) => !v)}
				aria-expanded={open}
				aria-haspopup="menu"
			>
				<div className="user-avatar">{initial}</div>
				<span className="user-menu-name">{name}</span>
				<span className={`user-menu-chevron${open ? " open" : ""}`} aria-hidden>
					▾
				</span>
			</button>

			{open && (
				<div
					className="user-menu-dropdown"
					role="menu"
					onClick={(e) => {
						if ((e.target as HTMLElement).closest("[role=menuitem]")) {
							setOpen(false);
						}
					}}
				>
					<div className="user-menu-header">
						<div className="user-avatar user-avatar-lg">{initial}</div>
						<div className="user-menu-meta">
							<strong>{name}</strong>
							{role ? <span className={`role-badge role-${role}`}>{badgeText}</span> : null}
						</div>
					</div>

					<div className="user-menu-divider" />

					{menuItems}

					<button
						type="button"
						role="menuitem"
						className="user-menu-item"
						onClick={() => {
							setOpen(false);
							setTzOpen(true);
						}}
					>
						{t("menu.timezone")}
					</button>

					{showPassword ? (
						<button
							type="button"
							role="menuitem"
							className="user-menu-item"
							onClick={() => {
								setOpen(false);
								setPwOpen(true);
							}}
						>
							{t("menu.password")}
						</button>
					) : null}

					<button
						type="button"
						role="menuitem"
						className="user-menu-item user-menu-logout"
						onClick={() => {
							setOpen(false);
							onLogout();
						}}
					>
						{t("menu.logout")}
					</button>
				</div>
			)}

			<TimezoneModal open={tzOpen} onClose={() => setTzOpen(false)} />

			{showPassword && onChangePassword ? (
				isLocal ? (
					<ChangePasswordModal
						open={pwOpen}
						onClose={() => setPwOpen(false)}
						onSubmit={onChangePassword}
					/>
				) : (
					<SsoPasswordHintModal open={pwOpen} onClose={() => setPwOpen(false)} issuer={ssoIssuer} />
				)
			) : null}
		</div>
	);
}
