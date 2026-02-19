"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import { Search, Loader2, FileSearch } from "lucide-react";
import { Input } from "@/components/ui/input";
import { Button } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";
import Link from "next/link";
import { api } from "@/lib/api";
import type { SearchResult } from "@/lib/api";

export default function SearchPage() {
  const [query, setQuery] = useState("");
  const [results, setResults] = useState<SearchResult[]>([]);
  const [loading, setLoading] = useState(false);
  const [searched, setSearched] = useState(false);

  async function handleSearch(e: React.FormEvent) {
    e.preventDefault();
    if (!query.trim()) return;

    setLoading(true);
    setSearched(true);

    try {
      const res = await api.search(query.trim());
      setResults(res);
    } catch {
      setResults([]);
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="max-w-3xl mx-auto px-4 sm:px-6 py-10">
      <div className="mb-8">
        <h1 className="font-serif text-3xl font-bold">Search</h1>
        <p className="text-muted-foreground mt-2">
          Find articles across all topics
        </p>
      </div>

      <form onSubmit={handleSearch} className="flex gap-2 mb-8">
        <div className="relative flex-1">
          <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-muted-foreground" />
          <Input
            type="text"
            placeholder="Search articles, topics, concepts..."
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            className="pl-10 h-11 rounded-xl"
            autoFocus
          />
        </div>
        <Button type="submit" disabled={loading} className="h-11 rounded-xl px-6">
          {loading ? <Loader2 className="w-4 h-4 animate-spin" /> : "Search"}
        </Button>
      </form>

      {/* Results */}
      {loading ? (
        <div className="text-center py-12 text-muted-foreground">
          <Loader2 className="w-8 h-8 animate-spin mx-auto mb-4" />
          <p>Searching...</p>
        </div>
      ) : searched ? (
        results.length > 0 ? (
          <div className="space-y-4">
            <p className="text-sm text-muted-foreground">
              {results.length} result{results.length === 1 ? "" : "s"} found
            </p>
            {results.map((result) => (
              <Link key={result.id} href={`/posts/${result.slug}`}>
                <Card className="border border-border/50 hover:border-primary/30 hover:shadow-md transition-all">
                  <CardContent className="p-5">
                    <h3 className="font-serif text-lg font-semibold mb-2 hover:text-primary transition-colors">
                      {result.title}
                    </h3>
                    {result.excerpt && (
                      <p className="text-sm text-muted-foreground line-clamp-2">
                        {result.excerpt}
                      </p>
                    )}
                    {result.highlight?.content && (
                      <p
                        className="text-sm text-muted-foreground mt-2 line-clamp-2"
                        dangerouslySetInnerHTML={{
                          __html: result.highlight.content.join("... "),
                        }}
                      />
                    )}
                  </CardContent>
                </Card>
              </Link>
            ))}
          </div>
        ) : (
          <div className="text-center py-16 text-muted-foreground">
            <FileSearch className="w-12 h-12 mx-auto mb-4 opacity-30" />
            <p className="font-serif text-lg">No results found</p>
            <p className="text-sm mt-1">
              Try different keywords or browse our{" "}
              <Link href="/posts" className="text-primary hover:underline">
                articles
              </Link>
            </p>
          </div>
        )
      ) : (
        <div className="text-center py-16 text-muted-foreground">
          <Search className="w-12 h-12 mx-auto mb-4 opacity-30" />
          <p className="font-serif text-lg">Start typing to search</p>
          <p className="text-sm mt-1">
            Search across all articles, topics, and concepts
          </p>
        </div>
      )}
    </div>
  );
}
