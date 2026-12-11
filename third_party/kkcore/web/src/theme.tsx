// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { createContext, useContext, useEffect, useState, ReactNode } from "react";
import { t as i18nT } from "./i18n";
import { LocaleProvider } from "./locale";

export type Theme = "light" | "dark";

const STORAGE_KEY = "kk_theme";

interface ThemeCtx {
	theme: Theme;
	toggle: () => void;
	setTheme: (t: Theme) => void;
}

const ThemeContext = createContext<ThemeCtx>({
	theme: "light",
	toggle: () => {},
	setTheme: () => {},
});

function initialTheme(): Theme {
	const saved = localStorage.getItem(STORAGE_KEY) as Theme | null;
	if (saved === "light" || saved === "dark") return saved;
	return window.matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light";
}

export function ThemeProvider({ children }: { children: ReactNode }) {
	const [theme, setThemeState] = useState<Theme>(initialTheme);

	useEffect(() => {
		document.documentElement.setAttribute("data-theme", theme);
		localStorage.setItem(STORAGE_KEY, theme);
	}, [theme]);

	function setTheme(t: Theme) {
		setThemeState(t);
	}

	function toggle() {
		setThemeState((t) => (t === "light" ? "dark" : "light"));
	}

	return (
		<ThemeContext.Provider value={{ theme, toggle, setTheme }}>
			<LocaleProvider>{children}</LocaleProvider>
		</ThemeContext.Provider>
	);
}

export function useTheme() {
	return useContext(ThemeContext);
}

export function ThemeToggle({ className = "" }: { className?: string }) {
	const { theme, toggle } = useTheme();
	return (
		<button
			type="button"
			className={`theme-toggle ${className}`}
			onClick={toggle}
			title={theme === "light" ? i18nT("theme.toDark") : i18nT("theme.toLight")}
			aria-label={theme === "light" ? i18nT("theme.toDark") : i18nT("theme.toLight")}
		>
			{theme === "light" ? "◐" : "◑"}
			<span>{theme === "light" ? i18nT("theme.dark") : i18nT("theme.light")}</span>
		</button>
	);
}
