export interface Tag {
  label: string;
  className: string;
}

export interface Post {
  id: string;
  slug: string;
  num: string;
  title: string;
  excerpt: string;
  date: string;
  readTime: string;
  tags: Tag[];
  published: boolean;
  views: number;
  content?: string;
}

export interface PostPagination {
  list: Post[];
  total: number;
  page: number;
  size: number;
}

export interface PrevNextPost {
  slug?: string;
  title?: string;
}

export interface PostNavigation {
  prev?: PrevNextPost | null;
  next?: PrevNextPost | null;
}

export interface ProjectLink {
  label: string;
  url: string;
}

export interface Project {
  id: string;
  slug: string;
  name: string;
  description: string;
  stars: number;
  language: string;
  langColor: string;
  tags: Tag[];
  icon: string;
  iconGradient: string;
  featured: boolean;
  updatedAt?: string;
  links?: ProjectLink[];
}

export interface ArchiveEntry {
  date: string;
  title: string;
  slug: string;
  tags: Tag[];
  readTime: string;
  dotColor: string;
}

export interface ArchiveMonth {
  month: string;
  entries: ArchiveEntry[];
}

export interface ArchiveYear {
  year: number;
  months: ArchiveMonth[];
}

export interface SitePath {
  user: string;
  host: string;
  dir: string;
}

export interface SiteAuthor {
  name: string;
  handle: string;
  role: string;
  bio: string;
  location: string;
  email: string;
  reading: string;
  listening: string;
  status: string;
  avatar: string;
}

export interface SiteStats {
  posts: string;
  reads: string;
  projects: string;
  stars: string;
}

export interface SiteSocial {
  label: string;
  url: string;
}

export interface SiteTechStack {
  name: string;
  level: number;
}

export interface SiteProjectStats {
  total: string;
  stars: string;
  forks: string;
  contributors: string;
}

export interface SiteGhStats {
  repos: number;
  stars: number;
  forks: number;
  contributions: number;
  openIssues: number;
  openPRs: number;
}

export interface SiteLanguage {
  name: string;
  pct: number;
  color: string;
}

export interface SiteTopRepo {
  name: string;
  stars: string;
}

export interface SiteInfo {
  title: string;
  description: string;
  version: string;
  path: SitePath;
  author: SiteAuthor;
  stats: SiteStats;
  social: SiteSocial[];
  techStack: SiteTechStack[];
  bootLines: string[];
  projectStats: SiteProjectStats;
  ghStats: SiteGhStats;
  languages: SiteLanguage[];
  topRepos: SiteTopRepo[];
}

export interface NavItem {
  label: string;
  path: string;
  badge?: string;
}

export interface Navigation {
  explorer: NavItem[];
  links: NavItem[];
}

export interface Category {
  label: string;
  color: string;
  count: number;
  isNew: boolean;
}

export interface ContributionDay {
  date: string;
  count: number;
  intensity: string;
}

export interface ContributionCalendar {
  total: number;
  contributions: ContributionDay[][];
  updatedAt: string;
}

export interface CommentItem {
  id: string;
  postId: string;
  author: string;
  content: string;
  createdAt: string;
}

export interface CommentListResult {
  list: CommentItem[];
  total: number;
}
