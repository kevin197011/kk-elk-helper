// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { registerMessages } from "@kkcore/web";

registerMessages("zh", {
	"settings.elk.oidcPrune":
		"保存后将删除 {p0} 个多余 OIDC 配置，只保留当前这份。",
	"ui.last": "上次",
	"elk.channel.auto": "按 URL 自动识别",
	"elk.channel.lark": "飞书 / Lark",
	"elk.channel.teams": "Microsoft Teams",
	"elk.rule.channelsHint":
		"可多选，命中后推送到全部启用渠道；不选时使用下方 Webhook",
	"elk.rule.channelOrWebhook": "请至少选择一个渠道，或填写 Webhook",
});

registerMessages("en", {
	"settings.elk.oidcPrune":
		"Saving will delete {p0} extra OIDC configs and keep only this one.",
	"ui.last": "Last",
	"elk.channel.auto": "Auto-detect from URL",
	"elk.channel.lark": "Lark",
	"elk.channel.teams": "Microsoft Teams",
	"elk.rule.channelsHint":
		"Pick one or more; hits go to every enabled channel. Leave empty to use the webhook below",
	"elk.rule.channelOrWebhook": "Pick at least one channel or enter a webhook",
});
