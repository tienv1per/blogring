"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { ArrowRight, Sparkles, BookOpen, Zap, Code2 } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { PostCard, PostCardSkeleton } from "@/components/cards/post-card";
import type { Post } from "@/lib/api";
import { api } from "@/lib/api";

export default function HomePage() {
  const [featured, setFeatured] = useState<Post[]>([]);
  const [recent, setRecent] = useState<Post[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    async function load() {
      try {
        const [featuredPosts, recentResult] = await Promise.all([
          api.listFeatured().catch(() => []),
          api.listPosts({ page: 1, page_size: 6 }).catch(() => ({
            posts: [],
            total: 0,
            page: 1,
            page_size: 6,
            total_page: 0,
          })),
        ]);
        setFeatured(featuredPosts);
        setRecent(recentResult.posts);
      } catch {
        // API not available — show empty state
      } finally {
        setLoading(false);
      }
    }
    load();
  }, []);

  return (
    <div>
      {/* Hero Section */}
      <section className="relative overflow-hidden">
        {/* Background gradient */}
        <div className="absolute inset-0 bg-gradient-to-b from-primary/5 via-transparent to-transparent" />
        <div className="absolute top-0 right-0 w-[500px] h-[500px] bg-primary/5 rounded-full blur-[120px]" />
        <div className="absolute bottom-0 left-0 w-[400px] h-[400px] bg-chart-3/5 rounded-full blur-[100px]" />

        <div className="relative max-w-6xl mx-auto px-4 sm:px-6 py-20 md:py-28">
          <div className="max-w-3xl">
            <Badge variant="outline" className="mb-5 px-3 py-1 text-xs font-medium bg-primary/5 border-primary/20">
              <Sparkles className="w-3 h-3 mr-1.5" />
              Engineering Research Blog
            </Badge>

            <h1 className="font-serif text-4xl sm:text-5xl md:text-6xl font-bold tracking-tight leading-[1.1] mb-6">
              Deep dives into{" "}
              <span className="gradient-text">distributed systems</span>
              <br />
              and systems engineering
            </h1>

            <p className="text-lg text-muted-foreground leading-relaxed mb-8 max-w-2xl">
              Explore consensus algorithms, storage engines, lock-free data structures,
              and high-performance computing. Written with care, backed by research papers.
            </p>

            <div className="flex flex-wrap gap-3">
              <Link href="/posts">
                <Button size="lg" className="rounded-xl gap-2 font-medium">
                  Browse articles
                  <ArrowRight className="w-4 h-4" />
                </Button>
              </Link>
              <Link href="/series">
                <Button variant="outline" size="lg" className="rounded-xl gap-2 font-medium">
                  <BookOpen className="w-4 h-4" />
                  View series
                </Button>
              </Link>
            </div>
          </div>

          {/* Feature highlights */}
          <div className="grid grid-cols-1 sm:grid-cols-3 gap-4 mt-16">
            {[
              {
                icon: <Zap className="w-5 h-5 text-amber-500" />,
                title: "Research-backed",
                desc: "Every article references academic papers and real-world implementations.",
              },
              {
                icon: <Code2 className="w-5 h-5 text-blue-500" />,
                title: "Code examples",
                desc: "Go, Rust, and C++ implementations you can actually run and learn from.",
              },
              {
                icon: <BookOpen className="w-5 h-5 text-emerald-500" />,
                title: "Deep series",
                desc: "Multi-part series that build understanding from fundamentals to advanced.",
              },
            ].map((item) => (
              <div
                key={item.title}
                className="glass-card rounded-xl p-5 flex gap-4"
              >
                <div className="w-10 h-10 rounded-lg bg-background flex items-center justify-center shrink-0">
                  {item.icon}
                </div>
                <div>
                  <h3 className="font-medium text-sm mb-1">{item.title}</h3>
                  <p className="text-xs text-muted-foreground leading-relaxed">
                    {item.desc}
                  </p>
                </div>
              </div>
            ))}
          </div>
        </div>
      </section>

      {/* Featured Posts */}
      {(loading || featured.length > 0) && (
        <section className="max-w-6xl mx-auto px-4 sm:px-6 py-12">
          <div className="flex items-center justify-between mb-8">
            <div>
              <h2 className="font-serif text-2xl font-bold">Featured</h2>
              <p className="text-sm text-muted-foreground mt-1">
                Hand-picked articles worth your time
              </p>
            </div>
            <Link href="/posts">
              <Button variant="ghost" size="sm" className="gap-1 text-muted-foreground">
                View all <ArrowRight className="w-3.5 h-3.5" />
              </Button>
            </Link>
          </div>

          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-5 stagger-children">
            {loading
              ? Array.from({ length: 3 }).map((_, i) => <PostCardSkeleton key={i} />)
              : featured.slice(0, 3).map((post) => (
                  <PostCard key={post.id} post={post} />
                ))}
          </div>
        </section>
      )}

      {/* Recent Posts */}
      <section className="max-w-6xl mx-auto px-4 sm:px-6 py-12">
        <div className="flex items-center justify-between mb-8">
          <div>
            <h2 className="font-serif text-2xl font-bold">Recent articles</h2>
            <p className="text-sm text-muted-foreground mt-1">
              Latest engineering deep-dives
            </p>
          </div>
          <Link href="/posts">
            <Button variant="ghost" size="sm" className="gap-1 text-muted-foreground">
              View all <ArrowRight className="w-3.5 h-3.5" />
            </Button>
          </Link>
        </div>

        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-5 stagger-children">
          {loading
            ? Array.from({ length: 6 }).map((_, i) => <PostCardSkeleton key={i} />)
            : recent.map((post) => <PostCard key={post.id} post={post} />)}
        </div>

        {!loading && recent.length === 0 && (
          <div className="text-center py-16 text-muted-foreground">
            <BookOpen className="w-12 h-12 mx-auto mb-4 opacity-30" />
            <p className="font-serif text-lg">No articles yet</p>
            <p className="text-sm mt-1">
              Articles will appear here once published from the admin panel.
            </p>
          </div>
        )}
      </section>
    </div>
  );
}
