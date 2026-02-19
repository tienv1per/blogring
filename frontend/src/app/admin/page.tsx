"use client";

import { useEffect, useState } from "react";
import { FileText, BookMarked, Tag, FolderOpen, Users, TrendingUp } from "lucide-react";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { getToken, getStoredAdmin } from "@/lib/auth";

export default function AdminDashboard() {
  const [admin, setAdmin] = useState<{ display_name: string } | null>(null);

  useEffect(() => {
    setAdmin(getStoredAdmin());
  }, []);

  return (
    <div>
      <div className="mb-8">
        <h1 className="font-serif text-3xl font-bold">
          Welcome back{admin ? `, ${admin.display_name}` : ""}
        </h1>
        <p className="text-muted-foreground mt-2">
          Manage your blog content and settings
        </p>
      </div>

      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-5">
        {[
          { title: "Posts", icon: FileText, href: "/admin/posts", desc: "Create and manage articles" },
          { title: "Series", icon: BookMarked, href: "/admin/series", desc: "Organize multi-part content" },
          { title: "Tags", icon: Tag, href: "/admin/tags", desc: "Label and categorize articles" },
          { title: "Categories", icon: FolderOpen, href: "/admin/categories", desc: "Topic categories" },
          { title: "Accounts", icon: Users, href: "/admin/accounts", desc: "Manage admin accounts" },
        ].map((item) => (
          <a key={item.href} href={item.href}>
            <Card className="group border border-border/50 hover:border-primary/30 hover:shadow-lg hover:shadow-primary/5 transition-all duration-300 cursor-pointer h-full">
              <CardContent className="p-5 flex gap-4">
                <div className="w-10 h-10 rounded-lg bg-primary/10 flex items-center justify-center shrink-0">
                  <item.icon className="w-5 h-5 text-primary" />
                </div>
                <div>
                  <h3 className="font-semibold group-hover:text-primary transition-colors">
                    {item.title}
                  </h3>
                  <p className="text-sm text-muted-foreground mt-0.5">{item.desc}</p>
                </div>
              </CardContent>
            </Card>
          </a>
        ))}
      </div>
    </div>
  );
}
