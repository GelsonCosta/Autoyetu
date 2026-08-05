import { useState, useEffect } from "react";
import { AUTOYETU_LIGHT_THEME_NAME, AUTOYETU_DARK_THEME_NAME } from "./monaco-theme";

export type AppTheme = "light" | "dark";

const THEME_STORAGE_KEY = "autoyetu_theme";

export function getStoredTheme(): AppTheme {
  if (typeof window === "undefined") return "light";
  const stored = localStorage.getItem(THEME_STORAGE_KEY);
  if (stored === "dark" || stored === "light") return stored;
  return "light";
}

export function applyThemeClass(theme: AppTheme) {
  if (typeof window === "undefined") return;
  const root = document.documentElement;
  if (theme === "dark") {
    root.classList.add("dark");
  } else {
    root.classList.remove("dark");
  }
}

if (typeof window !== "undefined") {
  applyThemeClass(getStoredTheme());
}

export function useAppTheme() {
  const [theme, setTheme] = useState<AppTheme>(getStoredTheme);

  useEffect(() => {
    applyThemeClass(theme);
    localStorage.setItem(THEME_STORAGE_KEY, theme);
  }, [theme]);

  const toggleTheme = () => {
    setTheme((prev) => (prev === "light" ? "dark" : "light"));
  };

  const monacoThemeName = theme === "dark" ? AUTOYETU_DARK_THEME_NAME : AUTOYETU_LIGHT_THEME_NAME;

  return {
    theme,
    setTheme,
    toggleTheme,
    isDark: theme === "dark",
    monacoThemeName,
  };
}
