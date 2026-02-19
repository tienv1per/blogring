const API_BASE = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080";

interface FetchOptions extends RequestInit {
  token?: string;
}

async function fetchAPI<T>(endpoint: string, options: FetchOptions = {}): Promise<T> {
  const { token, headers: customHeaders, ...rest } = options;

  const headers: Record<string, string> = {
    "Content-Type": "application/json",
    ...((customHeaders as Record<string, string>) || {}),
  };

  if (token) {
    headers["Authorization"] = `Bearer ${token}`;
  }

  const res = await fetch(`${API_BASE}${endpoint}`, {
    headers,
    ...rest,
  });

  if (!res.ok) {
    const error = await res.json().catch(() => ({ error: res.statusText }));
    throw new Error(error.error || `API Error: ${res.status}`);
  }

  return res.json();
}

// ============ Types ============

export interface Admin {
  id: number;
  username: string;
  display_name: string;
  avatar_url?: string;
  bio?: string;
  role: string;
}

export interface Tag {
  id: number;
  name: string;
  slug: string;
  color?: string;
}

export interface Category {
  id: number;
  name: string;
  slug: string;
  description?: string;
  icon?: string;
}

export interface Series {
  id: number;
  title: string;
  slug: string;
  description?: string;
  cover_image?: string;
  status: string;
  admin_id?: number;
  admin?: Admin;
  created_at: string;
  updated_at: string;
}

export interface Post {
  id: number;
  title: string;
  slug: string;
  subtitle?: string;
  excerpt?: string;
  content: string;
  content_html?: string;
  cover_image?: string;
  admin_id: number;
  admin?: Admin;
  category_id?: number;
  category?: Category;
  series_id?: number;
  series?: Series;
  series_order?: number;
  difficulty: string;
  reading_time?: number;
  status: string;
  featured: boolean;
  view_count: number;
  published_at?: string;
  created_at: string;
  updated_at: string;
  tags?: Tag[];
  meta_title?: string;
  meta_description?: string;
}

export interface PostListResponse {
  posts: Post[];
  total: number;
  page: number;
  page_size: number;
  total_page: number;
}

export interface Reference {
  id: number;
  post_id: number;
  ref_key: string;
  title: string;
  authors?: string;
  url?: string;
  year?: number;
  description?: string;
  sort_order: number;
}

export interface PostVersion {
  id: number;
  post_id: number;
  version: number;
  content: string;
  change_log?: string;
  created_at: string;
}

export interface LoginResponse {
  token: string;
  admin: Admin;
}

export interface SearchResult {
  id: string;
  title: string;
  slug: string;
  excerpt: string;
  highlight: Record<string, string[]>;
}

// ============ Public API ============

export const api = {
  // Posts
  listPosts: (params?: {
    page?: number;
    page_size?: number;
    status?: string;
    category?: string;
    tag?: string;
    series?: string;
    difficulty?: string;
  }) => {
    const searchParams = new URLSearchParams();
    if (params) {
      Object.entries(params).forEach(([key, value]) => {
        if (value !== undefined && value !== "") {
          searchParams.set(key, String(value));
        }
      });
    }
    const qs = searchParams.toString();
    return fetchAPI<PostListResponse>(`/api/posts${qs ? `?${qs}` : ""}`);
  },

  getPost: (slug: string) => fetchAPI<Post>(`/api/posts/${slug}`),

  listFeatured: () => fetchAPI<Post[]>(`/api/posts/featured`),

  // Series
  listSeries: () => fetchAPI<Series[]>(`/api/series`),
  getSeries: (slug: string) => fetchAPI<Series>(`/api/series/${slug}`),

  // Tags & Categories
  listTags: () => fetchAPI<Tag[]>(`/api/tags`),
  listCategories: () => fetchAPI<Category[]>(`/api/categories`),

  // Search
  search: (q: string) => fetchAPI<SearchResult[]>(`/api/search?q=${encodeURIComponent(q)}`),
};

// ============ Admin API ============

export const adminApi = {
  login: (username: string, password: string) =>
    fetchAPI<LoginResponse>("/api/auth/login", {
      method: "POST",
      body: JSON.stringify({ username, password }),
    }),

  getProfile: (token: string) =>
    fetchAPI<Admin>("/api/admin/profile", { token }),

  // Posts
  listPosts: (token: string, params?: { page?: number; page_size?: number; status?: string }) => {
    const searchParams = new URLSearchParams();
    if (params) {
      Object.entries(params).forEach(([key, value]) => {
        if (value !== undefined && value !== "") searchParams.set(key, String(value));
      });
    }
    const qs = searchParams.toString();
    return fetchAPI<PostListResponse>(`/api/admin/posts${qs ? `?${qs}` : ""}`, { token });
  },

  getPost: (token: string, id: number) =>
    fetchAPI<Post>(`/api/admin/posts/${id}`, { token }),

  createPost: (token: string, data: Record<string, unknown>) =>
    fetchAPI<Post>("/api/admin/posts", { method: "POST", body: JSON.stringify(data), token }),

  updatePost: (token: string, id: number, data: Record<string, unknown>) =>
    fetchAPI<Post>(`/api/admin/posts/${id}`, { method: "PUT", body: JSON.stringify(data), token }),

  deletePost: (token: string, id: number) =>
    fetchAPI<void>(`/api/admin/posts/${id}`, { method: "DELETE", token }),

  getVersions: (token: string, id: number) =>
    fetchAPI<PostVersion[]>(`/api/admin/posts/${id}/versions`, { token }),

  // Series
  createSeries: (token: string, data: Record<string, unknown>) =>
    fetchAPI<Series>("/api/admin/series", { method: "POST", body: JSON.stringify(data), token }),

  updateSeries: (token: string, id: number, data: Record<string, unknown>) =>
    fetchAPI<Series>(`/api/admin/series/${id}`, { method: "PUT", body: JSON.stringify(data), token }),

  // Tags & Categories
  createTag: (token: string, data: Record<string, unknown>) =>
    fetchAPI<Tag>("/api/admin/tags", { method: "POST", body: JSON.stringify(data), token }),

  createCategory: (token: string, data: Record<string, unknown>) =>
    fetchAPI<Category>("/api/admin/categories", { method: "POST", body: JSON.stringify(data), token }),

  // Auth
  createAdmin: (token: string, data: Record<string, unknown>) =>
    fetchAPI<Admin>("/api/admin/accounts", { method: "POST", body: JSON.stringify(data), token }),

  listAdmins: (token: string) =>
    fetchAPI<Admin[]>("/api/admin/accounts", { token }),

  // Upload
  uploadImage: async (token: string, file: File) => {
    const formData = new FormData();
    formData.append("image", file);

    const res = await fetch(`${API_BASE}/api/admin/upload`, {
      method: "POST",
      headers: { Authorization: `Bearer ${token}` },
      body: formData,
    });

    if (!res.ok) throw new Error("Upload failed");
    return res.json() as Promise<{ url: string }>;
  },
};
