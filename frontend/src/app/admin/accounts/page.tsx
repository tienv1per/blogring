"use client";

import { useEffect, useState } from "react";
import { Plus, Loader2, Shield } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Card, CardContent } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { Avatar, AvatarFallback } from "@/components/ui/avatar";
import { Dialog, DialogContent, DialogFooter, DialogHeader, DialogTitle, DialogTrigger } from "@/components/ui/dialog";
import { getToken } from "@/lib/auth";
import { adminApi } from "@/lib/api";
import type { Admin } from "@/lib/api";

export default function AdminAccountsPage() {
  const [admins, setAdmins] = useState<Admin[]>([]);
  const [loading, setLoading] = useState(true);
  const [open, setOpen] = useState(false);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const [displayName, setDisplayName] = useState("");

  async function loadAdmins() {
    const token = getToken();
    if (!token) return;
    try {
      const res = await adminApi.listAdmins(token);
      setAdmins(res);
    } catch {} finally { setLoading(false); }
  }

  useEffect(() => { loadAdmins(); }, []);

  async function handleCreate() {
    if (!username || !password || !displayName) return;
    const token = getToken();
    if (!token) return;
    setSaving(true);
    setError("");
    try {
      await adminApi.createAdmin(token, { username, password, display_name: displayName });
      setUsername(""); setPassword(""); setDisplayName(""); setOpen(false);
      loadAdmins();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to create account");
    } finally { setSaving(false); }
  }

  return (
    <div>
      <div className="flex items-center justify-between mb-6">
        <div>
          <h1 className="font-serif text-2xl font-bold">Accounts</h1>
          <p className="text-sm text-muted-foreground mt-1">{admins.length} admin accounts</p>
        </div>
        <Dialog open={open} onOpenChange={setOpen}>
          <DialogTrigger asChild>
            <Button className="gap-2 rounded-xl"><Plus className="w-4 h-4" /> New admin</Button>
          </DialogTrigger>
          <DialogContent>
            <DialogHeader><DialogTitle>Create admin account</DialogTitle></DialogHeader>
            <div className="space-y-4">
              <div className="space-y-2">
                <Label>Display Name</Label>
                <Input value={displayName} onChange={(e) => setDisplayName(e.target.value)} placeholder="John Doe" className="rounded-xl" />
              </div>
              <div className="space-y-2">
                <Label>Username</Label>
                <Input value={username} onChange={(e) => setUsername(e.target.value)} placeholder="johndoe" className="rounded-xl" />
              </div>
              <div className="space-y-2">
                <Label>Password</Label>
                <Input type="password" value={password} onChange={(e) => setPassword(e.target.value)} placeholder="•••••••" className="rounded-xl" />
              </div>
              {error && <p className="text-sm text-destructive">{error}</p>}
            </div>
            <DialogFooter>
              <Button variant="outline" onClick={() => setOpen(false)}>Cancel</Button>
              <Button onClick={handleCreate} disabled={saving || !username || !password || !displayName}>
                {saving ? <Loader2 className="w-4 h-4 animate-spin mr-2" /> : null} Create
              </Button>
            </DialogFooter>
          </DialogContent>
        </Dialog>
      </div>

      {loading ? (
        <div className="text-center py-12"><Loader2 className="w-6 h-6 animate-spin mx-auto text-muted-foreground" /></div>
      ) : (
        <div className="space-y-3">
          {admins.map((admin) => (
            <Card key={admin.id} className="border-border/50">
              <CardContent className="p-4 flex items-center gap-4">
                <Avatar className="h-10 w-10">
                  <AvatarFallback className="bg-primary/10 text-primary text-sm font-semibold">
                    {admin.display_name.charAt(0).toUpperCase()}
                  </AvatarFallback>
                </Avatar>
                <div className="flex-1 min-w-0">
                  <div className="flex items-center gap-2">
                    <h3 className="font-medium">{admin.display_name}</h3>
                    <Badge variant="outline" className="text-[0.625rem]">
                      {admin.role === "superadmin" && <Shield className="w-3 h-3 mr-1" />}
                      {admin.role}
                    </Badge>
                  </div>
                  <p className="text-xs text-muted-foreground">@{admin.username}</p>
                </div>
              </CardContent>
            </Card>
          ))}
        </div>
      )}
    </div>
  );
}
