import { useCallback, useSyncExternalStore } from "react";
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

/**
 * O tema é estado do módulo, não de cada componente.
 *
 * Antes isto era um `useState` dentro do hook, o que dava uma cópia do tema por cada sítio que o
 * chamasse. O botão mudava a classe do `<html>` e mais nada: os editores Monaco, que lêem o tema
 * para se pintarem, ficavam com o valor que tinham lido quando montaram e só acompanhavam depois de
 * voltar a montar. Com o interruptor no menu de perfil isso notava-se logo — trocava-se o tema com
 * um editor aberto atrás e o editor ficava claro sobre fundo escuro.
 *
 * Com um `useSyncExternalStore` há um valor só, e todos os que o lêem são notificados quando ele
 * muda. O `setTheme` escreve a classe e o `localStorage` numa transacção só, para não haver um
 * caminho em que um deles fica por actualizar.
 */
let currentTheme: AppTheme = "light";
const listeners = new Set<() => void>();

// Aplicado no import, antes de o React montar: sem isto o tema escuro só entrava depois do
// primeiro render, e via-se um flash branco a cada carregamento.
if (typeof window !== "undefined") {
  currentTheme = getStoredTheme();
  applyThemeClass(currentTheme);
}

export function setAppTheme(theme: AppTheme) {
  if (theme === currentTheme) return;
  currentTheme = theme;
  applyThemeClass(theme);
  if (typeof window !== "undefined") {
    localStorage.setItem(THEME_STORAGE_KEY, theme);
  }
  for (const listener of listeners) listener();
}

function subscribe(listener: () => void) {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

// Devolve sempre o mesmo valor enquanto nada muda — é disso que o `useSyncExternalStore` depende
// para não entrar em ciclo de renders.
function getSnapshot(): AppTheme {
  return currentTheme;
}

export function useAppTheme() {
  const theme = useSyncExternalStore(subscribe, getSnapshot, getSnapshot);

  const toggleTheme = useCallback(() => {
    setAppTheme(currentTheme === "light" ? "dark" : "light");
  }, []);

  const monacoThemeName = theme === "dark" ? AUTOYETU_DARK_THEME_NAME : AUTOYETU_LIGHT_THEME_NAME;

  return {
    theme,
    setTheme: setAppTheme,
    toggleTheme,
    isDark: theme === "dark",
    monacoThemeName,
  };
}
