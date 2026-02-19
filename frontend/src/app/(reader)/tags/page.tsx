"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { Badge } from "@/components/ui/badge";
import { Skeleton } from "@/components/ui/skeleton";
import { TagIcon } from "lucide-react";
import { api } from "@/lib/api";
import type { Tag } from "@/lib/api";

export default function TagsPage() {
  const [tags, setTags] = useState<Tag[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    api
      .listTags()
      .then(setTags)
      .catch(() => setTags([]))
      .finally(() => setLoading(false));
  }, []);

  return (
    <div className="max-w-6xl mx-auto px-4 sm:px-6 py-10">
      <div className="mb-8">
        <h1 className="font-serif text-3xl font-bold">Tags</h1>
        <p className="text-muted-foreground mt-2">Browse articles by topic</p>
      </div>

      {loading ? (
        <div className="flex flex-wrap gap-3">
          {Array.from({ length: 12 }).map((_, i) => (
            <Skeleton key={i} className="h-10 w-24 rounded-lg" />
          ))}
        </div>
      ) : tags.length > 0 ? (
        <div className="flex flex-wrap gap-3">
          {tags.map((tag) => (
            <Link key={tag.id} href={`/posts?tag=${tag.slug}`}>
              <Badge
                variant="outline"
                className="text-sm py-2 px-4 rounded-lg cursor-pointer hover:shadow-md transition-all hover:scale-105"
                style={{
                  borderColor: tag.color ? `${tag.color}40` : undefined,
                  color: tag.color || undefined,
                  backgroundColor: tag.color ? `${tag.color}08` : undefined,
                }}
              >
                {tag.name}
              </Badge>
            </Link>
          ))}
        </div>
      ) : (
        <div className="text-center py-16 text-muted-foreground">
          <TagIcon className="w-12 h-12 mx-auto mb-4 opacity-30" />
          <p className="font-serif text-lg">No tags yet</p>
        </div>
      )}
    </div>
  );
}
