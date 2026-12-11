// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { t } from "../i18n";
import { useLocale } from "../locale";
import { ReactNode } from "react";
import { Input, Select } from "./Input";
import { Toggle } from "./Toggle";

export type OIDCSettingsValue = {
	enabled: boolean;
	issuer: string;
	clientId: string;
	redirectUrl: string;
	defaultRole: string;
	bootstrapAdminSub: string;
};

export type OIDCRoleOption = { value: string; label: string };

export const DEFAULT_OIDC_ROLES: OIDCRoleOption[] = [
	{ value: "viewer", label: "viewer" },
	{ value: "operator", label: "operator" },
	{ value: "admin", label: "admin" },
];

/** Tab id for OIDC / SSO on console Settings (peer to otel / oo-logs). */
export const SSO_SETTINGS_TAB_ID = "sso" as const;

/**
 * One settings Tab: OIDC login. Spread with product tabs and `OTEL_SETTINGS_TABS`:
 * `tabs={[{ id: "main", label: … }, ...SSO_SETTINGS_TABS, ...OTEL_SETTINGS_TABS]}`.
 * Do not nest OIDC under the product/general card.
 */
export function oidcSettingsTabs() {
	return [{ id: SSO_SETTINGS_TAB_ID, label: t("settings.ssoTab") }];
}

/**
 * Spread at render time: `[...SSO_SETTINGS_TABS]`.
 * Labels resolve on each iteration so LocaleToggle updates without a reload.
 */
export const SSO_SETTINGS_TABS = {
	*[Symbol.iterator]() {
		yield* oidcSettingsTabs();
	},
} as unknown as ReturnType<typeof oidcSettingsTabs>;

export type OIDCSettingsFieldsProps = {
	value: OIDCSettingsValue;
	onChange: (next: OIDCSettingsValue) => void;
	secret: string;
	onSecretChange: (value: string) => void;
	secretSet?: boolean;
	redirectPlaceholder?: string;
	roles?: OIDCRoleOption[];
	showRole?: boolean;
	showBootstrap?: boolean;
	/** Skip built-in title/subtitle when parent already has settings-hero. */
	hideHeader?: boolean;
	/** Skip built-in toggle when parent puts it in settings-hero-actions. */
	hideToggle?: boolean;
	extra?: ReactNode;
};

export function OIDCSettingsFields({
	value,
	onChange,
	secret,
	onSecretChange,
	secretSet = false,
	redirectPlaceholder = "https://app.example.com/api/v1/auth/callback",
	roles = DEFAULT_OIDC_ROLES,
	showRole = true,
	showBootstrap = true,
	hideHeader = false,
	hideToggle = false,
	extra,
}: OIDCSettingsFieldsProps) {
	useLocale();
	function patch(partial: Partial<OIDCSettingsValue>) {
		onChange({ ...value, ...partial });
	}

	return (
		<div className="oidc-settings-fields">
			{hideHeader ? null : (
				<>
					<h3 className="card-title">{t("settings.oidcTitle")}</h3>
					<p className="page-subtitle">
						{t("settings.oidcHintLead")} <code>https://&lt;host&gt;/api/v1/auth/callback</code>
						{t("settings.oidcHintTail")}
					</p>
				</>
			)}
			{hideToggle ? null : (
				<Toggle
					checked={value.enabled}
					onChange={(e) => patch({ enabled: e.target.checked })}
					label={t("settings.enableOidc")}
				/>
			)}
			<Input
				className="settings-field-full"
				label={t("settings.oidcIssuer")}
				value={value.issuer}
				onChange={(e) => patch({ issuer: e.target.value })}
				placeholder="https://kksso.example.com"
			/>
			<Input
				label={t("settings.oidcClientId")}
				value={value.clientId}
				onChange={(e) => patch({ clientId: e.target.value })}
			/>
			<Input
				className="settings-field-full"
				label={t("settings.oidcClientSecret")}
				type="password"
				value={secret}
				onChange={(e) => onSecretChange(e.target.value)}
				placeholder={secretSet ? t("settings.oidcSecretSet") : t("settings.oidcClientSecret")}
				autoComplete="off"
			/>
			<Input
				className="settings-field-full"
				label={t("settings.oidcRedirect")}
				value={value.redirectUrl}
				onChange={(e) => patch({ redirectUrl: e.target.value })}
				placeholder={redirectPlaceholder}
			/>
			{showRole ? (
				<Select
					label={t("settings.oidcDefaultRole")}
					value={value.defaultRole}
					onChange={(e) => patch({ defaultRole: e.target.value })}
				>
					{roles.map((role) => (
						<option key={role.value} value={role.value}>
							{role.label}
						</option>
					))}
				</Select>
			) : null}
			{showBootstrap ? (
				<Input
					className="settings-field-full"
					label={t("settings.oidcBootstrapSub")}
					value={value.bootstrapAdminSub}
					onChange={(e) => patch({ bootstrapAdminSub: e.target.value })}
					placeholder={t("settings.oidcBootstrapSubPh")}
				/>
			) : null}
			{extra}
		</div>
	);
}
