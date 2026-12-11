// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { useMemo, useState } from "react";
import { t } from "../i18n";
import { Input } from "./Input";

const ALL_PRESETS = [30, 90, 180, 365] as const;

type Props = {
	defaultDays?: number;
	limitedHint?: string;
	neverHint?: string;
	allowNever?: boolean;
	maxDays?: number;
	daysFieldName?: string;
};

export function TokenExpiryFields({
	defaultDays = 90,
	limitedHint,
	neverHint,
	allowNever = true,
	maxDays,
	daysFieldName = "expires_days",
}: Props) {
	const presets = useMemo(() => {
		const list = maxDays ? ALL_PRESETS.filter((p) => p <= maxDays) : [...ALL_PRESETS];
		return list.length > 0 ? list : [maxDays ?? defaultDays];
	}, [maxDays, defaultDays]);

	const initialDays = maxDays ? Math.min(defaultDays, maxDays) : defaultDays;
	const [neverExpires, setNeverExpires] = useState(false);
	const [days, setDays] = useState(initialDays);

	const limitedDesc = limitedHint ?? t("hint.tokenExpiryLimited");
	const neverDesc = neverHint ?? t("hint.tokenExpiryNever");
	const daysHint = maxDays ? t("hint.expiresDaysMax", { p0: maxDays }) : t("hint.expiresDaysPick");

	function setDaysClamped(next: number) {
		const v = Math.max(1, next || 1);
		setDays(maxDays ? Math.min(v, maxDays) : v);
	}

	const daysLabel = t("u.479c6a94fc");

	if (!allowNever) {
		return (
			<div className="token-expiry-section">
				<span className="token-expiry-label">{t("field.expiry")}</span>
				<div className="token-expiry-presets">
					{presets.map((p) => (
						<button
							key={p}
							type="button"
							className={`token-expiry-preset${days === p ? " is-active" : ""}`}
							onClick={() => setDaysClamped(p)}
						>
							{t("token.daysN", { p0: p })}
						</button>
					))}
				</div>
				<Input
					name={daysFieldName}
					label={daysLabel}
					type="number"
					min={1}
					max={maxDays}
					value={String(days)}
					onChange={(e) => setDaysClamped(Number(e.target.value))}
					hint={daysHint}
				/>
			</div>
		);
	}

	return (
		<div className="token-expiry-section">
			<span className="token-expiry-label">{t("field.expiry")}</span>
			<div className="token-expiry-modes" role="radiogroup" aria-label={t("field.expiry")}>
				<button
					type="button"
					className={`token-expiry-mode${neverExpires ? "" : " is-active"}`}
					role="radio"
					aria-checked={!neverExpires}
					onClick={() => setNeverExpires(false)}
				>
					<span className="token-expiry-mode-title">{t("token.limited")}</span>
					<span className="token-expiry-mode-desc">{limitedDesc}</span>
				</button>
				<button
					type="button"
					className={`token-expiry-mode${neverExpires ? " is-active" : ""}`}
					role="radio"
					aria-checked={neverExpires}
					onClick={() => setNeverExpires(true)}
				>
					<span className="token-expiry-mode-title">{t("token.neverExpires")}</span>
					<span className="token-expiry-mode-desc">{neverDesc}</span>
				</button>
			</div>

			{neverExpires ? (
				<input type="hidden" name="never_expires" value="on" />
			) : (
				<>
					<div className="token-expiry-presets">
						{presets.map((p) => (
							<button
								key={p}
								type="button"
								className={`token-expiry-preset${days === p ? " is-active" : ""}`}
								onClick={() => setDaysClamped(p)}
							>
								{t("token.daysN", { p0: p })}
							</button>
						))}
					</div>
					<Input
						name={daysFieldName}
						label={daysLabel}
						type="number"
						min={1}
						max={maxDays}
						value={String(days)}
						onChange={(e) => setDaysClamped(Number(e.target.value))}
						hint={
							maxDays ? t("hint.expiresDaysMaxPick", { p0: maxDays }) : t("hint.expiresDaysPick")
						}
					/>
				</>
			)}
		</div>
	);
}
