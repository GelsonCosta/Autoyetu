import { useEffect, useState } from "react";
import { getWorkspaces, getWorkspaceMembers, inviteToWorkspace, updateWorkspaceMemberRole } from "@/features/workspaces/actions/workspace.actions";
import { Workspace, WorkspaceMember } from "@/features/workspaces/types";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { toast } from "sonner";
import Cookies from "js-cookie";
import { useDocumentTitle } from "@/hooks/use-document-title";

export function WorkspaceSettingsView() {
  useDocumentTitle("Configurações do Workspace");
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
        const idFromCookie = Cookies.get("x-workspace-id");
        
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
    <div className="flex-1 space-y-6 p-4 md:p-8 max-w-6xl mx-auto w-full">
      <div className="flex items-center justify-between">
        <div>
          <h2 className="text-2xl font-bold tracking-tight">Configurações do Workspace</h2>
          <p className="text-sm text-muted-foreground mt-1">Gerencie os detalhes e a equipa do seu espaço de trabalho.</p>
        </div>
      </div>
      
      <div className="grid gap-6 md:grid-cols-2 lg:grid-cols-7">
        <Card className="col-span-4 border border-border shadow-xs rounded-lg">
          <CardHeader className="p-5 pb-3">
            <div className="flex items-center justify-between">
              <CardTitle className="text-base font-semibold">{activeWorkspace.name}</CardTitle>
              <span className="inline-flex items-center px-2 py-0.5 rounded text-[11px] font-mono capitalize bg-muted/60 text-muted-foreground border border-border">
                {activeWorkspace.type}
              </span>
            </div>
            <CardDescription className="text-xs">
              Membros com acesso a este workspace e suas permissões
            </CardDescription>
          </CardHeader>
          <CardContent className="p-5 pt-0">
            <div className="space-y-4">
              <div className="flex flex-col divide-y divide-border border border-border rounded-lg overflow-hidden">
                {members.map((member) => (
                  <div key={member.id} className="flex items-center justify-between p-3 bg-card hover:bg-muted/30 transition-colors">
                    <div>
                      <p className="text-xs font-medium text-foreground">{member.user?.name || "Utilizador"}</p>
                      <p className="text-[11px] font-mono text-muted-foreground">{member.user?.email || "Email indisponível"}</p>
                    </div>
                    <div>
                      <Select
                        value={member.role}
                        onValueChange={(val) => {
                          if (val) {
                            const uId = member.user_id != null ? String(member.user_id) : member.id;
                            handleRoleChange(uId, val);
                          }
                        }}
                        disabled={member.role === "owner" || activeWorkspace.type === "personal"}
                      >
                        <SelectTrigger className="w-[105px] h-7 text-xs font-mono rounded">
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
          <Card className="col-span-3 border border-border shadow-xs rounded-lg">
            <CardHeader className="p-5 pb-3">
              <CardTitle className="text-base font-semibold">Convidar Membro</CardTitle>
              <CardDescription className="text-xs">Adicione novos colaboradores ao workspace</CardDescription>
            </CardHeader>
            <CardContent className="p-5 pt-0">
              <div className="space-y-3.5">
                <div className="space-y-1.5">
                  <label className="text-xs font-medium text-muted-foreground">Endereço de Email</label>
                  <Input 
                    type="email" 
                    placeholder="email@exemplo.com" 
                    value={inviteEmail}
                    onChange={(e) => setInviteEmail(e.target.value)}
                    className="h-8 text-xs font-mono"
                  />
                </div>
                <div className="space-y-1.5">
                  <label className="text-xs font-medium text-muted-foreground">Papel</label>
                  <Select value={inviteRole} onValueChange={(val) => val && setInviteRole(val)}>
                    <SelectTrigger className="h-8 text-xs font-mono">
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectItem value="admin">Admin</SelectItem>
                      <SelectItem value="member">Member</SelectItem>
                      <SelectItem value="viewer">Viewer</SelectItem>
                    </SelectContent>
                  </Select>
                </div>
                <Button className="w-full h-8 text-xs font-medium mt-2" onClick={handleInvite} disabled={inviting || !inviteEmail}>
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
