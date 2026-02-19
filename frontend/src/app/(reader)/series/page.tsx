"use client";

import { useEffect, useState } from "react";
import { SeriesCard } from "@/components/cards/series-card";
import { Skeleton } from "@/components/ui/skeleton";
import { BookOpen } from "lucide-react";
import { api } from "@/lib/api";
import type { Series } from "@/lib/api";

export default function SeriesListPage() {
  const [series, setSeries] = useState<Series[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    api
      .listSeries()
      .then(setSeries)
      .catch(() => setSeries([]))
      .finally(() => setLoading(false));
  }, []);

  return (
    <div className="max-w-6xl mx-auto px-4 sm:px-6 py-10">
      <div className="mb-8">
        <h1 className="font-serif text-3xl font-bold">Series</h1>
        <p className="text-muted-foreground mt-2">
          Multi-part deep dives into complex topics
        </p>
      </div>

      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-5 stagger-children">
        {loading
          ? Array.from({ length: 6 }).map((_, i) => (
              <div key={i} className="border rounded-xl p-5 space-y-3">
                <Skeleton className="h-6 w-32" />
                <Skeleton className="h-5 w-full" />
                <Skeleton className="h-4 w-3/4" />
              </div>
            ))
          : series.map((s) => <SeriesCard key={s.id} series={s} />)}
      </div>

      {!loading && series.length === 0 && (
        <div className="text-center py-16 text-muted-foreground">
          <BookOpen className="w-12 h-12 mx-auto mb-4 opacity-30" />
          <p className="font-serif text-lg">No series yet</p>
          <p className="text-sm mt-1">Series will appear here once created from the admin panel.</p>
        </div>
      )}
    </div>
  );
}
