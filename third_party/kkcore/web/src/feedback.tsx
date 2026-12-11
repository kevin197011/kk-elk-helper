// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { createContext, useCallback, useContext, useRef, useState, ReactNode } from "react";
import { t } from "./i18n";

export type FeedbackKind = "info" | "ok" | "err";

type ToastItem = {
	id: string;
	kind: FeedbackKind;
	title?: string;
	message: string;
};

type ConfirmOpts = {
	title: string;
	message: string;
	confirmLabel?: string;
	cancelLabel?: string;
	danger?: boolean;
};

type ConfirmState = ConfirmOpts & {
	resolve: (ok: boolean) => void;
};

type FeedbackCtx = {
	toast: (opts: { kind: FeedbackKind; title?: string; message: string; duration?: number }) => void;
	confirm: (opts: ConfirmOpts) => Promise<boolean>;
};

const FeedbackContext = createContext<FeedbackCtx | null>(null);

let toastSeq = 0;

function ToastIcon({ kind }: { kind: FeedbackKind }) {
	const paths = {
		info: <path d="M12 8v4m0 4h.01M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18z" />,
		ok: <path d="M9 12l2 2 4-4m6 2a9 9 0 1 1-18 0 9 9 0 0 1 18 0z" />,
		err: (
			<path d="M12 9v4m0 4h.01M10.29 3.86L2.82 17a2 2 0 0 0 1.71 3h14.94a2 2 0 0 0 1.71-3L13.71 3.86a2 2 0 0 0-3.42 0z" />
		),
	};
	return (
		<span className={`toast-icon toast-icon-${kind}`} aria-hidden>
			<svg
				viewBox="0 0 24 24"
				fill="none"
				stroke="currentColor"
				strokeWidth="2"
				strokeLinecap="round"
				strokeLinejoin="round"
			>
				{paths[kind]}
			</svg>
		</span>
	);
}

import { ConfirmDialog } from "./ui/ConfirmDialog";

export function FeedbackProvider({ children }: { children: ReactNode }) {
	const [toasts, setToasts] = useState<ToastItem[]>([]);
	const [confirm, setConfirm] = useState<ConfirmState | null>(null);
	const timers = useRef<Map<string, number>>(new Map());

	const dismissToast = useCallback((id: string) => {
		const t = timers.current.get(id);
		if (t) window.clearTimeout(t);
		timers.current.delete(id);
		setToasts((prev) => prev.filter((x) => x.id !== id));
	}, []);

	const toast = useCallback(
		(opts: { kind: FeedbackKind; title?: string; message: string; duration?: number }) => {
			const id = `t-${++toastSeq}`;
			setToasts((prev) => [
				...prev,
				{ id, kind: opts.kind, title: opts.title, message: opts.message },
			]);
			const ms = opts.duration ?? (opts.kind === "err" ? 6000 : 4000);
			const timer = window.setTimeout(() => dismissToast(id), ms);
			timers.current.set(id, timer);
		},
		[dismissToast],
	);

	const askConfirm = useCallback((opts: ConfirmOpts) => {
		return new Promise<boolean>((resolve) => {
			setConfirm({ ...opts, resolve });
		});
	}, []);

	function closeConfirm(ok: boolean) {
		confirm?.resolve(ok);
		setConfirm(null);
	}

	return (
		<FeedbackContext.Provider value={{ toast, confirm: askConfirm }}>
			{children}
			{confirm && (
				<ConfirmDialog
					open
					title={confirm.title}
					description={confirm.message}
					confirmLabel={confirm.confirmLabel}
					cancelLabel={confirm.cancelLabel}
					tone={confirm.danger ? "danger" : "warning"}
					onConfirm={() => closeConfirm(true)}
					onClose={() => closeConfirm(false)}
				/>
			)}
			<div className="toast-stack" aria-live="polite">
				{toasts.map((item) => (
					<div key={item.id} className={`toast toast-${item.kind}`} role="status">
						<ToastIcon kind={item.kind} />
						<div className="toast-body">
							{item.title && <div className="toast-title">{item.title}</div>}
							{(() => {
								const nl = item.message.indexOf("\n");
								const body = nl >= 0 ? item.message.slice(0, nl) : item.message;
								const meta = nl >= 0 ? item.message.slice(nl + 1).trim() : "";
								return (
									<div className="toast-message">
										<div className="toast-message-body">{body}</div>
										{meta ? <div className="toast-message-meta">{meta}</div> : null}
									</div>
								);
							})()}
						</div>
						<button
							type="button"
							className="toast-close"
							onClick={() => dismissToast(item.id)}
							aria-label={t("common.close")}
						>
							<svg
								viewBox="0 0 24 24"
								aria-hidden
								fill="none"
								stroke="currentColor"
								strokeWidth="2"
								strokeLinecap="round"
							>
								<path d="M6 6l12 12M18 6L6 18" />
							</svg>
						</button>
					</div>
				))}
			</div>
		</FeedbackContext.Provider>
	);
}

export function useFeedback() {
	const ctx = useContext(FeedbackContext);
	if (!ctx) throw new Error("useFeedback must be used within FeedbackProvider");
	return ctx;
}

/** Null when the tree has no FeedbackProvider. AppShell welcome uses this. */
export function useFeedbackOptional() {
	return useContext(FeedbackContext);
}
