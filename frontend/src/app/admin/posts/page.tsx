"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { Plus, Edit, Trash2, Eye, Loader2 } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { Card, CardContent } from "@/components/ui/card";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { getToken } from "@/lib/auth";
import { adminApi } from "@/lib/api";
import type { Post } from "@/lib/api";

const statusColors: Record<string, string> = {
  draft: "bg-yellow-500/15 text-yellow-700 dark:text-yellow-400",
  published: "bg-emerald-500/15 text-emerald-700 dark:text-emerald-400",
  archived: "bg-gray-500/15 text-gray-700 dark:text-gray-400",
};

export default function AdminPostsPage() {
  const [posts, setPosts] = useState<Post[]>([]);
  const [loading, setLoading] = useState(true);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [status, setStatus] = useState("all");
  const [deleteId, setDeleteId] = useState<number | null>(null);
  const [deleting, setDeleting] = useState(false);

  async function loadPosts() {
    const token = getToken();
    if (!token) return;
    setLoading(true);
    try {
      const res = await adminApi.listPosts(token, {
        page,
        page_size: 20,
        status: status === "all" ? "" : status,
      });
      setPosts(res.posts);
      setTotal(res.total);
    } catch {
      setPosts([]);
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => { loadPosts(); }, [page, status]);

  async function handleDelete() {
    if (!deleteId) return;
    const token = getToken();
    if (!token) return;
    setDeleting(true);
    try {
      await adminApi.deletePost(token, deleteId);
      setDeleteId(null);
      loadPosts();
    } catch {
      // error
    } finally {
      setDeleting(false);
    }
  }

  return (
    <div>
      <div className="flex items-center justify-between mb-6">
        <div>
          <h1 className="font-serif text-2xl font-bold">Posts</h1>
          <p className="text-sm text-muted-foreground mt-1">{total} total posts</p>
        </div>
        <Link href="/admin/posts/new">
          <Button className="gap-2 rounded-xl">
            <Plus className="w-4 h-4" /> New post
          </Button>
        </Link>
      </div>

      <div className="flex gap-3 mb-6">
        <Select value={status} onValueChange={setStatus}>
          <SelectTrigger className="w-40 h-9 rounded-lg">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="all">All statuses</SelectItem>
            <SelectItem value="draft">Draft</SelectItem>
            <SelectItem value="published">Published</SelectItem>
            <SelectItem value="archived">Archived</SelectItem>
          </SelectContent>
        </Select>
      </div>

      <div className="space-y-3">
        {loading ? (
          <div className="text-center py-12">
            <Loader2 className="w-6 h-6 animate-spin mx-auto text-muted-foreground" />
          </div>
        ) : posts.length === 0 ? (
          <div className="text-center py-12 text-muted-foreground">
            <p className="font-serif text-lg">No posts found</p>
            <Link href="/admin/posts/new">
              <Button variant="outline" className="mt-4 gap-2">
                <Plus className="w-4 h-4" /> Create your first post
              </Button>
            </Link>
          </div>
        ) : (
          posts.map((post) => (
            <Card key={post.id} className="border border-border/50">
              <CardContent className="p-4 flex items-center gap-4">
                <div className="flex-1 min-w-0">
                  <div className="flex items-center gap-2 mb-1">
                    <h3 className="font-medium truncate">{post.title}</h3>
                    <Badge variant="outline" className={`text-[0.625rem] shrink-0 ${statusColors[post.status] || ""}`}>
                      {post.status}
                    </Badge>
                    {post.featured && (
                      <Badge variant="outline" className="text-[0.625rem] shrink-0 border-amber-500/30 text-amber-600">
                        ★ Featured
                      </Badge>
                    )}
                  </div>
                  <p className="text-xs text-muted-foreground">
                    {post.slug} · {post.difficulty} · {post.reading_time || 0} min
                  </p>
                </div>
                <div className="flex items-center gap-1 shrink-0">
                  <Link href={`/posts/${post.slug}`} target="_blank">
                    <Button variant="ghost" size="icon" className="h-8 w-8">
                      <Eye className="w-3.5 h-3.5" />
                    </Button>
                  </Link>
                  <Link href={`/admin/posts/${post.id}/edit`}>
                    <Button variant="ghost" size="icon" className="h-8 w-8">
                      <Edit className="w-3.5 h-3.5" />
                    </Button>
                  </Link>
                  <Button
                    variant="ghost"
                    size="icon"
                    className="h-8 w-8 text-muted-foreground hover:text-destructive"
                    onClick={() => setDeleteId(post.id)}
                  >
                    <Trash2 className="w-3.5 h-3.5" />
                  </Button>
                </div>
              </CardContent>
            </Card>
          ))
        )}
      </div>

      {/* Delete confirmation */}
      <Dialog open={deleteId !== null} onOpenChange={() => setDeleteId(null)}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Delete post?</DialogTitle>
            <DialogDescription>
              This action cannot be undone. The post and all its versions will be permanently deleted.
            </DialogDescription>
          </DialogHeader>
          <DialogFooter>
            <Button variant="outline" onClick={() => setDeleteId(null)}>Cancel</Button>
            <Button variant="destructive" onClick={handleDelete} disabled={deleting}>
              {deleting ? <Loader2 className="w-4 h-4 animate-spin mr-2" /> : null}
              Delete
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  );
}
