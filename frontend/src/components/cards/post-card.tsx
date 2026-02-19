import Link from "next/link";
import { Calendar, Clock, Eye } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Card, CardContent } from "@/components/ui/card";
import type { Post } from "@/lib/api";

function formatDate(dateStr: string) {
  return new Date(dateStr).toLocaleDateString("en-US", {
    year: "numeric",
    month: "short",
    day: "numeric",
  });
}

const difficultyColors: Record<string, string> = {
  beginner: "bg-emerald-500/15 text-emerald-700 dark:text-emerald-400 border-emerald-500/20",
  intermediate: "bg-blue-500/15 text-blue-700 dark:text-blue-400 border-blue-500/20",
  advanced: "bg-amber-500/15 text-amber-700 dark:text-amber-400 border-amber-500/20",
  expert: "bg-rose-500/15 text-rose-700 dark:text-rose-400 border-rose-500/20",
};

export function PostCard({ post }: { post: Post }) {
  return (
    <Link href={`/posts/${post.slug}`}>
      <Card className="group h-full border border-border/50 bg-card hover:border-primary/30 hover:shadow-lg hover:shadow-primary/5 transition-all duration-300 overflow-hidden">
        {/* Cover Image */}
        {post.cover_image && (
          <div className="aspect-[16/9] overflow-hidden">
            <img
              src={post.cover_image}
              alt={post.title}
              className="w-full h-full object-cover transition-transform duration-500 group-hover:scale-105"
            />
          </div>
        )}

        <CardContent className="p-5 flex flex-col gap-3">
          {/* Tags */}
          <div className="flex flex-wrap gap-1.5">
            {post.tags?.slice(0, 3).map((tag) => (
              <Badge
                key={tag.id}
                variant="outline"
                className="text-[0.6875rem] font-medium py-0 px-2 rounded-md"
                style={{
                  borderColor: tag.color ? `${tag.color}40` : undefined,
                  color: tag.color || undefined,
                  backgroundColor: tag.color ? `${tag.color}10` : undefined,
                }}
              >
                {tag.name}
              </Badge>
            ))}
          </div>

          {/* Title */}
          <h3 className="font-serif text-lg font-semibold leading-tight group-hover:text-primary transition-colors line-clamp-2">
            {post.title}
          </h3>

          {/* Excerpt */}
          {(post.excerpt || post.subtitle) && (
            <p className="text-sm text-muted-foreground leading-relaxed line-clamp-3">
              {post.excerpt || post.subtitle}
            </p>
          )}

          {/* Meta */}
          <div className="flex items-center gap-4 text-xs text-muted-foreground mt-auto pt-2">
            <span className="flex items-center gap-1">
              <Calendar className="w-3 h-3" />
              {post.published_at
                ? formatDate(post.published_at)
                : formatDate(post.created_at)}
            </span>
            {post.reading_time && (
              <span className="flex items-center gap-1">
                <Clock className="w-3 h-3" />
                {post.reading_time} min
              </span>
            )}
            {post.view_count > 0 && (
              <span className="flex items-center gap-1">
                <Eye className="w-3 h-3" />
                {post.view_count.toLocaleString()}
              </span>
            )}
            <Badge
              variant="outline"
              className={`text-[0.625rem] py-0 px-1.5 ml-auto ${
                difficultyColors[post.difficulty] || ""
              }`}
            >
              {post.difficulty}
            </Badge>
          </div>
        </CardContent>
      </Card>
    </Link>
  );
}

export function PostCardSkeleton() {
  return (
    <Card className="h-full border border-border/50">
      <CardContent className="p-5 flex flex-col gap-3">
        <div className="flex gap-1.5">
          <div className="h-5 w-12 bg-muted rounded animate-pulse" />
          <div className="h-5 w-16 bg-muted rounded animate-pulse" />
        </div>
        <div className="h-6 w-full bg-muted rounded animate-pulse" />
        <div className="h-6 w-3/4 bg-muted rounded animate-pulse" />
        <div className="h-4 w-full bg-muted rounded animate-pulse" />
        <div className="h-4 w-2/3 bg-muted rounded animate-pulse" />
        <div className="flex gap-4 mt-auto pt-2">
          <div className="h-3 w-20 bg-muted rounded animate-pulse" />
          <div className="h-3 w-16 bg-muted rounded animate-pulse" />
        </div>
      </CardContent>
    </Card>
  );
}
