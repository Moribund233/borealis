import { ReactNode, useRef } from 'react';
import { useSearchParams } from 'react-router-dom';
import NotFound from '../../pages/NotFound';
import { hasValidToken } from '../../utils/apiClient';
import { consumeEntryTicket } from '../../utils/entryTicket';

interface AdminGuardProps {
  children: ReactNode;
}

/**
 * 管理员路由守卫。
 *
 * 两道判断：
 *  1. URL 里的 ?token= 是**一次性入口票据**（见 utils/entryTicket），只能证明
 *     "本次进入由刚登录的人发起"，校验后立刻作废。它不是 API 凭据。
 *  2. 真正的会话凭据是 sessionStorage 里的 access_token，必须存在且未过期。
 *
 * 任一不满足都渲染 404，避免暴露管理员入口真实路由。
 * 权限本身仍由后端接口强制校验，这里只是入口隐藏 + 会话存在性检查。
 */
export default function AdminGuard({ children }: AdminGuardProps) {
  const [searchParams] = useSearchParams();
  const urlTicket = searchParams.get('token');

  // 票据是"一次性"的：用 ref 记住本次挂载的校验结果。
  // 否则票据被消费后，后续任何 re-render 重新求值都会变成 false，
  // 刚进入后台就立刻掉回 404。
  const checked = useRef<{ ticket: string | null; ok: boolean } | null>(null);

  if (!checked.current || checked.current.ticket !== urlTicket) {
    const ticketOk = consumeEntryTicket(urlTicket);
    checked.current = { ticket: urlTicket, ok: ticketOk };
  }

  const allowed = checked.current.ok && hasValidToken();

  if (!allowed) {
    return <NotFound />;
  }

  return <>{children}</>;
}
