"use client";

import { useEffect, useState, use } from "react";
import Link from "next/link";
import { ArrowLeft, BookOpen, CheckCircle } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { PostCard } from "@/components/cards/post-card";
import { api } from "@/lib/api";
import type { Series, Post } from "@/lib/api";

export default function SeriesDetailPage({ params }: { params: Promise<{ slug: string }> }) {
  const { slug } = use(params);
  const [series, setSeries] = useState<Series | null>(null);
  const [posts, setPosts] = useState<Post[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  useEffect(() => {
    async function load() {
      try {
        const [s, result] = await Promise.all([
          api.getSeries(slug),
          api.listPosts({ series: slug, page_size: 50 }).catch(() => ({
            posts: [],
            total: 0,
            page: 1,
            page_size: 50,
            total_page: 0,
          })),
        ]);
        setSeries(s);
        setPosts(result.posts);
      } catch (err) {
        setError(err instanceof Error ? err.message : "Series not found");
      } finally {
        setLoading(false);
      }
    }
    load();
  }, [slug]);

  if (loading) {
    return (
      <div className="max-w-6xl mx-auto px-4 sm:px-6 py-10">
        <Skeleton className="h-8 w-48 mb-4" />
        <Skeleton className="h-12 w-full mb-4" />
        <Skeleton className="h-4 w-64 mb-8" />
      </div>
    );
  }

  if (error || !series) {
    return (
      <div className="max-w-4xl mx-auto px-4 sm:px-6 py-20 text-center">
        <h1 className="font-serif text-2xl font-bold mb-4">Series not found</h1>
        <p className="text-muted-foreground mb-6">{error}</p>
        <Link href="/series">
          <Button variant="outline" className="gap-2">
            <ArrowLeft className="w-4 h-4" /> Back to series
          </Button>
        </Link>
      </div>
    );
  }

  return (
    <div className="max-w-6xl mx-auto px-4 sm:px-6 py-10">
      {/* Back */}
      <Link href="/series" className="inline-flex items-center gap-1.5 text-sm text-muted-foreground hover:text-foreground transition-colors mb-8">
        <ArrowLeft className="w-3.5 h-3.5" /> Back to series
      </Link>

      {/* Header */}
      <div className="mb-10">
        <div className="flex items-center gap-3 mb-4">
          <div className="w-10 h-10 rounded-lg bg-primary/10 flex items-center justify-center">
            <BookOpen className="w-5 h-5 text-primary" />
          </div>
          <Badge
            variant="outline"
            className={`text-xs ${
              series.status === "completed"
                ? "border-emerald-500/30 text-emerald-600 dark:text-emerald-400"
                : "border-blue-500/30 text-blue-600 dark:text-blue-400"
            }`}
          >
            {series.status === "completed" && <CheckCircle className="w-3 h-3 mr-1" />}
            {series.status}
          </Badge>
        </div>
        <h1 className="font-serif text-3xl sm:text-4xl font-bold mb-3">{series.title}</h1>
        {series.description && (
          <p className="text-lg text-muted-foreground leading-relaxed max-w-2xl">
            {series.description}
          </p>
        )}
        <p className="text-sm text-muted-foreground mt-4">
          {posts.length} {posts.length === 1 ? "article" : "articles"} in this series
        </p>
      </div>

      {/* Cover */}
      {series.cover_image && (
        <div className="mb-10 rounded-xl overflow-hidden max-w-3xl">
          <img src={series.cover_image} alt={series.title} className="w-full h-auto" />
        </div>
      )}

      {/* Posts */}
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-5 stagger-children">
        {posts.map((post) => (
          <PostCard key={post.id} post={post} />
        ))}
      </div>

      {posts.length === 0 && (
        <div className="text-center py-16 text-muted-foreground">
          <p className="font-serif text-lg">No articles in this series yet</p>
        </div>
      )}
    </div>
  );
}
