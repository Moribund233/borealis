import { createContext, useCallback, useContext, useEffect, useMemo, useState } from 'react';
import type { ReactNode } from 'react';
import { dictionaries, LOCALES, PATH_LABELS } from './locales';
import type { Locale, MessageKey } from './locales';

export const LOCALE_STORAGE_KEY = 'borealis.locale';

interface LocaleContextValue {
  locale: Locale;
  setLocale: (locale: Locale) => void;
  /** 翻译文案；{name} 形式的占位符用 vars 替换。 */
  t: (key: MessageKey, vars?: Record<string, string | number>) => string;
}

const LocaleContext = createContext<LocaleContextValue | null>(null);

function detectLocale(): Locale {
  try {
    const raw = localStorage.getItem(LOCALE_STORAGE_KEY);
    if (raw && LOCALES.includes(raw as Locale)) return raw as Locale;
  } catch { /* 隐私模式下忽略 */ }
  return 'zh';
}

export function LocaleProvider({ children }: { children: ReactNode }) {
  const [locale, setLocaleState] = useState<Locale>(detectLocale);

  useEffect(() => {
    document.documentElement.lang = locale === 'zh' ? 'zh-CN' : 'en';
    try { localStorage.setItem(LOCALE_STORAGE_KEY, locale); } catch { /* 忽略 */ }
  }, [locale]);

  const setLocale = useCallback((next: Locale) => setLocaleState(next), []);

  const t = useCallback(
    (key: MessageKey, vars?: Record<string, string | number>) => {
      const template = dictionaries[locale][key] ?? dictionaries.en[key] ?? key;
      if (!vars) return template;
      return template.replace(/\{(\w+)\}/g, (match, name: string) =>
        name in vars ? String(vars[name]) : match);
    },
    [locale],
  );

  const value = useMemo(() => ({ locale, setLocale, t }), [locale, setLocale, t]);
  return <LocaleContext.Provider value={value}>{children}</LocaleContext.Provider>;
}

export function useI18n(): LocaleContextValue {
  const ctx = useContext(LocaleContext);
  if (!ctx) throw new Error('useI18n must be used within LocaleProvider');
  return ctx;
}

/** 导航项标签：已知 path 用前端字典，其余（管理员自定义项）原样显示。 */
export function useNavLabel(label: string, path?: string): string {
  const { t } = useI18n();
  if (path && PATH_LABELS[path]) return t(PATH_LABELS[path]);
  return label;
}
