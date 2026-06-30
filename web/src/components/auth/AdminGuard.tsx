import { ReactNode } from 'react';
import { useSearchParams } from 'react-router-dom';
import NotFound from '../../pages/NotFound';
import { validateToken } from '../../utils/apiClient';

interface AdminGuardProps {
  children: ReactNode;
}

/**
 * 管理员路由守卫
 * 仅当 URL 携带与 sessionStorage 中匹配的临时令牌，且令牌未过期时，才允许访问 /admin。
 * 缺少令牌或校验失败时，直接渲染 404，避免暴露管理员入口真实路由。
 *
 * 注意：这只是前端演示层的入口隐藏机制，正式权限校验必须走后端接口。
 */
export default function AdminGuard({ children }: AdminGuardProps) {
  const [searchParams] = useSearchParams();
  const token = searchParams.get('token');

  if (!validateToken(token)) {
    return <NotFound />;
  }

  return <>{children}</>;
}
