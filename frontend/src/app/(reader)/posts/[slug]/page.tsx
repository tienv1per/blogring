"use client";

import { useEffect, useState, useCallback, use } from "react";
import Link from "next/link";
import { Calendar, Clock, Eye, ArrowLeft, ChevronLeft, ChevronRight, User } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Separator } from "@/components/ui/separator";
import { Skeleton } from "@/components/ui/skeleton";
import { api } from "@/lib/api";
import type { Post } from "@/lib/api";

function formatDate(dateStr: string) {
  return new Date(dateStr).toLocaleDateString("en-US", {
    year: "numeric",
    month: "long",
    day: "numeric",
  });
}

const difficultyColors: Record<string, string> = {
  beginner: "bg-emerald-500/15 text-emerald-700 dark:text-emerald-400 border-emerald-500/20",
  intermediate: "bg-blue-500/15 text-blue-700 dark:text-blue-400 border-blue-500/20",
  advanced: "bg-amber-500/15 text-amber-700 dark:text-amber-400 border-amber-500/20",
  expert: "bg-rose-500/15 text-rose-700 dark:text-rose-400 border-rose-500/20",
};

function ReadingProgressBar() {
  const [progress, setProgress] = useState(0);

  useEffect(() => {
    function handleScroll() {
      const scrollTop = window.scrollY;
      const docHeight = document.documentElement.scrollHeight - window.innerHeight;
      setProgress(docHeight > 0 ? (scrollTop / docHeight) * 100 : 0);
    }
    window.addEventListener("scroll", handleScroll);
    return () => window.removeEventListener("scroll", handleScroll);
  }, []);

  return <div className="reading-progress" style={{ width: `${progress}%` }} />;
}

function TableOfContents({ html }: { html: string }) {
  const [headings, setHeadings] = useState<{ id: string; text: string; level: number }[]>([]);
  const [activeId, setActiveId] = useState("");

  useEffect(() => {
    const parser = new DOMParser();
    const doc = parser.parseFromString(html, "text/html");
    const items: { id: string; text: string; level: number }[] = [];
    doc.querySelectorAll("h2, h3").forEach((el, idx) => {
      const id = el.textContent?.toLowerCase().replace(/[^a-z0-9]+/g, "-").replace(/(^-|-$)/g, "") || `heading-${idx}`;
      items.push({
        id,
        text: el.textContent || "",
        level: el.tagName === "H2" ? 2 : 3,
      });
    });
    setHeadings(items);
  }, [html]);

  useEffect(() => {
    const observer = new IntersectionObserver(
      (entries) => {
        entries.forEach((entry) => {
          if (entry.isIntersecting) {
            setActiveId(entry.target.id);
          }
        });
      },
      { threshold: 0.5, rootMargin: "-80px 0px -70% 0px" }
    );

    headings.forEach((h) => {
      const el = document.getElementById(h.id);
      if (el) observer.observe(el);
    });

    return () => observer.disconnect();
  }, [headings]);

  if (headings.length < 2) return null;

  return (
    <nav className="hidden xl:block sticky top-24 w-56 shrink-0">
      <h4 className="text-xs font-semibold uppercase tracking-wider text-muted-foreground mb-3">
        On this page
      </h4>
      <ul className="space-y-1 text-sm">
        {headings.map((h) => (
          <li key={h.id}>
            <a
              href={`#${h.id}`}
              className={`block py-1 border-l-2 transition-colors ${
                h.level === 3 ? "pl-5" : "pl-3"
              } ${
                activeId === h.id
                  ? "border-primary text-primary"
                  : "border-transparent text-muted-foreground hover:text-foreground hover:border-border"
              }`}
            >
              {h.text}
            </a>
          </li>
        ))}
      </ul>
    </nav>
  );
}

export default function ArticlePage({ params }: { params: Promise<{ slug: string }> }) {
  const { slug } = use(params);
  const [post, setPost] = useState<Post | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  useEffect(() => {
    api
      .getPost(slug)
      .then(setPost)
      .catch((err) => setError(err.message))
      .finally(() => setLoading(false));
  }, [slug]);

  const addHeadingIds = useCallback((html: string) => {
    let counter = 0;
    return html.replace(/<(h[23])[^>]*>(.*?)<\/\1>/gi, (match, tag, content) => {
      const id = content
        .replace(/<[^>]+>/g, "")
        .toLowerCase()
        .replace(/[^a-z0-9]+/g, "-")
        .replace(/(^-|-$)/g, "") || `heading-${counter++}`;
      return `<${tag} id="${id}">${content}</${tag}>`;
    });
  }, []);

  if (loading) {
    return (
      <div className="max-w-4xl mx-auto px-4 sm:px-6 py-10">
        <Skeleton className="h-8 w-64 mb-4" />
        <Skeleton className="h-12 w-full mb-4" />
        <Skeleton className="h-4 w-48 mb-8" />
        {Array.from({ length: 8 }).map((_, i) => (
          <Skeleton key={i} className="h-4 w-full mb-3" />
        ))}
      </div>
    );
  }

  if (error || !post) {
    return (
      <div className="max-w-4xl mx-auto px-4 sm:px-6 py-20 text-center">
        <h1 className="font-serif text-2xl font-bold mb-4">Article not found</h1>
        <p className="text-muted-foreground mb-6">{error || "The article you're looking for doesn't exist."}</p>
        <Link href="/posts">
          <Button variant="outline" className="gap-2">
            <ArrowLeft className="w-4 h-4" /> Back to articles
          </Button>
        </Link>
      </div>
    );
  }

  const contentHtml = post.content_html ? addHeadingIds(post.content_html) : `<div>${post.content}</div>`;

  return (
    <>
      <ReadingProgressBar />

      <article className="max-w-6xl mx-auto px-4 sm:px-6 py-10">
        {/* Back link */}
        <Link href="/posts" className="inline-flex items-center gap-1.5 text-sm text-muted-foreground hover:text-foreground transition-colors mb-8">
          <ArrowLeft className="w-3.5 h-3.5" /> Back to articles
        </Link>

        {/* Header */}
        <header className="max-w-3xl mb-10">
          {/* Tags */}
          <div className="flex flex-wrap gap-2 mb-4">
            {post.tags?.map((tag) => (
              <Link key={tag.id} href={`/tags/${tag.slug}`}>
                <Badge
                  variant="outline"
                  className="text-xs rounded-md"
                  style={{
                    borderColor: tag.color ? `${tag.color}40` : undefined,
                    color: tag.color || undefined,
                    backgroundColor: tag.color ? `${tag.color}10` : undefined,
                  }}
                >
                  {tag.name}
                </Badge>
              </Link>
            ))}
            <Badge variant="outline" className={`text-xs rounded-md ${difficultyColors[post.difficulty] || ""}`}>
              {post.difficulty}
            </Badge>
          </div>

          <h1 className="font-serif text-3xl sm:text-4xl font-bold leading-tight mb-3">
            {post.title}
          </h1>

          {post.subtitle && (
            <p className="text-lg text-muted-foreground mb-4">{post.subtitle}</p>
          )}

          <div className="flex items-center gap-4 text-sm text-muted-foreground">
            <span className="flex items-center gap-1.5">
              <User className="w-3.5 h-3.5" />
              {post.admin?.display_name || "Author"}
            </span>
            <span className="flex items-center gap-1.5">
              <Calendar className="w-3.5 h-3.5" />
              {post.published_at ? formatDate(post.published_at) : formatDate(post.created_at)}
            </span>
            {post.reading_time && (
              <span className="flex items-center gap-1.5">
                <Clock className="w-3.5 h-3.5" />
                {post.reading_time} min read
              </span>
            )}
            <span className="flex items-center gap-1.5">
              <Eye className="w-3.5 h-3.5" />
              {post.view_count.toLocaleString()} views
            </span>
          </div>
        </header>

        {/* Cover Image */}
        {post.cover_image && (
          <div className="max-w-3xl mb-10 rounded-xl overflow-hidden">
            <img
              src={post.cover_image}
              alt={post.title}
              className="w-full h-auto"
            />
          </div>
        )}

        {/* Content + ToC */}
        <div className="flex gap-10">
          <div
            className="prose-blogring flex-1 max-w-3xl min-w-0"
            dangerouslySetInnerHTML={{ __html: contentHtml }}
          />
          <TableOfContents html={contentHtml} />
        </div>

        {/* Series Navigation */}
        {post.series && (
          <>
            <Separator className="my-10 max-w-3xl" />
            <div className="max-w-3xl p-5 bg-card rounded-xl border border-border/50">
              <p className="text-xs text-muted-foreground uppercase tracking-wider mb-2">
                Part of series
              </p>
              <Link href={`/series/${post.series.slug}`} className="font-serif text-lg font-semibold hover:text-primary transition-colors">
                {post.series.title}
              </Link>
              <div className="flex gap-3 mt-4">
                <Button variant="outline" size="sm" className="gap-1 rounded-lg" disabled>
                  <ChevronLeft className="w-3.5 h-3.5" /> Previous
                </Button>
                <Button variant="outline" size="sm" className="gap-1 rounded-lg" disabled>
                  Next <ChevronRight className="w-3.5 h-3.5" />
                </Button>
              </div>
            </div>
          </>
        )}

        {/* Category */}
        {post.category && (
          <div className="max-w-3xl mt-6">
            <Link href={`/categories/${post.category.slug}`}>
              <Badge variant="secondary" className="text-xs">
                📁 {post.category.name}
              </Badge>
            </Link>
          </div>
        )}
      </article>
    </>
  );
}
