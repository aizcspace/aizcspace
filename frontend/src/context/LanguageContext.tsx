import React, { createContext, useContext, useEffect, useMemo, useState } from "react";

export type Language = "en" | "zh";

export interface LanguageContextValue {
  // new: canonical language code
  language: Language;
  setLanguage: (lang: Language) => void;
  // backward-compatible fields used by existing components
  isZh: boolean;
  toggleLanguage: () => void;
}

export const LanguageContext = createContext<LanguageContextValue | undefined>(undefined);

export function LanguageProvider({ children }: { children: React.ReactNode }) {
  const [language, setLanguageState] = useState<Language>("zh");

  // load persisted pref on mount
  useEffect(() => {
    try {
      const saved = localStorage.getItem("language") as Language | null;
      if (saved === "en" || saved === "zh") {
        setLanguageState(saved);
        return;
      }
      // default from browser
      const browser = navigator.language.toLowerCase();
      setLanguageState(browser.startsWith("zh") ? "zh" : "en");
    } catch {
      // ignore storage errors
    }
  }, []);

  const setLanguage = (lang: Language) => {
    setLanguageState(lang);
    try {
      localStorage.setItem("language", lang);
    } catch {
      // ignore
    }
  };

  const toggleLanguage = () => setLanguage(language === "zh" ? "en" : "zh");

  const value = useMemo<LanguageContextValue>(
    () => ({ language, setLanguage, isZh: language === "zh", toggleLanguage }),
    [language]
  );

  return <LanguageContext.Provider value={value}>{children}</LanguageContext.Provider>;
}

export function useLanguage(): LanguageContextValue {
  const ctx = useContext(LanguageContext);
  if (!ctx) {
    throw new Error("useLanguage must be used within LanguageProvider");
  }
  return ctx;
}