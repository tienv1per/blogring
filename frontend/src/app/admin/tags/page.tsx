"use client";

import { useEffect, useState } from "react";
import { Plus, Loader2 } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Card, CardContent } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { Separator } from "@/components/ui/separator";
import { Dialog, DialogContent, DialogFooter, DialogHeader, DialogTitle, DialogTrigger } from "@/components/ui/dialog";
import { getToken } from "@/lib/auth";
import { adminApi, api } from "@/lib/api";
import type { Tag, Category } from "@/lib/api";

export default function AdminTagsCategoriesPage() {
  const [tags, setTags] = useState<Tag[]>([]);
  const [categories, setCategories] = useState<Category[]>([]);
  const [loading, setLoading] = useState(true);

  // Tag form
  const [tagOpen, setTagOpen] = useState(false);
  const [tagName, setTagName] = useState("");
  const [tagColor, setTagColor] = useState("#3B82F6");
  const [tagSaving, setTagSaving] = useState(false);

  // Category form
  const [catOpen, setCatOpen] = useState(false);
  const [catName, setCatName] = useState("");
  const [catDesc, setCatDesc] = useState("");
  const [catSaving, setCatSaving] = useState(false);

  async function loadData() {
    try {
      const [t, c] = await Promise.all([api.listTags(), api.listCategories()]);
      setTags(t);
      setCategories(c);
    } catch {} finally { setLoading(false); }
  }

  useEffect(() => { loadData(); }, []);

  async function createTag() {
    if (!tagName.trim()) return;
    const token = getToken();
    if (!token) return;
    setTagSaving(true);
    try {
      await adminApi.createTag(token, { name: tagName, color: tagColor });
      setTagName(""); setTagOpen(false); loadData();
    } catch {} finally { setTagSaving(false); }
  }

  async function createCategory() {
    if (!catName.trim()) return;
    const token = getToken();
    if (!token) return;
    setCatSaving(true);
    try {
      await adminApi.createCategory(token, { name: catName, description: catDesc });
      setCatName(""); setCatDesc(""); setCatOpen(false); loadData();
    } catch {} finally { setCatSaving(false); }
  }

  if (loading) return <div className="text-center py-12"><Loader2 className="w-6 h-6 animate-spin mx-auto" /></div>;

  return (
    <div className="space-y-10">
      {/* Tags Section */}
      <div>
        <div className="flex items-center justify-between mb-4">
          <div>
            <h2 className="font-serif text-xl font-bold">Tags</h2>
            <p className="text-sm text-muted-foreground">{tags.length} tags</p>
          </div>
          <Dialog open={tagOpen} onOpenChange={setTagOpen}>
            <DialogTrigger asChild>
              <Button size="sm" className="gap-2 rounded-xl"><Plus className="w-3.5 h-3.5" /> Add tag</Button>
            </DialogTrigger>
            <DialogContent>
              <DialogHeader><DialogTitle>Create tag</DialogTitle></DialogHeader>
              <div className="space-y-4">
                <div className="space-y-2">
                  <Label>Name</Label>
                  <Input value={tagName} onChange={(e) => setTagName(e.target.value)} placeholder="Tag name..." className="rounded-xl" />
                </div>
                <div className="space-y-2">
                  <Label>Color</Label>
                  <div className="flex gap-2 items-center">
                    <input type="color" value={tagColor} onChange={(e) => setTagColor(e.target.value)} className="w-10 h-10 rounded-lg border-0 cursor-pointer" />
                    <Input value={tagColor} onChange={(e) => setTagColor(e.target.value)} className="rounded-xl flex-1" />
                  </div>
                </div>
              </div>
              <DialogFooter>
                <Button variant="outline" onClick={() => setTagOpen(false)}>Cancel</Button>
                <Button onClick={createTag} disabled={tagSaving || !tagName.trim()}>{tagSaving ? <Loader2 className="w-4 h-4 animate-spin mr-2" /> : null} Create</Button>
              </DialogFooter>
            </DialogContent>
          </Dialog>
        </div>

        <div className="flex flex-wrap gap-2">
          {tags.map((tag) => (
            <Badge key={tag.id} variant="outline" className="text-sm py-1.5 px-3 rounded-lg" style={{
              borderColor: tag.color ? `${tag.color}40` : undefined,
              color: tag.color || undefined,
              backgroundColor: tag.color ? `${tag.color}10` : undefined,
            }}>
              {tag.name}
            </Badge>
          ))}
          {tags.length === 0 && <p className="text-sm text-muted-foreground">No tags created yet</p>}
        </div>
      </div>

      <Separator />

      {/* Categories Section */}
      <div>
        <div className="flex items-center justify-between mb-4">
          <div>
            <h2 className="font-serif text-xl font-bold">Categories</h2>
            <p className="text-sm text-muted-foreground">{categories.length} categories</p>
          </div>
          <Dialog open={catOpen} onOpenChange={setCatOpen}>
            <DialogTrigger asChild>
              <Button size="sm" className="gap-2 rounded-xl"><Plus className="w-3.5 h-3.5" /> Add category</Button>
            </DialogTrigger>
            <DialogContent>
              <DialogHeader><DialogTitle>Create category</DialogTitle></DialogHeader>
              <div className="space-y-4">
                <div className="space-y-2">
                  <Label>Name</Label>
                  <Input value={catName} onChange={(e) => setCatName(e.target.value)} placeholder="Category name..." className="rounded-xl" />
                </div>
                <div className="space-y-2">
                  <Label>Description</Label>
                  <Input value={catDesc} onChange={(e) => setCatDesc(e.target.value)} placeholder="Optional description..." className="rounded-xl" />
                </div>
              </div>
              <DialogFooter>
                <Button variant="outline" onClick={() => setCatOpen(false)}>Cancel</Button>
                <Button onClick={createCategory} disabled={catSaving || !catName.trim()}>{catSaving ? <Loader2 className="w-4 h-4 animate-spin mr-2" /> : null} Create</Button>
              </DialogFooter>
            </DialogContent>
          </Dialog>
        </div>

        <div className="space-y-2">
          {categories.map((cat) => (
            <Card key={cat.id} className="border-border/50">
              <CardContent className="p-3 flex items-center gap-3">
                <h4 className="font-medium text-sm">{cat.name}</h4>
                {cat.description && <span className="text-xs text-muted-foreground truncate">— {cat.description}</span>}
              </CardContent>
            </Card>
          ))}
          {categories.length === 0 && <p className="text-sm text-muted-foreground">No categories created yet</p>}
        </div>
      </div>
    </div>
  );
}
