/**
 * API 基址与鉴权存储的唯一来源。
 *
 * 开发期走 vite.config.ts 的 /api 代理（同源根相对路径），
 * 生产由 openresty 同源反代；需要指向独立后端时设 VITE_API_BASE_URL。
 */
export const API_BASE_URL: string =
  import.meta.env.VITE_API_BASE_URL || '/api';

/** API 所在 origin，用于把后端返回的根相对资源路径（/uploads/...）指回源站。 */
export function apiOrigin(): string {
  try {
    return new URL(API_BASE_URL, window.location.origin).origin;
  } catch {
    return window.location.origin;
  }
}

/** 管理员令牌的 sessionStorage 键，集中一处避免各调用点写字面量。 */
export const TOKEN_STORAGE_KEY = 'borealis_admin_token';
export const TOKEN_EXPIRY_STORAGE_KEY = 'borealis_admin_token_at';
export const REFRESH_TOKEN_STORAGE_KEY = 'borealis_admin_refresh_token';
