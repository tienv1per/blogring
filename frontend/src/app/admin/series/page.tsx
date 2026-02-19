"use client";

import { useEffect, useState } from "react";
import { Plus, Loader2 } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Textarea } from "@/components/ui/textarea";
import { Label } from "@/components/ui/label";
import { Card, CardContent } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { Dialog, DialogContent, DialogFooter, DialogHeader, DialogTitle, DialogTrigger } from "@/components/ui/dialog";
import { getToken } from "@/lib/auth";
import { adminApi, api } from "@/lib/api";
import type { Series } from "@/lib/api";

export default function AdminSeriesPage() {
  const [series, setSeries] = useState<Series[]>([]);
  const [loading, setLoading] = useState(true);
  const [open, setOpen] = useState(false);
  const [saving, setSaving] = useState(false);
  const [title, setTitle] = useState("");
  const [description, setDescription] = useState("");

  async function loadSeries() {
    try {
      const res = await api.listSeries();
      setSeries(res);
    } catch { setSeries([]); }
    finally { setLoading(false); }
  }

  useEffect(() => { loadSeries(); }, []);

  async function handleCreate() {
    if (!title.trim()) return;
    const token = getToken();
    if (!token) return;
    setSaving(true);
    try {
      await adminApi.createSeries(token, { title, description });
      setTitle(""); setDescription(""); setOpen(false);
      loadSeries();
    } catch {} finally { setSaving(false); }
  }

  return (
    <div>
      <div className="flex items-center justify-between mb-6">
        <div>
          <h1 className="font-serif text-2xl font-bold">Series</h1>
          <p className="text-sm text-muted-foreground mt-1">{series.length} series</p>
        </div>
        <Dialog open={open} onOpenChange={setOpen}>
          <DialogTrigger asChild>
            <Button className="gap-2 rounded-xl"><Plus className="w-4 h-4" /> New series</Button>
          </DialogTrigger>
          <DialogContent>
            <DialogHeader><DialogTitle>Create series</DialogTitle></DialogHeader>
            <div className="space-y-4">
              <div className="space-y-2">
                <Label>Title</Label>
                <Input value={title} onChange={(e) => setTitle(e.target.value)} placeholder="Series title..." className="rounded-xl" />
              </div>
              <div className="space-y-2">
                <Label>Description</Label>
                <Textarea value={description} onChange={(e) => setDescription(e.target.value)} placeholder="Optional description..." className="rounded-xl" />
              </div>
            </div>
            <DialogFooter>
              <Button variant="outline" onClick={() => setOpen(false)}>Cancel</Button>
              <Button onClick={handleCreate} disabled={saving || !title.trim()}>
                {saving ? <Loader2 className="w-4 h-4 animate-spin mr-2" /> : null} Create
              </Button>
            </DialogFooter>
          </DialogContent>
        </Dialog>
      </div>

      {loading ? (
        <div className="text-center py-12"><Loader2 className="w-6 h-6 animate-spin mx-auto text-muted-foreground" /></div>
      ) : series.length === 0 ? (
        <div className="text-center py-12 text-muted-foreground">
          <p className="font-serif text-lg">No series yet</p>
        </div>
      ) : (
        <div className="space-y-3">
          {series.map((s) => (
            <Card key={s.id} className="border-border/50">
              <CardContent className="p-4 flex items-center gap-4">
                <div className="flex-1 min-w-0">
                  <div className="flex items-center gap-2 mb-1">
                    <h3 className="font-medium truncate">{s.title}</h3>
                    <Badge variant="outline" className={`text-[0.625rem] ${s.status === "completed" ? "text-emerald-600" : "text-blue-600"}`}>
                      {s.status}
                    </Badge>
                  </div>
                  {s.description && <p className="text-xs text-muted-foreground truncate">{s.description}</p>}
                </div>
              </CardContent>
            </Card>
          ))}
        </div>
      )}
    </div>
  );
}
