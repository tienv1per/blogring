import Link from "next/link";
import { BookOpen, ArrowRight } from "lucide-react";
import { Card, CardContent } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import type { Series } from "@/lib/api";

export function SeriesCard({ series }: { series: Series }) {
  return (
    <Link href={`/series/${series.slug}`}>
      <Card className="group h-full border border-border/50 bg-card hover:border-primary/30 hover:shadow-lg hover:shadow-primary/5 transition-all duration-300 overflow-hidden">
        {series.cover_image && (
          <div className="aspect-[21/9] overflow-hidden">
            <img
              src={series.cover_image}
              alt={series.title}
              className="w-full h-full object-cover transition-transform duration-500 group-hover:scale-105"
            />
          </div>
        )}
        <CardContent className="p-5 flex flex-col gap-3">
          <div className="flex items-center gap-2">
            <div className="w-8 h-8 rounded-lg bg-primary/10 flex items-center justify-center">
              <BookOpen className="w-4 h-4 text-primary" />
            </div>
            <Badge
              variant="outline"
              className={`text-[0.6875rem] ${
                series.status === "completed"
                  ? "border-emerald-500/30 text-emerald-600 dark:text-emerald-400"
                  : "border-blue-500/30 text-blue-600 dark:text-blue-400"
              }`}
            >
              {series.status}
            </Badge>
          </div>

          <h3 className="font-serif text-lg font-semibold leading-tight group-hover:text-primary transition-colors">
            {series.title}
          </h3>

          {series.description && (
            <p className="text-sm text-muted-foreground leading-relaxed line-clamp-2">
              {series.description}
            </p>
          )}

          <div className="flex items-center gap-1.5 text-sm text-primary mt-auto pt-1 opacity-0 group-hover:opacity-100 transition-opacity">
            View series <ArrowRight className="w-3.5 h-3.5" />
          </div>
        </CardContent>
      </Card>
    </Link>
  );
}
