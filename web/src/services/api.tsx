import type {
  PostPagination, Post, PostNavigation,
  Project, ArchiveYear, SiteInfo,
  Navigation, Category, ContributionCalendar,
  CommentListResult, CommentItem,
} from '../types';

const BASE_URL = process.env.REACT_APP_API_BASE_URL || 'http://localhost:3992/api';

async function publicGet<T>(path: string): Promise<T> {
  const res = await fetch(`${BASE_URL}${path}`, {
    headers: { 'Content-Type': 'application/json' },
  });
  if (!res.ok) throw new Error(`API ${res.status}: ${res.statusText}`);
  const body = await res.json();
  if (body.code !== 0) throw new Error(body.message || `API error code ${body.code}`);
  return body.data as T;
}

async function publicPost<T>(path: string, payload?: unknown): Promise<T> {
  const res = await fetch(`${BASE_URL}${path}`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: payload ? JSON.stringify(payload) : undefined,
  });
  if (!res.ok) throw new Error(`API ${res.status}: ${res.statusText}`);
  const body = await res.json();
  if (body.code !== 0) throw new Error(body.message || `API error code ${body.code}`);
  return body.data as T;
}

// ===== Posts =====

export async function fetchPosts(page = 1, size = 10): Promise<PostPagination> {
  return publicGet<PostPagination>(`/posts?page=${page}&size=${size}`);
}

export async function fetchPost(slug: string): Promise<Post | null> {
  try {
    return await publicGet<Post>(`/posts/${slug}`);
  } catch {
    return null;
  }
}

export async function fetchFeaturedPost(): Promise<Post | null> {
  try {
    return await publicGet<Post>('/posts/featured');
  } catch {
    return null;
  }
}

export async function fetchRelatedPosts(slug: string, limit = 4): Promise<Post[]> {
  return publicGet<Post[]>(`/posts/${slug}/related?limit=${limit}`);
}

export async function fetchPrevNext(slug: string): Promise<PostNavigation> {
  return publicGet<PostNavigation>(`/posts/${slug}/prev-next`);
}

export async function fetchPostComments(slug: string): Promise<CommentListResult> {
  return publicGet<CommentListResult>(`/posts/${slug}/comments`);
}

// ===== Projects =====

export async function fetchProjects(language?: string): Promise<Project[]> {
  const qs = language ? `?language=${language}` : '';
  return publicGet<Project[]>(`/projects${qs}`);
}

export async function fetchFeaturedProject(): Promise<Project | null> {
  try {
    return await publicGet<Project>('/projects/featured');
  } catch {
    return null;
  }
}

// ===== Archive =====

export async function fetchArchive(): Promise<ArchiveYear[]> {
  return publicGet<ArchiveYear[]>('/archive');
}

// ===== Site =====

export async function fetchSite(): Promise<SiteInfo> {
  return publicGet<SiteInfo>('/site');
}

export async function fetchNavigation(): Promise<Navigation> {
  return publicGet<Navigation>('/navigation');
}

export async function fetchStats(): Promise<{ posts: string; reads: string; projects: string; stars: string }> {
  return publicGet('/stats');
}

export async function fetchTags(): Promise<{ label: string; className: string }[]> {
  return publicGet('/tags');
}

export async function fetchCategories(): Promise<Category[]> {
  return publicGet<Category[]>('/categories');
}

// ===== Contribution =====

export async function fetchContribution(): Promise<ContributionCalendar> {
  return publicGet<ContributionCalendar>('/contribution');
}

// ===== Comments =====

export async function createComment(postId: string, author: string, content: string, email?: string): Promise<CommentItem> {
  return publicPost<CommentItem>('/comments', { postId, author, content, email });
}
