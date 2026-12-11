// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { i18nT } from "@kkcore/web";
export type Role = "admin" | "operator" | "viewer";

export function normalizeRole(role: string | undefined): Role {
	if (role === "admin") return "admin";
	if (role === "operator" || role === "editor") return "operator";
	return "viewer";
}

export function canWrite(role: string | undefined): boolean {
	const r = normalizeRole(role);
	return r === "admin" || r === "operator";
}

export function roleLabel(role: string | undefined): string {
	switch (normalizeRole(role)) {
		case "admin":
			return i18nT("role.admin");
		case "operator":
			return i18nT("role.operatorAlt");
		case "viewer":
			return i18nT("role.viewer");
		default:
			return role || "—";
	}
}

export function can(user: { role: string; permissions?: string[] }, perm: string): boolean {
	if (user.role === "admin") return true;
	const list = user.permissions ?? [];
	return list.includes("*") || list.includes(perm);
}

export type User = {
	id: number;
	username: string;
	email?: string;
	role: string;
	enabled: boolean;
	auth_source?: string;
	auth_type?: string;
	last_login_at?: string;
	created_at: string;
	updated_at: string;
	permissions?: string[];
};

export type QueryCondition = {
	field: string;
	type?: string;
	value: unknown;
	op?: string;
	operator?: string;
	logic?: string;
};

export type Rule = {
	id: number;
	name: string;
	index_pattern: string;
	queries: QueryCondition[];
	enabled: boolean;
	interval: number;
	es_config_id?: number;
	es_config?: ESConfig;
	lark_webhook: string;
	channel_ids: number[];
	channels?: Channel[];
	description?: string;
	last_run_time?: string;
	run_count: number;
	alert_count: number;
	created_at: string;
	updated_at: string;
};

export type Alert = {
	id: number;
	rule_id: number;
	rule?: Rule;
	index_name: string;
	log_count: number;
	logs: unknown[];
	time_range: string;
	status: "sent" | "failed";
	error_msg?: string;
	created_at: string;
};

export type PaginatedResponse<T> = {
	items: T[];
	total: number;
	page: number;
	per_page: number;
};

export type ESConfig = {
	id: number;
	name: string;
	url: string;
	username?: string;
	password?: string;
	use_ssl?: boolean;
	skip_verify?: boolean;
	ca_certificate?: string;
	is_default: boolean;
	description?: string;
	enabled: boolean;
	last_test_at?: string;
	test_status: "unknown" | "success" | "failed";
	test_error?: string;
	created_at: string;
	updated_at: string;
};

export type ChannelType = "lark" | "teams";

export type Channel = {
	id: number;
	name: string;
	type: ChannelType;
	webhook_url: string;
	is_default: boolean;
	description?: string;
	enabled: boolean;
	last_test_at?: string;
	test_status: "unknown" | "success" | "failed";
	test_error?: string;
	created_at: string;
	updated_at: string;
};

export type StatusPayload = {
	rules: { total: number; enabled: number };
	elasticsearch: {
		status: string;
		total: number;
		success_count: number;
		failed_count: number;
		unknown_count: number;
		details: Array<{
			id: number;
			name: string;
			url: string;
			status: string;
		}>;
	};
	alerts_24h: { total: number; sent: number; failed: number };
};

export type TimeSeriesDataPoint = {
	time: string;
	value: number;
};

export type RuleTimeSeriesStats = {
	rule_id: number;
	rule_name: string;
	total: number;
	data_points: TimeSeriesDataPoint[];
};

export type SSOProviderPublic = {
	id: number;
	type: string;
	name: string;
};

export type SSOProviderConfig = {
	issuer: string;
	client_id: string;
	client_secret?: string;
	client_secret_set?: boolean;
	redirect_url: string;
	scopes?: string[];
	username_claim?: string;
	skip_tls_verify?: boolean;
};

export type SSOAdminProvider = {
	id: number;
	type: string;
	name: string;
	enabled: boolean;
	config: SSOProviderConfig;
};

export type CleanupConfig = {
	enabled: boolean;
	hour: number;
	minute: number;
	retention_days: number;
	last_execution_status?: "success" | "failed" | "never";
	last_execution_time?: string;
	last_execution_result?: string;
};

export type RuleTestResult = {
	success: boolean;
	data?: {
		count: number;
		logs: Record<string, unknown>[];
		time_range: { from: string; to: string };
	};
	error?: string;
};

export type RuleImportResult = {
	created_count: number;
	updated_count: number;
	skipped_count: number;
	error_count: number;
	errors: string[];
	details: string[];
};

export type RuleExportPayload = {
	version: string;
	exported_at: string;
	rules: Rule[];
};
