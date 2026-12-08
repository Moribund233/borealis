import type { ReactNode } from 'react';
import { useI18n } from '../../i18n/LocaleProvider';
import type { MessageKey } from '../../i18n/locales';

/** 右栏各面板共用的小标题：// 前缀 + 大写小字。 */
export function PanelTitle({ children }: { children: string }) {
  return (
    <div className="flex items-center gap-1.5 text-[10px] text-text-dim uppercase tracking-wider mb-2.5">
      <span className="text-purple">{'//'}</span>
      {children}
    </div>
  );
}

/** 带国际化标题的分组容器。 */
export function PanelSection({ title, children }: { title: MessageKey; children: ReactNode }) {
  const { t } = useI18n();
  return (
    <div className="mb-5">
      <PanelTitle>{t(title)}</PanelTitle>
      {children}
    </div>
  );
}
