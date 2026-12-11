/**
 * 后台（admin）类型层：全部从 OpenAPI 生成契约派生，不再手写 DTO。
 *
 * 为什么要这一层：生成文件里每个字段都是可选的（契约不为响应体声明 required），
 * 页面直接消费会到处 `?.`。这里统一用 Strict<T> 收紧成必填，同时把"后端契约
 * 只有一个来源"落成代码——契约变了，`npm run api:generate` 一跑，这里就会报错。
 *
 * 约定：本文件只做类型映射，不写业务逻辑；新类型一律从 components['schemas'] 派生。
 */
import type { components, operations } from './api.generated';

type S = components['schemas'];

/** 契约字段全可选；实际响应恒有值，这里统一收紧（数组与嵌套对象递归）。 */
type Strict<T> = T extends (infer U)[]
  ? Strict<U>[]
  : T extends object
    ? { [K in keyof T]-?: Strict<NonNullable<T[K]>> }
    : T;

// ===== 仪表盘 =====

export type AdminDashboardStats = Strict<S['DtoAdminDashboardStats']>;
export type AdminDashboardRecentPost = Strict<S['DtoAdminDashboardRecentPost']>;
export type AdminDashboardRecentProject = Strict<S['DtoAdminDashboardRecentProject']>;
export type AdminDashboardTodo = Strict<S['DtoAdminDashboardTodo']>;
export type AdminDashboardResponse = Strict<S['DtoAdminDashboardResponse']>;
export type AdminContributionStatus = Strict<S['DtoAdminContributionStatus']>;

// ===== 文章 =====

export type AdminPostTag = Strict<S['DtoAdminPostTag']>;
export type AdminPostListItem = Strict<S['DtoAdminPostListItem']>;
export type AdminPostDetail = Strict<S['DtoAdminPostDetail']>;
export type AdminPostPagination = Strict<S['DtoAdminPostPagination']>;
export type AdminPostQuery = NonNullable<operations['adminListPosts']['parameters']['query']>;
export type CreatePostRequest = S['DtoCreatePostRequest'];
export type UpdatePostRequest = S['DtoUpdatePostRequest'];

export type BatchAction = 'publish' | 'unpublish' | 'feature' | 'unfeature' | 'pin' | 'unpin' | 'delete';
export type AdminBatchItemResult = Strict<S['DtoAdminBatchItemResult']>;
export type AdminBatchResult = Strict<S['DtoAdminBatchResult']>;

// ===== 项目 =====

export type AdminProjectLink = Strict<S['DtoAdminProjectLink']>;
export type AdminProjectTag = Strict<S['DtoAdminProjectTag']>;
export type AdminProjectListItem = Strict<S['DtoAdminProjectListItem']>;
export type AdminProjectDetail = Strict<S['DtoAdminProjectDetail']>;
export type AdminProjectPagination = Strict<S['DtoAdminProjectPagination']>;
export type AdminProjectQuery = NonNullable<operations['adminListProjects']['parameters']['query']>;
export type CreateProjectRequest = S['DtoCreateProjectRequest'];
export type UpdateProjectRequest = S['DtoUpdateProjectRequest'];

// ===== 标签 =====

export type AdminTagItem = Strict<S['DtoAdminTagListItem']>;
export type AdminTagDetail = Strict<S['DtoAdminTagDetail']>;
export type AdminTagPagination = Strict<S['DtoAdminTagPagination']>;
export type AdminTagQuery = NonNullable<operations['adminListTags']['parameters']['query']>;
export type CreateTagRequest = S['DtoCreateTagRequest'];
export type UpdateTagRequest = S['DtoUpdateTagRequest'];

// ===== 分类 =====
//
// 注意：后台编辑器需要分类的 id 才能把文章关联到分类，而公开的 GET /categories
// 返回的 DtoCategory 没有 id。这里用 admin 端点的 AdminCategoryListItem。

export type AdminCategory = Strict<S['DtoAdminCategoryListItem']>;
export type AdminCategoryDetail = Strict<S['DtoAdminCategoryDetail']>;
export type AdminCategoryPagination = Strict<S['DtoAdminCategoryPagination']>;
export type AdminCategoryQuery = NonNullable<operations['adminListCategories']['parameters']['query']>;
export type CreateCategoryRequest = S['DtoCreateCategoryRequest'];
export type UpdateCategoryRequest = S['DtoUpdateCategoryRequest'];

// ===== 评论 =====
//
// 后端 AdminCommentItem 的 JSON 字段是 camelCase（与其它 admin DTO 的 snake_case
// 不一致），这类"看起来像 bug 的约定"现在由契约固定，不再依赖手写注释维持。

export type AdminCommentItem = Strict<S['DtoAdminCommentItem']>;
export type AdminCommentPagination = Strict<S['DtoAdminCommentPagination']>;
export type AdminCommentQuery = NonNullable<operations['adminListComments']['parameters']['query']>;

// 实验室气泡评论（与文章评论分开的一张表）
export type AdminLabCommentItem = Strict<S['DtoAdminLabCommentItem']>;
export type AdminLabCommentPagination = Strict<S['DtoAdminLabCommentPagination']>;
export type AdminLabCommentQuery = NonNullable<operations['adminListLabComments']['parameters']['query']>;

// ===== 资源 =====

export type AdminAssetItem = Strict<S['DtoAdminAssetItem']>;
export type AdminAssetPagination = Strict<S['DtoAdminAssetPagination']>;
export type AdminAssetRef = Strict<S['DtoAdminAssetRef']>;
export type AdminAssetRefs = Strict<S['DtoAdminAssetRefs']>;

// ===== 备份 =====

export type AdminBackupItem = Strict<S['DtoBackupItem']>;
export type BackupRestoreResult = Strict<S['DtoBackupRestoreResult']>;

// ===== 站点配置 / 导航 / 系统设置 =====
//
// 站点配置是整体覆盖写（PUT /admin/site 不做字段级合并），编辑器必须持有完整
// 对象再提交，因此这里把 author/social 收窄成必填、非 null，避免页面到处判空。

export type AdminSiteAuthor = S['DtoAdminSiteAuthor'];
export type AdminSiteStats = S['DtoAdminSiteStats'];
export type AdminSiteSocial = S['DtoAdminSiteSocial'];
export type AdminNavigation = Strict<S['DtoAdminNavigation']>;

export type AdminSiteConfig = Omit<S['DtoAdminSiteConfig'], 'author' | 'social' | 'hero'> & {
  author: AdminSiteAuthor;
  social: AdminSiteSocial[];
  hero: NonNullable<S['DtoAdminSiteConfig']['hero']>;
};

export type AdminSEOSettings = Strict<S['DtoAdminSEOSettings']>;
export type AdminSystemSettings = Strict<S['DtoAdminSystemSettings']>;

// ===== 账号 =====

export type AdminProfile = Strict<S['DtoAdminProfileResponse']>;
export type AdminUserItem = Strict<S['DtoAdminUserItem']>;
export type CreateAdminUserRequest = S['DtoCreateAdminUserRequest'];
export type UpdateAdminUserRequest = S['DtoUpdateAdminUserRequest'];

// ===== 实验室 =====

export type AdminLabAppItem = Strict<S['DtoAdminLabAppItem']>;
export type AdminLabAppPagination = Strict<S['DtoAdminLabAppPagination']>;
export type AdminLabAppQuery = NonNullable<operations['adminListLabApps']['parameters']['query']>;

/**
 * 修改应用元信息与启用状态。
 *
 * 全部字段可选是刻意的：后端用指针区分「不改」与「改成零值」，
 * 因此只改名时不要把 enabled 一起带上，否则会把应用停用。
 */
export type UpdateLabAppRequest = {
  name?: string;
  description?: string;
  entry_file?: string;
  enabled?: boolean;
};
