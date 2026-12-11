// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import "./i18n-bootstrap";

export {
	api,
	clearToken,
	createApiClient,
	download,
	getToken,
	loginErrorMessage,
	resolveApiBaseURL,
	sessionClient,
	setToken,
	type ApiAuth,
	type ApiClientOptions,
	type RequestOptions,
} from "./api";
export { clearLoginWelcome, noteSessionToken } from "./loginWelcome";
export {
	TRACE_HEADER,
	TRACE_HEADER_ALIAS,
	formatApiError,
	newTraceId,
	pickTraceId,
} from "./trace";
export {
	applyLoginTokenFromURL,
	migrateLegacyTokenKeys,
	SESSION_TOKEN_KEY,
} from "./session";
export {
	oidcLogin,
	postChangePassword,
	fetchSsoIssuerFromConfig,
	userMenuAuth,
	type AuthJsonApi,
} from "./auth";
export { offsetQuery, pageQuery, recordQuery } from "./query";
export {
	PAGE_SIZES,
	COMPACT_PAGE_SIZES,
	usePagination,
	useServerPagination,
	type PaginationOptions,
} from "./pagination";
export {
	KK_TIMEZONE,
	KK_DISPLAY_TIMEZONE_KEY,
	formatDate,
	formatDateTime,
	resolveDisplayTimeZone,
	getDisplayTimeZonePreference,
	setDisplayTimeZonePreference,
} from "./datetime";
export {
	TimezoneModal,
	kkTimezoneOptions,
	KK_TIMEZONE_OPTIONS,
} from "./ui/TimezoneModal";
export { useSession } from "./session";
export type { ApiError, ListResponse } from "./types";
export { fieldError, fieldErrors, type FieldErrorItem } from "./field";
export { ThemeProvider, ThemeToggle, useTheme, type Theme } from "./theme";
export {
	KK_BRAND,
	BrandMarkSvg,
	BrandGradient,
	type BrandMarkSvgProps,
	type BrandGradientProps,
} from "./brand";
export { FeedbackProvider, useFeedback, type FeedbackKind } from "./feedback";
export { Alert } from "./ui/Alert";
export { Notice, type NoticeKind } from "./ui/Notice";
export { Badge } from "./ui/Badge";
export { AuthTypeBadge } from "./ui/AuthTypeBadge";
export {
	Breadcrumb,
	type BreadcrumbItem,
	type BreadcrumbProps,
} from "./ui/Breadcrumb";
export { Button } from "./ui/Button";
export { CopyButton } from "./ui/CopyButton";
export { SearchField } from "./ui/SearchField";
export { Card } from "./ui/Card";
export { CodeBlock, type CodeBlockProps } from "./ui/CodeBlock";
export {
	AuditDetailToggle,
	formatAuditDetail,
} from "./ui/AuditDetail";
export { Collapsible, type CollapsibleProps } from "./ui/Collapsible";
export { ConfirmDialog } from "./ui/ConfirmDialog";
export { EmptyState } from "./ui/EmptyState";
export {
	ListTable,
	type ListTableColumn,
	type ListTableProps,
	type ListTableSelection,
	type ListTableServerPagination,
} from "./ui/ListTable";
export { DateTimeText } from "./ui/DateTimeText";
export { FileDrop, type FileDropProps } from "./ui/FileDrop";

export { LoginShell, type LoginShellProps } from "./ui/LoginShell";
export { PageFooter, type PageFooterProps } from "./ui/PageFooter";
export { LocalLoginForm, type LocalLoginFormProps } from "./ui/LocalLoginForm";
export { AnimatedBackground } from "./ui/AnimatedBackground";
export {
	MultiSelect,
	type MultiSelectOption,
	type MultiSelectProps,
} from "./ui/MultiSelect";
export {
	SearchableSelect,
	type SearchableOption,
	type SearchableSelectProps,
} from "./ui/SearchableSelect";
export { Sheet, type SheetProps } from "./ui/Sheet";
export {
	Skeleton,
	SkeletonText,
	SkeletonTable,
	type SkeletonProps,
	type SkeletonTableProps,
} from "./ui/Skeleton";
export {
	Tabs,
	SegmentedControl,
	TabPanel,
	type TabItem,
	type TabsProps,
	type TabPanelProps,
} from "./ui/Tabs";
export { Input, Textarea, Select } from "./ui/Input";
export {
	OIDCSettingsFields,
	DEFAULT_OIDC_ROLES,
	SSO_SETTINGS_TAB_ID,
	SSO_SETTINGS_TABS,
	oidcSettingsTabs,
	type OIDCSettingsFieldsProps,
	type OIDCSettingsValue,
	type OIDCRoleOption,
} from "./ui/OIDCSettingsFields";
export {
	OtelSettingsCard,
	OTEL_SETTINGS_TABS,
	otelSettingsTabs,
	type OtelSettingsAPI,
	type OtelSettingsSection,
	type OtelSettingsValue,
} from "./ui/OtelSettingsCard";
export {
	Toggle,
	Checkbox,
	type ToggleProps,
	type CheckboxProps,
} from "./ui/Toggle";
export {
	ChangePasswordModal,
	SsoPasswordHintModal,
	type ChangePasswordModalProps,
	type SsoPasswordHintModalProps,
} from "./ui/ChangePasswordModal";
export {
	UserMenu,
	roleDisplayLabel,
	type UserMenuProps,
	type UserMenuUser,
} from "./ui/UserMenu";
export { overlayGestureCloses } from "./ui/overlay";
export { Modal } from "./ui/Modal";
export { ModalCallout } from "./ui/ModalCallout";
export { ModalFooter, ModalActions } from "./ui/ModalFooter";
export { PageHeader } from "./ui/PageHeader";
export {
	RoleAuthorizations,
	type RoleAuthorizationsApi,
	type RoleAuthorizationsProps,
	type AuthzRole,
	type AuthzPermDef,
} from "./ui/RoleAuthorizations";
export {
	ActionMenu,
	type ActionMenuItem,
	type ActionMenuProps,
} from "./ui/ActionMenu";
export { StatCard } from "./ui/StatCard";
export {
	TrendChart,
	type TrendChartProps,
	type TrendPoint,
	type TrendSeriesDef,
	type TrendTone,
} from "./ui/TrendChart";
export { Table } from "./ui/Table";
export { TablePagination, paginationPages } from "./ui/TablePagination";
export {
	AppShell,
	SidebarCollapseButton,
	type AppShellProps,
	type ShellNavItem,
	type ShellNavSection,
} from "./ui/AppShell";
export { StripAdminPrefix } from "./ui/StripAdminPrefix";
export {
	ApiTokensPage,
	type ApiTokenRow,
	type ApiTokensExtraColumn,
	type ApiTokensPageProps,
} from "./ui/ApiTokensPage";
export {
	UsersPage,
	type ConsoleUserRow,
	type UsersRoleOption,
	type UsersExtraColumn,
	type UsersPageProps,
} from "./ui/UsersPage";
export {
	AuditsPage,
	type AuditRow,
	type AuditsExtraColumn,
	type AuditsPageProps,
} from "./ui/AuditsPage";
export {
	RolesPage,
	type RoleRow,
	type RoleCreateBody,
	type RoleUpdateBody,
	type RolesExtraColumn,
	type RolesPageProps,
} from "./ui/RolesPage";
export { TokenExpiryFields } from "./ui/TokenExpiryFields";

export {
	t,
	i18nT,
	registerMessages,
	resolveLocale,
	resolveIntlLocale,
	getLocalePreference,
	setLocalePreference,
	toggleLocale,
	subscribeLocale,
	acceptLanguageHeader,
	applyDocumentLang,
	KK_LOCALE_KEY,
	type Locale,
} from "./i18n";
export { bootstrapI18n } from "./i18n-bootstrap";
export { useLocale } from "./locale";
export { LocaleToggle } from "./ui/LocaleToggle";
export { DocsWithToc, type DocsTocItem } from "./ui/DocsWithToc";
