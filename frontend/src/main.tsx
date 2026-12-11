// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { BrowserRouter } from "react-router-dom";
import {
	migrateLegacyTokenKeys,
	subscribeLocale,
	ThemeProvider,
	FeedbackProvider,
} from "@kkcore/web";
import App from "./App";
import "./locales";
import { browserTitle } from "./brand/product";
import "@kkcore/web/styles/global.css";
import "./index.css";

migrateLegacyTokenKeys();
document.title = browserTitle();
subscribeLocale(() => {
	document.title = browserTitle();
});

createRoot(document.getElementById("root")!).render(
	<StrictMode>
		<ThemeProvider>
			<FeedbackProvider>
				<BrowserRouter>
					<App />
				</BrowserRouter>
			</FeedbackProvider>
		</ThemeProvider>
	</StrictMode>,
);
