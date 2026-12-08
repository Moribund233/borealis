import { ReactNode, useRef } from 'react';
import { useSearchParams } from 'react-router-dom';
import NotFound from '../../pages/NotFound';
import { hasSession } from '../../utils/apiClient';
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
 * 关键点：票据只在**首次进入后台**时校验一次。
 * 进入之后在 /admin 内部导航（/admin → /admin/posts → …）时 URL 上已经没有
 * token，若每次都重新校验就会把管理员踢到 404。因此一旦通过就把"已放行"
 * 记在 ref 里，后续导航只看会话是否有效。
 *
 * 权限本身仍由后端接口强制校验，这里只是入口隐藏 + 会话存在性检查。
 */
export default function AdminGuard({ children }: AdminGuardProps) {
  const [searchParams] = useSearchParams();
  const urlTicket = searchParams.get('token');

  // 已放行标记：整个挂载周期内只置位一次，且不因后续导航而清除。
  const passed = useRef(false);

  if (!passed.current) {
    // 尚未放行：必须凭一次性票据进入。
    if (consumeEntryTicket(urlTicket)) {
      passed.current = true;
    } else {
      // 已放行过的会话（例如刷新了 /admin/posts）：直接看会话，不再要求票据。
      // 这里用 hasSession 兜底，避免带票据进入后再刷新被踢出去。
      if (urlTicket === null && hasSession()) {
        passed.current = true;
      }
    }
  }

  const allowed = passed.current && hasSession();

  if (!allowed) {
    return <NotFound />;
  }

  return <>{children}</>;
}
