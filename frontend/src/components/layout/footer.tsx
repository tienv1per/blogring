import Link from "next/link";
import { BookOpen, Github, Linkedin, Globe } from "lucide-react";
import { Separator } from "@/components/ui/separator";

export function Footer() {
  return (
    <footer className="border-t border-border bg-card/50">
      <div className="max-w-6xl mx-auto px-4 sm:px-6 py-12">
        <div className="grid grid-cols-1 md:grid-cols-4 gap-8">
          {/* Brand */}
          <div className="md:col-span-2">
            <Link href="/" className="flex items-center gap-2.5 mb-4">
              <div className="w-8 h-8 rounded-lg bg-primary flex items-center justify-center">
                <BookOpen className="w-4 h-4 text-primary-foreground" />
              </div>
              <span className="font-serif text-xl font-bold">BlogRing</span>
            </Link>
            <p className="text-sm text-muted-foreground leading-relaxed max-w-md">
              Deep-dive engineering articles on distributed systems, consensus algorithms,
              storage engines, and high-performance computing. Written by engineers, for engineers.
            </p>
            <div className="flex items-center gap-3 mt-5">
              <a
                href="https://github.com"
                target="_blank"
                rel="noopener noreferrer"
                className="w-9 h-9 rounded-lg bg-accent flex items-center justify-center text-muted-foreground hover:text-foreground hover:bg-accent/80 transition-colors"
              >
                <Github className="w-4 h-4" />
              </a>
              <a
                href="https://linkedin.com"
                target="_blank"
                rel="noopener noreferrer"
                className="w-9 h-9 rounded-lg bg-accent flex items-center justify-center text-muted-foreground hover:text-foreground hover:bg-accent/80 transition-colors"
              >
                <Linkedin className="w-4 h-4" />
              </a>
              <a
                href="/"
                className="w-9 h-9 rounded-lg bg-accent flex items-center justify-center text-muted-foreground hover:text-foreground hover:bg-accent/80 transition-colors"
              >
                <Globe className="w-4 h-4" />
              </a>
            </div>
          </div>

          {/* Links */}
          <div>
            <h4 className="font-serif font-semibold text-sm mb-4">Content</h4>
            <ul className="space-y-2.5">
              <li>
                <Link href="/posts" className="text-sm text-muted-foreground hover:text-foreground transition-colors">
                  All Posts
                </Link>
              </li>
              <li>
                <Link href="/series" className="text-sm text-muted-foreground hover:text-foreground transition-colors">
                  Series
                </Link>
              </li>
              <li>
                <Link href="/categories" className="text-sm text-muted-foreground hover:text-foreground transition-colors">
                  Categories
                </Link>
              </li>
              <li>
                <Link href="/tags" className="text-sm text-muted-foreground hover:text-foreground transition-colors">
                  Tags
                </Link>
              </li>
            </ul>
          </div>

          <div>
            <h4 className="font-serif font-semibold text-sm mb-4">Topics</h4>
            <ul className="space-y-2.5">
              <li>
                <Link href="/categories/distributed-systems" className="text-sm text-muted-foreground hover:text-foreground transition-colors">
                  Distributed Systems
                </Link>
              </li>
              <li>
                <Link href="/categories/storage-engines" className="text-sm text-muted-foreground hover:text-foreground transition-colors">
                  Storage Engines
                </Link>
              </li>
              <li>
                <Link href="/categories/concurrency" className="text-sm text-muted-foreground hover:text-foreground transition-colors">
                  Concurrency
                </Link>
              </li>
              <li>
                <Link href="/categories/paper-notes" className="text-sm text-muted-foreground hover:text-foreground transition-colors">
                  Paper Notes
                </Link>
              </li>
            </ul>
          </div>
        </div>

        <Separator className="my-8" />

        <div className="flex flex-col sm:flex-row items-center justify-between gap-4 text-xs text-muted-foreground">
          <p>© {new Date().getFullYear()} BlogRing. Built with Next.js, Go, and curiosity.</p>
          <p>
            <Link href="/admin/login" className="hover:text-foreground transition-colors">
              Admin
            </Link>
          </p>
        </div>
      </div>
    </footer>
  );
}
