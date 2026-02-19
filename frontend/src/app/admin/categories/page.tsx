"use client";

import { useEffect, useState } from "react";
import { Plus, Loader2 } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Card, CardContent } from "@/components/ui/card";
import { Dialog, DialogContent, DialogFooter, DialogHeader, DialogTitle, DialogTrigger } from "@/components/ui/dialog";
import { getToken } from "@/lib/auth";
import { adminApi, api } from "@/lib/api";
import type { Category } from "@/lib/api";

export default function AdminCategoriesPage() {
  const [categories, setCategories] = useState<Category[]>([]);
  const [loading, setLoading] = useState(true);
  const [open, setOpen] = useState(false);
  const [saving, setSaving] = useState(false);
  const [name, setName] = useState("");
  const [description, setDescription] = useState("");

  async function loadData() {
    try {
      const res = await api.listCategories();
      setCategories(res);
    } catch {} finally { setLoading(false); }
  }

  useEffect(() => { loadData(); }, []);

  async function handleCreate() {
    if (!name.trim()) return;
    const token = getToken();
    if (!token) return;
    setSaving(true);
    try {
      await adminApi.createCategory(token, { name, description });
      setName(""); setDescription(""); setOpen(false); loadData();
    } catch {} finally { setSaving(false); }
  }

  return (
    <div>
      <div className="flex items-center justify-between mb-6">
        <div>
          <h1 className="font-serif text-2xl font-bold">Categories</h1>
          <p className="text-sm text-muted-foreground mt-1">{categories.length} categories</p>
        </div>
        <Dialog open={open} onOpenChange={setOpen}>
          <DialogTrigger asChild>
            <Button className="gap-2 rounded-xl"><Plus className="w-4 h-4" /> New category</Button>
          </DialogTrigger>
          <DialogContent>
            <DialogHeader><DialogTitle>Create category</DialogTitle></DialogHeader>
            <div className="space-y-4">
              <div className="space-y-2">
                <Label>Name</Label>
                <Input value={name} onChange={(e) => setName(e.target.value)} placeholder="Category name..." className="rounded-xl" />
              </div>
              <div className="space-y-2">
                <Label>Description</Label>
                <Input value={description} onChange={(e) => setDescription(e.target.value)} placeholder="Optional..." className="rounded-xl" />
              </div>
            </div>
            <DialogFooter>
              <Button variant="outline" onClick={() => setOpen(false)}>Cancel</Button>
              <Button onClick={handleCreate} disabled={saving || !name.trim()}>
                {saving ? <Loader2 className="w-4 h-4 animate-spin mr-2" /> : null} Create
              </Button>
            </DialogFooter>
          </DialogContent>
        </Dialog>
      </div>

      {loading ? (
        <div className="text-center py-12"><Loader2 className="w-6 h-6 animate-spin mx-auto" /></div>
      ) : categories.length === 0 ? (
        <div className="text-center py-12 text-muted-foreground"><p className="font-serif text-lg">No categories yet</p></div>
      ) : (
        <div className="space-y-3">
          {categories.map((cat) => (
            <Card key={cat.id} className="border-border/50">
              <CardContent className="p-4">
                <h3 className="font-medium">{cat.name}</h3>
                {cat.description && <p className="text-xs text-muted-foreground mt-1">{cat.description}</p>}
                <p className="text-xs text-muted-foreground mt-1">/{cat.slug}</p>
              </CardContent>
            </Card>
          ))}
        </div>
      )}
    </div>
  );
}
