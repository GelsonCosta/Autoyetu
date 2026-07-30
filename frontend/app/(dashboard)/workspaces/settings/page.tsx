"use client";

import { useEffect, useState } from "react";
import { getWorkspaces, getWorkspaceMembers, inviteToWorkspace, updateWorkspaceMemberRole } from "@/features/workspaces/actions/workspace.actions";
import { Workspace, WorkspaceMember } from "@/features/workspaces/types";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { toast } from "sonner";
import { getCookie } from "cookies-next";

export default function WorkspaceSettingsPage() {
  const [activeWorkspace, setActiveWorkspace] = useState<Workspace | null>(null);
  const [members, setMembers] = useState<WorkspaceMember[]>([]);
  const [loading, setLoading] = useState(true);
  const [inviteEmail, setInviteEmail] = useState("");
  const [inviteRole, setInviteRole] = useState("member");
  const [inviting, setInviting] = useState(false);

  useEffect(() => {
    async function loadData() {
      setLoading(true);
      try {
        const workspaces = await getWorkspaces();
        // Fallback para getCookie caso precisemos ler do cliente puro, mas num caso normal podíamos ler cookies do next/headers num server component
        // Aqui usamos o fetch inicial. Como não temos um hook cliente que partilhe o estado, lemos do fetch ou assumimos o primeiro.
        const idFromCookie = document.cookie
          .split('; ')
          .find(row => row.startsWith('x-workspace-id='))
          ?.split('=')[1];
        
        const active = workspaces.find(w => w.id === idFromCookie) || workspaces[0];
        
        if (active) {
          setActiveWorkspace(active);
          const mems = await getWorkspaceMembers(active.id);
          setMembers(mems);
        }
      } catch (error) {
        console.error("Erro ao carregar dados do workspace", error);
      } finally {
        setLoading(false);
      }
    }
    loadData();
  }, []);

  const handleInvite = async () => {
    if (!inviteEmail || !activeWorkspace) return;
    setInviting(true);
    const res = await inviteToWorkspace(activeWorkspace.id, inviteEmail, inviteRole);
    if (res.success) {
      toast.success("Convite enviado com sucesso!");
      setInviteEmail("");
      const mems = await getWorkspaceMembers(activeWorkspace.id);
      setMembers(mems);
    } else {
      toast.error(res.error || "Falha ao enviar convite.");
    }
    setInviting(false);
  };

  const handleRoleChange = async (userId: string, newRole: string) => {
    if (!activeWorkspace) return;
    const res = await updateWorkspaceMemberRole(activeWorkspace.id, userId, newRole);
    if (res.success) {
      toast.success("Permissão atualizada!");
      const mems = await getWorkspaceMembers(activeWorkspace.id);
      setMembers(mems);
    } else {
      toast.error(res.error || "Falha ao atualizar permissão.");
    }
  };

  if (loading) {
    return <div className="p-8">A carregar configurações...</div>;
  }

  if (!activeWorkspace) {
    return <div className="p-8">Workspace não encontrado.</div>;
  }

  return (
    <div className="flex-1 space-y-4 p-8 pt-6">
      <div className="flex items-center justify-between space-y-2">
        <h2 className="text-3xl font-bold tracking-tight">Configurações do Workspace</h2>
      </div>
      
      <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-7">
        <Card className="col-span-4">
          <CardHeader>
            <CardTitle>{activeWorkspace.name}</CardTitle>
            <CardDescription>
              Tipo: <span className="capitalize">{activeWorkspace.type}</span>
            </CardDescription>
          </CardHeader>
          <CardContent>
            <div className="space-y-4">
              <h3 className="font-semibold text-lg">Membros</h3>
              <div className="flex flex-col gap-4">
                {members.map((member) => (
                  <div key={member.id} className="flex items-center justify-between p-4 border rounded-lg">
                    <div>
                      <p className="font-medium">{member.user?.name || "Utilizador"}</p>
                      <p className="text-sm text-muted-foreground">{member.user?.email || "Email indisponível"}</p>
                    </div>
                    <div>
                      <Select
                        value={member.role}
                        onValueChange={(val) => handleRoleChange(member.user_id.toString(), val)}
                        disabled={member.role === "owner" || activeWorkspace.type === "personal"}
                      >
                        <SelectTrigger className="w-[120px]">
                          <SelectValue placeholder="Papel" />
                        </SelectTrigger>
                        <SelectContent>
                          <SelectItem value="admin">Admin</SelectItem>
                          <SelectItem value="member">Member</SelectItem>
                          <SelectItem value="viewer">Viewer</SelectItem>
                        </SelectContent>
                      </Select>
                    </div>
                  </div>
                ))}
              </div>
            </div>
          </CardContent>
        </Card>

        {activeWorkspace.type !== "personal" && (
          <Card className="col-span-3">
            <CardHeader>
              <CardTitle>Convidar Membro</CardTitle>
              <CardDescription>Adicione novos membros ao workspace</CardDescription>
            </CardHeader>
            <CardContent>
              <div className="space-y-4">
                <div className="space-y-2">
                  <label className="text-sm font-medium">Email</label>
                  <Input 
                    type="email" 
                    placeholder="email@exemplo.com" 
                    value={inviteEmail}
                    onChange={(e) => setInviteEmail(e.target.value)}
                  />
                </div>
                <div className="space-y-2">
                  <label className="text-sm font-medium">Papel</label>
                  <Select value={inviteRole} onValueChange={setInviteRole}>
                    <SelectTrigger>
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectItem value="admin">Admin</SelectItem>
                      <SelectItem value="member">Member</SelectItem>
                      <SelectItem value="viewer">Viewer</SelectItem>
                    </SelectContent>
                  </Select>
                </div>
                <Button className="w-full" onClick={handleInvite} disabled={inviting || !inviteEmail}>
                  {inviting ? "A convidar..." : "Enviar Convite"}
                </Button>
              </div>
            </CardContent>
          </Card>
        )}
      </div>
    </div>
  );
}
