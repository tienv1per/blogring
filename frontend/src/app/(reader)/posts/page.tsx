"use client";

import { Suspense, useEffect, useState } from "react";
import { useSearchParams, useRouter } from "next/navigation";
import { PostCard, PostCardSkeleton } from "@/components/cards/post-card";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { ChevronLeft, ChevronRight, SlidersHorizontal, BookOpen } from "lucide-react";
import { api } from "@/lib/api";
import type { Post, Category, Tag } from "@/lib/api";

function PostsContent() {
  const searchParams = useSearchParams();
  const router = useRouter();
  const [posts, setPosts] = useState<Post[]>([]);
  const [total, setTotal] = useState(0);
  const [totalPages, setTotalPages] = useState(0);
  const [loading, setLoading] = useState(true);
  const [categories, setCategories] = useState<Category[]>([]);
  const [tags, setTags] = useState<Tag[]>([]);

  const page = Number(searchParams.get("page")) || 1;
  const category = searchParams.get("category") || "";
  const tag = searchParams.get("tag") || "";
  const difficulty = searchParams.get("difficulty") || "";

  useEffect(() => {
    Promise.all([
      api.listCategories().catch(() => []),
      api.listTags().catch(() => []),
    ]).then(([cats, tgs]) => {
      setCategories(cats);
      setTags(tgs);
    });
  }, []);

  useEffect(() => {
    setLoading(true);
    api
      .listPosts({ page, page_size: 9, category, tag, difficulty })
      .then((res) => {
        setPosts(res.posts);
        setTotal(res.total);
        setTotalPages(res.total_page);
      })
      .catch(() => {
        setPosts([]);
        setTotal(0);
        setTotalPages(0);
      })
      .finally(() => setLoading(false));
  }, [page, category, tag, difficulty]);

  function setFilter(key: string, value: string) {
    const params = new URLSearchParams(searchParams.toString());
    if (value && value !== "all") {
      params.set(key, value);
    } else {
      params.delete(key);
    }
    params.delete("page");
    router.push(`/posts?${params.toString()}`);
  }

  function goPage(p: number) {
    const params = new URLSearchParams(searchParams.toString());
    params.set("page", String(p));
    router.push(`/posts?${params.toString()}`);
  }

  return (
    <div className="max-w-6xl mx-auto px-4 sm:px-6 py-10">
      {/* Header */}
      <div className="mb-8">
        <h1 className="font-serif text-3xl font-bold">All articles</h1>
        <p className="text-muted-foreground mt-2">
          {total > 0 ? `${total} articles published` : "Browse our collection of engineering articles"}
        </p>
      </div>

      {/* Filters */}
      <div className="flex flex-wrap items-center gap-3 mb-8 p-4 bg-card rounded-xl border border-border/50">
        <SlidersHorizontal className="w-4 h-4 text-muted-foreground" />

        <Select value={category || "all"} onValueChange={(v) => setFilter("category", v)}>
          <SelectTrigger className="w-44 h-9 text-sm rounded-lg">
            <SelectValue placeholder="Category" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="all">All categories</SelectItem>
            {categories.map((c) => (
              <SelectItem key={c.id} value={c.slug}>{c.name}</SelectItem>
            ))}
          </SelectContent>
        </Select>

        <Select value={difficulty || "all"} onValueChange={(v) => setFilter("difficulty", v)}>
          <SelectTrigger className="w-40 h-9 text-sm rounded-lg">
            <SelectValue placeholder="Difficulty" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="all">All levels</SelectItem>
            <SelectItem value="beginner">Beginner</SelectItem>
            <SelectItem value="intermediate">Intermediate</SelectItem>
            <SelectItem value="advanced">Advanced</SelectItem>
            <SelectItem value="expert">Expert</SelectItem>
          </SelectContent>
        </Select>

        {/* Active tag filter */}
        {tag && (
          <Badge
            variant="secondary"
            className="cursor-pointer gap-1"
            onClick={() => setFilter("tag", "")}
          >
            Tag: {tag} ✕
          </Badge>
        )}
      </div>

      {/* Tag cloud */}
      {tags.length > 0 && (
        <div className="flex flex-wrap gap-2 mb-8">
          {tags.map((t) => (
            <Badge
              key={t.id}
              variant={tag === t.slug ? "default" : "outline"}
              className="cursor-pointer text-xs py-0.5 px-2.5 rounded-md transition-colors"
              onClick={() => setFilter("tag", tag === t.slug ? "" : t.slug)}
              style={{
                borderColor: t.color ? `${t.color}40` : undefined,
                ...(tag !== t.slug && t.color
                  ? { color: t.color, backgroundColor: `${t.color}10` }
                  : {}),
              }}
            >
              {t.name}
            </Badge>
          ))}
        </div>
      )}

      {/* Posts Grid */}
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-5">
        {loading
          ? Array.from({ length: 9 }).map((_, i) => <PostCardSkeleton key={i} />)
          : posts.map((post) => <PostCard key={post.id} post={post} />)}
      </div>

      {!loading && posts.length === 0 && (
        <div className="text-center py-16 text-muted-foreground">
          <BookOpen className="w-12 h-12 mx-auto mb-4 opacity-30" />
          <p className="font-serif text-lg">No articles found</p>
          <p className="text-sm mt-1">Try adjusting your filters or check back later.</p>
        </div>
      )}

      {/* Pagination */}
      {totalPages > 1 && (
        <div className="flex items-center justify-center gap-2 mt-10">
          <Button
            variant="outline"
            size="sm"
            disabled={page <= 1}
            onClick={() => goPage(page - 1)}
            className="rounded-lg"
          >
            <ChevronLeft className="w-4 h-4" />
          </Button>

          {Array.from({ length: totalPages }, (_, i) => i + 1)
            .filter((p) =>
              p === 1 || p === totalPages || Math.abs(p - page) <= 2
            )
            .map((p, idx, arr) => (
              <span key={p}>
                {idx > 0 && arr[idx - 1] !== p - 1 && (
                  <span className="text-muted-foreground text-sm mx-1">…</span>
                )}
                <Button
                  variant={p === page ? "default" : "outline"}
                  size="sm"
                  className="w-9 rounded-lg"
                  onClick={() => goPage(p)}
                >
                  {p}
                </Button>
              </span>
            ))}

          <Button
            variant="outline"
            size="sm"
            disabled={page >= totalPages}
            onClick={() => goPage(page + 1)}
            className="rounded-lg"
          >
            <ChevronRight className="w-4 h-4" />
          </Button>
        </div>
      )}
    </div>
  );
}

export default function PostsPage() {
  return (
    <Suspense
      fallback={
        <div className="max-w-6xl mx-auto px-4 sm:px-6 py-10">
          <div className="mb-8">
            <h1 className="font-serif text-3xl font-bold">All articles</h1>
          </div>
          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-5">
            {Array.from({ length: 9 }).map((_, i) => (
              <PostCardSkeleton key={i} />
            ))}
          </div>
        </div>
      }
    >
      <PostsContent />
    </Suspense>
  );
}
