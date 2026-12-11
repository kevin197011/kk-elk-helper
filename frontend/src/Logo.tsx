// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

export function Logo({ className }: { className?: string }) {
	return (
		<span className={className ?? "logo-mark"} aria-hidden>
			KK
		</span>
	);
}
