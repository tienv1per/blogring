"use client";

import { useEffect, useState } from "react";
import { useRouter, usePathname } from "next/navigation";
import Link from "next/link";
import {
  BookOpen,
  FileText,
  BookMarked,
  Tag,
  FolderOpen,
  Users,
  LogOut,
  Moon,
  Sun,
  ChevronLeft,
  Menu,
} from "lucide-react";
import { useTheme } from "next-themes";
import { Button } from "@/components/ui/button";
import { Separator } from "@/components/ui/separator";
import { getToken, getStoredAdmin, removeToken } from "@/lib/auth";

const sidebarItems = [
  { label: "Posts", href: "/admin/posts", icon: FileText },
  { label: "Series", href: "/admin/series", icon: BookMarked },
  { label: "Tags", href: "/admin/tags", icon: Tag },
  { label: "Categories", href: "/admin/categories", icon: FolderOpen },
  { label: "Accounts", href: "/admin/accounts", icon: Users },
];

export default function AdminLayout({ children }: { children: React.ReactNode }) {
  const router = useRouter();
  const pathname = usePathname();
  const { theme, setTheme } = useTheme();
  const [mounted, setMounted] = useState(false);
  const [admin, setAdmin] = useState<{ display_name: string; role: string } | null>(null);
  const [collapsed, setCollapsed] = useState(false);
  const [mobileOpen, setMobileOpen] = useState(false);

  useEffect(() => {
    setMounted(true);
    const token = getToken();
    if (!token) {
      router.push("/admin/login");
      return;
    }
    const stored = getStoredAdmin();
    if (stored) setAdmin(stored);
  }, [router]);

  // Skip auth redirect on login page
  if (pathname === "/admin/login") {
    return <>{children}</>;
  }

  function handleLogout() {
    removeToken();
    router.push("/admin/login");
  }

  return (
    <div className="flex min-h-screen bg-background">
      {/* Sidebar overlay (mobile) */}
      {mobileOpen && (
        <div
          className="fixed inset-0 bg-black/50 z-40 lg:hidden"
          onClick={() => setMobileOpen(false)}
        />
      )}

      {/* Sidebar */}
      <aside
        className={`fixed lg:sticky top-0 left-0 h-screen z-50 lg:z-auto flex flex-col border-r border-border bg-card transition-all duration-300 ${
          collapsed ? "w-16" : "w-60"
        } ${mobileOpen ? "translate-x-0" : "-translate-x-full lg:translate-x-0"}`}
      >
        {/* Logo */}
        <div className="flex items-center gap-2 px-4 h-16 border-b border-border">
          <div className="w-8 h-8 rounded-lg bg-primary flex items-center justify-center shrink-0">
            <BookOpen className="w-4 h-4 text-primary-foreground" />
          </div>
          {!collapsed && <span className="font-serif text-lg font-bold">Admin</span>}
        </div>

        {/* Nav */}
        <nav className="flex-1 p-3 space-y-1">
          {sidebarItems.map((item) => {
            const isActive = pathname === item.href || pathname?.startsWith(item.href + "/");
            return (
              <Link
                key={item.href}
                href={item.href}
                onClick={() => setMobileOpen(false)}
                className={`flex items-center gap-3 px-3 py-2.5 rounded-lg text-sm font-medium transition-colors ${
                  isActive
                    ? "bg-primary/10 text-primary"
                    : "text-muted-foreground hover:text-foreground hover:bg-accent"
                }`}
              >
                <item.icon className="w-4 h-4 shrink-0" />
                {!collapsed && item.label}
              </Link>
            );
          })}
        </nav>

        <Separator />

        {/* Footer */}
        <div className="p-3 space-y-2">
          {/* User info */}
          {!collapsed && admin && (
            <div className="px-3 py-2 text-xs text-muted-foreground">
              <p className="font-medium text-foreground">{admin.display_name}</p>
              <p className="capitalize">{admin.role}</p>
            </div>
          )}

          {mounted && (
            <Button
              variant="ghost"
              size="sm"
              className="w-full justify-start gap-3 text-muted-foreground"
              onClick={() => setTheme(theme === "dark" ? "light" : "dark")}
            >
              {theme === "dark" ? <Sun className="w-4 h-4" /> : <Moon className="w-4 h-4" />}
              {!collapsed && (theme === "dark" ? "Light mode" : "Dark mode")}
            </Button>
          )}

          <Link href="/" className="block">
            <Button variant="ghost" size="sm" className="w-full justify-start gap-3 text-muted-foreground">
              <BookOpen className="w-4 h-4" />
              {!collapsed && "View site"}
            </Button>
          </Link>

          <Button
            variant="ghost"
            size="sm"
            className="w-full justify-start gap-3 text-muted-foreground hover:text-destructive"
            onClick={handleLogout}
          >
            <LogOut className="w-4 h-4" />
            {!collapsed && "Logout"}
          </Button>

          <Button
            variant="ghost"
            size="icon"
            className="w-full h-8 hidden lg:flex"
            onClick={() => setCollapsed(!collapsed)}
          >
            <ChevronLeft className={`w-4 h-4 transition-transform ${collapsed ? "rotate-180" : ""}`} />
          </Button>
        </div>
      </aside>

      {/* Main Content */}
      <div className="flex-1 flex flex-col min-w-0">
        {/* Top bar (mobile) */}
        <div className="lg:hidden flex items-center gap-3 h-14 px-4 border-b border-border bg-card">
          <Button variant="ghost" size="icon" onClick={() => setMobileOpen(true)}>
            <Menu className="w-5 h-5" />
          </Button>
          <span className="font-serif font-semibold">Admin</span>
        </div>

        <main className="flex-1 p-4 sm:p-6 lg:p-8">{children}</main>
      </div>
    </div>
  );
}
