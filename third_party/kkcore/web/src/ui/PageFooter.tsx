// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { ReactNode } from "react";
import { t } from "../i18n";

export type PageFooterProps = {
	children?: ReactNode;
};

/** Shared console / login footer. Override copy with children. */
export function PageFooter({ children }: PageFooterProps) {
	return (
		<footer className="page-footer">
			<span>{children ?? t("footer.opsDriven")}</span>
		</footer>
	);
}
