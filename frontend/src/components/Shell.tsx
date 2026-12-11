// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import type { ReactNode } from "react";
import {
	AppShell,
	ThemeToggle,
	LocaleToggle,
	AnimatedBackground,
	PageFooter,
	i18nT,
} from "@kkcore/web";
import type { User } from "../lib/types";
import { can } from "../lib/types";
import { Logo } from "../Logo";
import { NavIconFor } from "../icons";
import { PRODUCT_NAME, productSubtitle } from "../brand/product";
import { UserMenu } from "./UserMenu";

function navFor(user: User) {
	return [
		{ href: "/", label: i18nT("nav.overview"), end: true as const },
		{ href: "/rules", label: i18nT("nav.rules") },
		{ href: "/alerts", label: i18nT("nav.alerts") },
		{ href: "/sources", label: i18nT("nav.sources") },
		{ href: "/channels", label: i18nT("nav.channels") },
		...(can(user, "users:read") || can(user, "users:write")
			? [{ href: "/users", label: i18nT("nav.usersShort") }]
			: []),
		...(can(user, "roles:read")
			? [{ href: "/roles", label: i18nT("nav.rolesShort") }]
			: []),
		...(can(user, "roles:write")
			? [{ href: "/authorizations", label: i18nT("nav.authzShort") }]
			: []),
		...(can(user, "settings:write")
			? [{ href: "/settings", label: i18nT("nav.settingsShort") }]
			: []),
	];
}

export function Shell({
	user,
	onLogout,
	children,
}: {
	user: User;
	onLogout: () => void;
	children: ReactNode;
}) {
	return (
		<AppShell
			brandTitle={PRODUCT_NAME}
			brandSubtitle={productSubtitle()}
			navSectionLabel={productSubtitle()}
			navAriaLabel={productSubtitle()}
			nav={navFor(user)}
			user={{
				...user,
				isAdmin: user.role === "admin" || can(user, "roles:write"),
			}}
			logo={<Logo />}
			renderNavIcon={(href) => <NavIconFor href={href} />}
			topbarActions={
				<>
					<LocaleToggle />
					<ThemeToggle />
					<UserMenu user={user} onLogout={onLogout} />
				</>
			}
			background={<AnimatedBackground className="ambient-bg-app" />}
			footer={<PageFooter />}
		>
			{children}
		</AppShell>
	);
}
