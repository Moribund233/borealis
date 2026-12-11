import type { components } from './api.generated';

type S = components['schemas'];

// 契约里的响应字段都是可选的；页面按实际返回的非空数据渲染，这里统一收紧，
// 只有边界确实可能为 null 的字段（相邻文章）额外保留可空。
type Strict<T> = T extends (infer U)[]
  ? Strict<U>[]
  : T extends object
    ? { [K in keyof T]-?: Strict<NonNullable<T[K]>> }
    : T;

export type Tag = Strict<S['DtoTag']>;
export type Post = Strict<S['DtoPostDetail']>;
export type PostPagination = Omit<Strict<S['DtoPostPagination']>, 'list'> & { list: Post[] };
export type PrevNextPost = Strict<S['DtoPrevNextPost']>;
export type PostNavigation = {
  prev?: PrevNextPost | null;
  next?: PrevNextPost | null;
};

export type ProjectLink = Strict<S['DtoProjectLink']>;
export type Project = Strict<S['DtoProject']>;
export type ProjectPagination = Strict<S['DtoProjectPagination']>;

export type ArchiveEntry = Strict<S['DtoArchiveEntry']>;
export type ArchiveMonth = Strict<S['DtoArchiveMonth']>;
export type ArchiveYear = Strict<S['DtoArchiveYear']>;

// path 是前端本地展示用的终端路径，后端契约没有这个字段。
type SitePath = { user: string; host: string; dir: string };
export type SiteInfo = Strict<S['DtoSiteInfo']> & { path?: SitePath };
export type SiteAuthor = Strict<S['DtoAuthor']>;
export type SiteStats = Strict<S['DtoStats']>;
export type SiteSocial = Strict<S['DtoSocial']>;
export type SiteTechStack = Strict<S['DtoTechStack']>;
export type SiteProjectStats = Strict<S['DtoProjectStats']>;
export type SiteGhStats = Strict<S['DtoGhStats']>;
export type SiteLanguage = Strict<S['DtoLanguage']>;
export type SiteTopRepo = Strict<S['DtoTopRepo']>;

// 导航只承载"哪些入口被隐藏"的状态；入口列表见 layouts/siteRoutes.ts。
export type NavigationState = Strict<S['DtoNavigationState']>;
export type Category = Strict<S['DtoCategory']>;

// 实时统计与搜索：终端 neofetch 与侧边栏搜索框使用
export type RealStats = Strict<S['DtoRealStats']>;
export type SearchItem = Strict<S['DtoSearchItem']>;
export type SearchResult = Strict<S['DtoSearchResult']>;
export type ContributionDay = Strict<S['DtoContributionDay']>;
export type ContributionCalendar = Strict<S['DtoContributionCalendar']>;
export type CommentItem = Strict<S['DtoCommentItem']>;
export type LabCommentItem = Strict<S['DtoLabCommentItem']>;
export type LabCommentListResult = Omit<Strict<S['DtoLabCommentListResult']>, 'list'> & { list: LabCommentItem[] };
export type CommentListResult = Strict<S['DtoCommentListResult']>;

// 实验室应用：公开条目只含渲染必需字段，运维字段在 admin 侧（types/admin.ts）。
export type LabApp = Strict<S['DtoLabAppItem']>;
export type LabAppPagination = Strict<S['DtoLabAppPagination']>;
