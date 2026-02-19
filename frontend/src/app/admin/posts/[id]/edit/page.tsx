"use client";

import { useEffect, useState, use } from "react";
import { useRouter } from "next/navigation";
import { ArrowLeft, Save, Loader2 } from "lucide-react";
import Link from "next/link";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Textarea } from "@/components/ui/textarea";
import { Label } from "@/components/ui/label";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { Switch } from "@/components/ui/switch";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { Skeleton } from "@/components/ui/skeleton";
import { getToken } from "@/lib/auth";
import { adminApi, api } from "@/lib/api";
import type { Tag, Category, Series, Post } from "@/lib/api";

export default function EditPostPage({ params }: { params: Promise<{ id: string }> }) {
  const { id } = use(params);
  const postId = Number(id);
  const router = useRouter();
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");
  const [tags, setTags] = useState<Tag[]>([]);
  const [categories, setCategories] = useState<Category[]>([]);
  const [allSeries, setAllSeries] = useState<Series[]>([]);

  const [title, setTitle] = useState("");
  const [content, setContent] = useState("");
  const [contentHtml, setContentHtml] = useState("");
  const [subtitle, setSubtitle] = useState("");
  const [excerpt, setExcerpt] = useState("");
  const [status, setStatus] = useState("draft");
  const [difficulty, setDifficulty] = useState("intermediate");
  const [featured, setFeatured] = useState(false);
  const [categoryId, setCategoryId] = useState<string>("");
  const [seriesId, setSeriesId] = useState<string>("");
  const [selectedTags, setSelectedTags] = useState<number[]>([]);
  const [coverImage, setCoverImage] = useState("");

  useEffect(() => {
    async function load() {
      const token = getToken();
      if (!token) return;
      try {
        const [post, t, c, s] = await Promise.all([
          adminApi.getPost(token, postId),
          api.listTags().catch(() => []),
          api.listCategories().catch(() => []),
          api.listSeries().catch(() => []),
        ]);
        setTitle(post.title);
        setContent(post.content);
        setContentHtml(post.content_html || "");
        setSubtitle(post.subtitle || "");
        setExcerpt(post.excerpt || "");
        setStatus(post.status);
        setDifficulty(post.difficulty);
        setFeatured(post.featured);
        setCategoryId(post.category_id ? String(post.category_id) : "");
        setSeriesId(post.series_id ? String(post.series_id) : "");
        setSelectedTags(post.tags?.map((t) => t.id) || []);
        setCoverImage(post.cover_image || "");
        setTags(t);
        setCategories(c);
        setAllSeries(s);
      } catch (err) {
        setError(err instanceof Error ? err.message : "Failed to load post");
      } finally {
        setLoading(false);
      }
    }
    load();
  }, [postId]);

  async function handleSubmit() {
    if (!title.trim() || !content.trim()) {
      setError("Title and content are required");
      return;
    }
    const token = getToken();
    if (!token) return;
    setSaving(true);
    setError("");
    try {
      const data: Record<string, unknown> = {
        title, content, content_html: contentHtml || `<div>${content}</div>`,
        status, difficulty, featured, tag_ids: selectedTags,
      };
      if (subtitle) data.subtitle = subtitle;
      if (excerpt) data.excerpt = excerpt;
      if (coverImage) data.cover_image = coverImage;
      if (categoryId) data.category_id = Number(categoryId);
      if (seriesId) data.series_id = Number(seriesId);
      await adminApi.updatePost(token, postId, data);
      router.push("/admin/posts");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to update post");
    } finally {
      setSaving(false);
    }
  }

  function toggleTag(tagId: number) {
    setSelectedTags((prev) =>
      prev.includes(tagId) ? prev.filter((id) => id !== tagId) : [...prev, tagId]
    );
  }

  if (loading) {
    return (
      <div className="space-y-6">
        <Skeleton className="h-10 w-48" />
        <Skeleton className="h-[400px] w-full" />
      </div>
    );
  }

  return (
    <div>
      <div className="flex items-center justify-between mb-6">
        <div className="flex items-center gap-3">
          <Link href="/admin/posts">
            <Button variant="ghost" size="icon" className="h-9 w-9"><ArrowLeft className="w-4 h-4" /></Button>
          </Link>
          <h1 className="font-serif text-2xl font-bold">Edit post</h1>
        </div>
        <Button className="gap-2 rounded-xl" onClick={handleSubmit} disabled={saving}>
          {saving ? <Loader2 className="w-4 h-4 animate-spin" /> : <Save className="w-4 h-4" />}
          Save changes
        </Button>
      </div>

      {error && <div className="text-sm text-destructive bg-destructive/10 rounded-lg p-3 mb-6">{error}</div>}

      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        <div className="lg:col-span-2 space-y-6">
          <Card className="border-border/50">
            <CardContent className="p-5 space-y-4">
              <div className="space-y-2">
                <Label>Title</Label>
                <Input value={title} onChange={(e) => setTitle(e.target.value)} className="text-lg font-serif h-12 rounded-xl" />
              </div>
              <div className="space-y-2">
                <Label>Subtitle</Label>
                <Input value={subtitle} onChange={(e) => setSubtitle(e.target.value)} className="rounded-xl" />
              </div>
            </CardContent>
          </Card>

          <Card className="border-border/50">
            <CardContent className="p-5">
              <Tabs defaultValue="write">
                <TabsList className="mb-4"><TabsTrigger value="write">Write</TabsTrigger><TabsTrigger value="preview">Preview</TabsTrigger></TabsList>
                <TabsContent value="write">
                  <Textarea value={content} onChange={(e) => setContent(e.target.value)} className="min-h-[400px] font-mono text-sm rounded-xl resize-y" />
                </TabsContent>
                <TabsContent value="preview">
                  <div className="min-h-[400px] prose-blogring p-4 border rounded-xl">
                    {content ? <div dangerouslySetInnerHTML={{ __html: contentHtml || `<pre style="white-space:pre-wrap">${content}</pre>` }} /> : <p className="text-muted-foreground italic">Nothing to preview</p>}
                  </div>
                </TabsContent>
              </Tabs>
            </CardContent>
          </Card>

          <Card className="border-border/50">
            <CardContent className="p-5 space-y-4">
              <div className="space-y-2">
                <Label>Excerpt</Label>
                <Textarea value={excerpt} onChange={(e) => setExcerpt(e.target.value)} className="h-20 rounded-xl resize-none" />
              </div>
              <div className="space-y-2">
                <Label>HTML Content</Label>
                <Textarea value={contentHtml} onChange={(e) => setContentHtml(e.target.value)} className="h-20 font-mono text-xs rounded-xl resize-none" />
              </div>
            </CardContent>
          </Card>
        </div>

        <div className="space-y-6">
          <Card className="border-border/50">
            <CardHeader className="pb-3"><CardTitle className="text-sm font-medium">Publish</CardTitle></CardHeader>
            <CardContent className="space-y-4">
              <div className="space-y-2">
                <Label className="text-xs">Status</Label>
                <Select value={status} onValueChange={setStatus}>
                  <SelectTrigger className="rounded-lg h-9"><SelectValue /></SelectTrigger>
                  <SelectContent>
                    <SelectItem value="draft">Draft</SelectItem>
                    <SelectItem value="published">Published</SelectItem>
                    <SelectItem value="archived">Archived</SelectItem>
                  </SelectContent>
                </Select>
              </div>
              <div className="space-y-2">
                <Label className="text-xs">Difficulty</Label>
                <Select value={difficulty} onValueChange={setDifficulty}>
                  <SelectTrigger className="rounded-lg h-9"><SelectValue /></SelectTrigger>
                  <SelectContent>
                    <SelectItem value="beginner">Beginner</SelectItem>
                    <SelectItem value="intermediate">Intermediate</SelectItem>
                    <SelectItem value="advanced">Advanced</SelectItem>
                    <SelectItem value="expert">Expert</SelectItem>
                  </SelectContent>
                </Select>
              </div>
              <div className="flex items-center justify-between">
                <Label className="text-xs">Featured</Label>
                <Switch checked={featured} onCheckedChange={setFeatured} />
              </div>
            </CardContent>
          </Card>

          <Card className="border-border/50">
            <CardHeader className="pb-3"><CardTitle className="text-sm font-medium">Organization</CardTitle></CardHeader>
            <CardContent className="space-y-4">
              <div className="space-y-2">
                <Label className="text-xs">Category</Label>
                <Select value={categoryId} onValueChange={setCategoryId}>
                  <SelectTrigger className="rounded-lg h-9"><SelectValue placeholder="Select" /></SelectTrigger>
                  <SelectContent>
                    <SelectItem value="">None</SelectItem>
                    {categories.map((c) => <SelectItem key={c.id} value={String(c.id)}>{c.name}</SelectItem>)}
                  </SelectContent>
                </Select>
              </div>
              <div className="space-y-2">
                <Label className="text-xs">Series</Label>
                <Select value={seriesId} onValueChange={setSeriesId}>
                  <SelectTrigger className="rounded-lg h-9"><SelectValue placeholder="Select" /></SelectTrigger>
                  <SelectContent>
                    <SelectItem value="">None</SelectItem>
                    {allSeries.map((s) => <SelectItem key={s.id} value={String(s.id)}>{s.title}</SelectItem>)}
                  </SelectContent>
                </Select>
              </div>
              <div className="space-y-2">
                <Label className="text-xs">Cover Image URL</Label>
                <Input value={coverImage} onChange={(e) => setCoverImage(e.target.value)} className="rounded-lg h-9 text-xs" />
              </div>
            </CardContent>
          </Card>

          <Card className="border-border/50">
            <CardHeader className="pb-3"><CardTitle className="text-sm font-medium">Tags</CardTitle></CardHeader>
            <CardContent>
              <div className="flex flex-wrap gap-2">
                {tags.map((tag) => (
                  <button key={tag.id} onClick={() => toggleTag(tag.id)}
                    className={`text-xs px-2.5 py-1 rounded-md border transition-colors ${
                      selectedTags.includes(tag.id) ? "bg-primary text-primary-foreground border-primary" : "border-border hover:border-primary/50"
                    }`}
                    style={selectedTags.includes(tag.id) && tag.color ? { backgroundColor: tag.color, borderColor: tag.color } : {}}>
                    {tag.name}
                  </button>
                ))}
              </div>
            </CardContent>
          </Card>
        </div>
      </div>
    </div>
  );
}
