// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { t } from "../i18n";
import { Link, useLocation } from "react-router-dom";
import { Fragment, ReactNode, useEffect, useState } from "react";
import { useFeedbackOptional } from "../feedback";
import { peekLoginWelcome, takeLoginWelcome, welcomeName } from "../loginWelcome";
import { ThemeToggle } from "../theme";
import { LocaleToggle } from "./LocaleToggle";

export type ShellNavItem = {
	href: string;
	label: string;
	adminOnly?: boolean;
	end?: boolean;
	/** count / status pill rendered at the end of the row; hidden when 0 or empty */
	badge?: ReactNode;
	/** What the badge counts, for screen readers (e.g. "待审批"). */
	badgeLabel?: string;
};

export type ShellNavSection = {
	label: string;
	items: ShellNavItem[];
};

export type AppShellProps = {
	brandTitle: string;
	brandSubtitle: string;
	nav: ShellNavItem[];
	user: {
		role?: string;
		isAdmin?: boolean;
		/** Post-login toast. First non-empty of name, display_name, username. */
		name?: string;
		display_name?: string;
		username?: string;
	};
	logo: ReactNode;
	children: ReactNode;
	navSectionLabel?: string;
	navSections?: ShellNavSection[];
	navAriaLabel?: string;
	showSidebarGlow?: boolean;
	renderNavIcon?: (href: string) => ReactNode;
	topbarActions?: ReactNode;
	userMenu?: ReactNode;
	background?: ReactNode;
	footer?: ReactNode;
	/**
	 * When both are set, skip react-router. Next apps pass usePathname and next/link.
	 * Omit both to keep the react-router shell used by Vite products.
	 */
	pathname?: string;
	renderLink?: (props: ShellLinkProps) => ReactNode;
};

export type ShellLinkProps = {
	href: string;
	className?: string;
	title?: string;
	children: ReactNode;
};

const SIDEBAR_KEY = "kk_sidebar_collapsed";

function readSidebarCollapsed(): boolean {
	try {
		return localStorage.getItem(SIDEBAR_KEY) === "1";
	} catch {
		return false;
	}
}

function writeSidebarCollapsed(collapsed: boolean) {
	try {
		localStorage.setItem(SIDEBAR_KEY, collapsed ? "1" : "0");
	} catch {
		/* ignore quota / private mode */
	}
}

/** Shared collapse control so a non-AppShell sidebar (if any) can use the same chrome. */
export function SidebarCollapseButton({
	collapsed,
	onToggle,
}: {
	collapsed: boolean;
	onToggle: () => void;
}) {
	return (
		<button
			type="button"
			className="sidebar-collapse"
			aria-expanded={!collapsed}
			aria-controls="kk-sidebar-nav"
			onClick={onToggle}
		>
			<svg viewBox="0 0 24 24" aria-hidden fill="none" stroke="currentColor" strokeWidth="1.75">
				{collapsed ? (
					<path d="M9 6l6 6-6 6" strokeLinecap="round" strokeLinejoin="round" />
				) : (
					<path d="M15 6l-6 6 6 6" strokeLinecap="round" strokeLinejoin="round" />
				)}
			</svg>
			<span className="sidebar-collapse-label">
				{collapsed ? t("common.expandNav") : t("common.collapseNav")}
			</span>
		</button>
	);
}

export function AppShell(props: AppShellProps) {
	if (props.pathname !== undefined && props.renderLink) {
		return <AppShellView {...props} pathname={props.pathname} renderLink={props.renderLink} />;
	}
	return <RoutedAppShell {...props} />;
}

function RoutedAppShell(props: AppShellProps) {
	const loc = useLocation();
	return (
		<AppShellView
			{...props}
			pathname={loc.pathname}
			renderLink={({ href, className, title, children }) => (
				<Link to={href} className={className} title={title}>
					{children}
				</Link>
			)}
		/>
	);
}

function AppShellView({
	brandTitle,
	brandSubtitle,
	nav,
	user,
	logo,
	children,
	navSectionLabel,
	navSections,
	navAriaLabel,
	showSidebarGlow = true,
	renderNavIcon,
	topbarActions,
	userMenu,
	background,
	footer,
	pathname,
	renderLink,
}: AppShellProps & { pathname: string; renderLink: (props: ShellLinkProps) => ReactNode }) {
	const [collapsed, setCollapsed] = useState(readSidebarCollapsed);
	const toast = useFeedbackOptional()?.toast;
	const greeted = welcomeName(user);
	useEffect(() => {
		if (!toast || !greeted) return;
		let alive = true;
		const frame = window.requestAnimationFrame(() => {
			if (!alive || !peekLoginWelcome()) return;
			if (!takeLoginWelcome()) return;
			toast({ kind: "ok", message: t("auth.welcome", { name: greeted }) });
		});
		return () => {
			alive = false;
			window.cancelAnimationFrame(frame);
		};
	}, [toast, greeted]);
	const isActive = (href: string, end?: boolean) =>
		end ? pathname === href : pathname === href || pathname.startsWith(href + "/");

	const canAdmin = user.isAdmin ?? user.role === "admin";
	const filterNav = (items: ShellNavItem[]) => items.filter((n) => !n.adminOnly || canAdmin);

	const sections: ShellNavSection[] = navSections?.length
		? navSections
				.map((s) => ({ ...s, items: filterNav(s.items) }))
				.filter((s) => s.items.length > 0)
		: [{ label: navSectionLabel || "", items: filterNav(nav) }];

	function toggleSidebar() {
		setCollapsed((cur) => {
			const next = !cur;
			writeSidebarCollapsed(next);
			return next;
		});
	}

	return (
		<div className={collapsed ? "layout is-sidebar-collapsed" : "layout"}>
			<aside className="sidebar">
				{showSidebarGlow && (
					<>
						<div className="sidebar-glow sidebar-glow-top" aria-hidden />
						<div className="sidebar-glow sidebar-glow-bottom" aria-hidden />
					</>
				)}
				<div className="brand" title={collapsed ? `${brandTitle} · ${brandSubtitle}` : undefined}>
					<div className="brand-icon">{logo}</div>
					<div className="brand-text">
						<h1>{brandTitle}</h1>
						<span>{brandSubtitle}</span>
					</div>
				</div>
				<nav id="kk-sidebar-nav" className="sidebar-nav" aria-label={navAriaLabel || brandSubtitle}>
					{sections.map((section) => (
						<div key={section.label || "default"} className="nav-section">
							{section.label && <span className="nav-section-label">{section.label}</span>}
							{section.items.map((n) => (
								<Fragment key={n.href}>
									{renderLink({
										href: n.href,
										title: n.label,
										className: `nav-item${isActive(n.href, n.end) ? " active" : ""}`,
										children: (
											<>
												<span className="nav-icon">
													{renderNavIcon?.(n.href) ?? (
														<span className="nav-icon-fallback" aria-hidden>
															{n.label.slice(0, 1)}
														</span>
													)}
												</span>
												<span className="nav-item-label">{n.label}</span>
												{n.badge != null && n.badge !== 0 && n.badge !== "" && (
													<span className="nav-badge">
														{n.badgeLabel && <span className="sr-only">{n.badgeLabel} </span>}
														{n.badge}
													</span>
												)}
											</>
										),
									})}
								</Fragment>
							))}
						</div>
					))}
				</nav>
				<div className="sidebar-nav-bottom">
					<SidebarCollapseButton collapsed={collapsed} onToggle={toggleSidebar} />
				</div>
			</aside>
			<div className="main-shell">
				{background}
				<header className="topbar">
					<div className="topbar-actions">
						{topbarActions ?? (
							<>
								<LocaleToggle />
								<ThemeToggle />
								{userMenu}
							</>
						)}
					</div>
				</header>
				<main className="main">{children}</main>
				{footer}
			</div>
		</div>
	);
}
