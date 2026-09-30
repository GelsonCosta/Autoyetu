"use client";

import { useRef, useState, type FormEvent, type ReactNode } from "react";
import { useNavigate } from "@tanstack/react-router";
import { Camera, Loader2, ShieldCheck, Trash2, TriangleAlert } from "lucide-react";
import { toast } from "sonner";
import { Avatar, AvatarFallback, AvatarImage } from "@/components/ui/avatar";
import { Button } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Badge } from "@/components/ui/badge";
import { useDocumentTitle } from "@/hooks/use-document-title";
import { PasswordInput } from "./password-input";
import {
  authErrorClassName,
  authFieldClassName,
  authLabelClassName,
} from "./auth-field-styles";
import {
  changePasswordAction,
  clearAvatarAction,
  logoutAllAction,
  updateProfileAction,
  uploadAvatarAction,
} from "../actions/auth.actions";
import { resizeImageForAvatar } from "../utils/resize-image";
import type { AuthUser } from "@/lib/session";

/**
 * O centro da conta: quem é, como entra, e onde está aberta.
 *
 * O desenho é uma linha por assunto e não uma coluna de cartões. Quem entra aqui vem para mudar
 * uma coisa concreta, e numa coluna estreita cada campo ficava do tamanho da coluna com o resto do
 * ecrã vazio ao lado — o rótulo à esquerda e o controlo à direita dão ao campo a largura que ele
 * precisa e deixam a página inteira caber sem rolar.
 *
 * Cada secção guarda-se sozinha: são operações independentes, e um formulário único obrigaria a
 * reenviar tudo para mudar uma coisa.
 */
export function ProfileView({ user: initialUser }: { user: AuthUser }) {
  const [user, setUser] = useState(initialUser);
  useDocumentTitle("Perfil");

  return (
    // `flex-1 overflow-y-auto` é o que faz a página rolar: o <main> do painel é `overflow-hidden`
    // com altura fixa, portanto sem isto o que passa do fundo do ecrã fica inalcançável. O
    // `p-4 md:p-8` é o mesmo das outras vistas, e é o que dá margem quando a janela encolhe.
    <div className="mx-auto w-full max-w-5xl flex-1 space-y-6 overflow-y-auto p-4 md:p-8">
      <IdentityCard user={user} onChange={setUser} />

      {/* `py-0` para as secções poderem encostar às bordas do cartão — são elas que trazem o
          espaçamento, e as linhas de separação têm de o atravessar de ponta a ponta. */}
      <Card className="py-0">
        <CardContent className="divide-y divide-border/60 p-0">
          <NameSection user={user} onChange={setUser} />
          <PasswordSection user={user} onChange={setUser} />
          <SessionsSection />
        </CardContent>
      </Card>
    </div>
  );
}

/**
 * A linha de uma secção: o assunto à esquerda, o controlo à direita.
 *
 * A coluna do rótulo é fixa para que todos os controlos comecem na mesma vertical — sem isso, um
 * rótulo de duas linhas desalinhava o campo seguinte e a página perdia a grelha. O `minmax(0,1fr)`
 * da coluna do controlo é deliberado: um `1fr` sozinho tem `min-width: auto` e um filho largo
 * (um campo, uma linha de botões) empurra a coluna para fora do cartão em vez de encolher.
 */
function Section({
  title,
  description,
  children,
}: {
  title: string;
  description?: string;
  children: ReactNode;
}) {
  return (
    <div className="grid gap-3 px-5 py-5 md:grid-cols-[180px_minmax(0,1fr)] md:gap-8 md:px-6 md:py-6">
      <div>
        <p className="text-sm font-medium">{title}</p>
        {description ? (
          <p className="mt-1 text-[13px] leading-relaxed text-muted-foreground text-balance">
            {description}
          </p>
        ) : null}
      </div>
      <div className="min-w-0">{children}</div>
    </div>
  );
}

// ── Quem é ────────────────────────────────────────────────────────────────────

/**
 * O cabeçalho é também onde se muda a foto: as acções ficam ao lado da imagem que alteram, em vez
 * de num cartão próprio com uma segunda cópia do mesmo avatar.
 */
function IdentityCard({ user, onChange }: { user: AuthUser; onChange: (u: AuthUser) => void }) {
  const [isBusy, setIsBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const inputRef = useRef<HTMLInputElement>(null);

  const handleFile = async (file: File) => {
    setIsBusy(true);
    setError(null);

    try {
      // Redimensionado aqui, antes de sair do browser: uma fotografia de telemóvel tem vários
      // megabytes e seria recusada pelo servidor.
      const prepared = await resizeImageForAvatar(file);
      const result = await uploadAvatarAction(prepared);

      if (result.success && result.user) {
        onChange(result.user);
        toast.success("Foto actualizada.");
      } else {
        setError(result.error ?? "Não foi possível carregar a foto.");
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : "Não foi possível ler a imagem.");
    } finally {
      setIsBusy(false);
      // Limpar o input permite escolher o mesmo ficheiro outra vez depois de um erro.
      if (inputRef.current) inputRef.current.value = "";
    }
  };

  const handleRemove = async () => {
    setIsBusy(true);
    setError(null);
    const result = await clearAvatarAction();
    setIsBusy(false);

    if (result.success && result.user) {
      onChange(result.user);
      toast.success("Foto removida.");
    } else {
      setError(result.error ?? "Não foi possível remover a foto.");
    }
  };

  const initials = user.name
    .split(" ")
    .filter(Boolean)
    .slice(0, 2)
    .map((part) => part[0]?.toUpperCase())
    .join("");

  return (
    <Card>
      <CardContent className="flex flex-col gap-4">
        <div className="flex flex-col gap-5 sm:flex-row sm:items-start">
          {/* O avatar do design system nasce redondo, e são três peças independentes: a moldura,
              a imagem e o anel de contorno (`after:`). Arredondar só a moldura deixava a imagem
              recortada em círculo dentro de um quadrado — por isso as três levam a mesma forma.
              Aqui é quadrado, como o logótipo. */}
          <Avatar className="size-16 shrink-0 rounded-xl after:rounded-xl">
            {user.avatar_url ? (
              <AvatarImage src={user.avatar_url} alt="" className="rounded-xl" />
            ) : null}
            <AvatarFallback className="rounded-xl text-lg font-medium">
              {initials || "?"}
            </AvatarFallback>
          </Avatar>

          {/* `min-w-0` para o `truncate` lá dentro chegar a actuar: num contentor flex o
              `min-width` por omissão é `auto`, e um email comprido empurrava os botões para fora
              do cartão em vez de encolher. */}
          <div className="min-w-0 flex-1">
            <h1 className="truncate font-heading text-xl leading-tight font-semibold tracking-tight">
              {user.name}
            </h1>
            <div className="mt-2 flex flex-wrap items-center gap-x-2.5 gap-y-2">
              <span className="truncate text-sm text-muted-foreground">{user.email}</span>
              {user.email_verified ? (
                <Badge variant="secondary">
                  <ShieldCheck />
                  Confirmado
                </Badge>
              ) : (
                <Badge variant="destructive">Por confirmar</Badge>
              )}
            </div>
            {/* Mudar o email exige confirmar o novo endereço, que é um fluxo por si — fica para
                depois, e é melhor dizê-lo do que deixar um campo que parece editável. */}
            <p className="mt-2 text-[12px] text-muted-foreground">
              Para mudar o email, fale com um administrador.
            </p>
          </div>

          <div className="flex shrink-0 flex-wrap gap-2">
            <input
              ref={inputRef}
              type="file"
              accept="image/jpeg,image/png,image/webp"
              className="hidden"
              onChange={(e) => {
                const file = e.target.files?.[0];
                if (file) void handleFile(file);
              }}
            />
            <Button
              type="button"
              variant="outline"
              size="sm"
              disabled={isBusy}
              onClick={() => inputRef.current?.click()}
            >
              {isBusy ? <Loader2 className="animate-spin" /> : <Camera />}
              {user.avatar_url ? "Trocar foto" : "Carregar foto"}
            </Button>

            {user.avatar_url && (
              <Button
                type="button"
                variant="ghost"
                size="sm"
                disabled={isBusy}
                onClick={handleRemove}
                className="text-destructive hover:text-destructive"
              >
                <Trash2 />
                Remover
              </Button>
            )}
          </div>
        </div>

        {error && (
          <p role="alert" className={authErrorClassName}>
            {error}
          </p>
        )}
      </CardContent>
    </Card>
  );
}

// ── Nome ──────────────────────────────────────────────────────────────────────

function NameSection({ user, onChange }: { user: AuthUser; onChange: (u: AuthUser) => void }) {
  const [name, setName] = useState(user.name);
  const [isSaving, setIsSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const isDirty = name.trim() !== user.name && name.trim() !== "";

  const handleSave = async () => {
    setIsSaving(true);
    setError(null);

    const result = await updateProfileAction(name);
    setIsSaving(false);

    if (result.success && result.user) {
      onChange(result.user);
      toast.success("Nome actualizado.");
    } else {
      setError(result.error ?? "Não foi possível guardar.");
    }
  };

  return (
    <Section title="Nome" description="Como aparece na barra lateral e nas atribuições.">
      <div className="flex flex-col gap-2 sm:flex-row sm:items-start">
        <div className="min-w-0 flex-1">
          {/* O rótulo é só para quem navega com leitor de ecrã: visualmente já é o título da
              secção, e repeti-lo por cima do campo seria dizer a mesma coisa duas vezes. */}
          <Label htmlFor="profile-name" className="sr-only">
            Nome
          </Label>
          <Input
            id="profile-name"
            autoComplete="name"
            value={name}
            onChange={(e) => setName(e.target.value)}
            className={authFieldClassName}
          />
        </div>
        <Button
          type="button"
          className="h-11 shrink-0 rounded-xl px-5 font-semibold"
          disabled={!isDirty || isSaving}
          onClick={handleSave}
        >
          {isSaving ? <Loader2 className="animate-spin" /> : "Guardar"}
        </Button>
      </div>

      {error && (
        <p role="alert" className={`mt-2 ${authErrorClassName}`}>
          {error}
        </p>
      )}
    </Section>
  );
}

// ── Senha ─────────────────────────────────────────────────────────────────────

function PasswordSection({
  user,
  onChange,
}: {
  user: AuthUser;
  onChange: (u: AuthUser) => void;
}) {
  const [currentPassword, setCurrentPassword] = useState("");
  const [newPassword, setNewPassword] = useState("");
  const [confirmPassword, setConfirmPassword] = useState("");
  const [isSaving, setIsSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);

  // Quem entra só pelo Google não tem senha actual para confirmar. O servidor sabe disto e não a
  // exige — mas o formulário tem de o reflectir, senão ficava a pedir um campo que a pessoa não
  // tem como preencher.
  const needsCurrentPassword = user.has_password;
  const isGoogleOnly = !user.has_password;

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    setError(null);

    if (newPassword !== confirmPassword) {
      setError("As palavras-passe não coincidem.");
      return;
    }
    if (newPassword.length < 6) {
      setError("A nova senha deve ter pelo menos 6 caracteres.");
      return;
    }

    setIsSaving(true);
    const result = await changePasswordAction(currentPassword, newPassword);
    setIsSaving(false);

    if (result.success && result.user) {
      onChange(result.user);
      setCurrentPassword("");
      setNewPassword("");
      setConfirmPassword("");
      toast.success(
        isGoogleOnly ? "Senha definida." : "Senha alterada. As outras sessões foram terminadas.",
      );
      return;
    }
    setError(result.error ?? "Não foi possível trocar a senha.");
  };

  return (
    <Section
      title="Senha"
      description={
        isGoogleOnly
          ? "A conta entra pelo Google. Defina uma senha para poder entrar também sem ele."
          : "Trocar a senha termina a sessão em todos os outros dispositivos."
      }
    >
      {/* `max-w-2xl` para os campos não esticarem até à borda do cartão: uma palavra-passe é
          curta, e um campo de 700px para lá dentro é difícil de ler. */}
      <form onSubmit={handleSubmit} className="flex max-w-2xl flex-col gap-4">
        <div className="grid gap-4 sm:grid-cols-2">
          {needsCurrentPassword && (
            <div className="grid gap-2 sm:col-span-2">
              <Label htmlFor="current-password" className={authLabelClassName}>
                Senha actual
              </Label>
              <PasswordInput
                id="current-password"
                autoComplete="current-password"
                value={currentPassword}
                onChange={(e) => setCurrentPassword(e.target.value)}
                className={authFieldClassName}
              />
            </div>
          )}

          <div className="grid gap-2">
            <Label htmlFor="new-password" className={authLabelClassName}>
              {isGoogleOnly ? "Senha" : "Nova senha"}
            </Label>
            <PasswordInput
              id="new-password"
              autoComplete="new-password"
              value={newPassword}
              onChange={(e) => setNewPassword(e.target.value)}
              className={authFieldClassName}
            />
          </div>

          <div className="grid gap-2">
            <Label htmlFor="confirm-new-password" className={authLabelClassName}>
              Confirmar senha
            </Label>
            <PasswordInput
              id="confirm-new-password"
              autoComplete="new-password"
              value={confirmPassword}
              onChange={(e) => setConfirmPassword(e.target.value)}
              className={authFieldClassName}
            />
          </div>
        </div>

        {error && (
          <p role="alert" className={authErrorClassName}>
            {error}
          </p>
        )}

        <div>
          <Button
            type="submit"
            className="h-11 rounded-xl px-5 font-semibold"
            disabled={isSaving}
          >
            {isSaving ? <Loader2 className="animate-spin" /> : null}
            {isGoogleOnly ? "Definir senha" : "Trocar senha"}
          </Button>
        </div>
      </form>
    </Section>
  );
}

// ── Onde está aberta ──────────────────────────────────────────────────────────

function SessionsSection() {
  const [isPending, setIsPending] = useState(false);
  const navigate = useNavigate();

  const handleLogoutAll = async () => {
    setIsPending(true);
    const result = await logoutAllAction();

    if (result.success) {
      toast.success("Todas as sessões foram terminadas.");
      void navigate({ to: "/login" });
      return;
    }
    setIsPending(false);
    toast.error(result.error ?? "Não foi possível terminar as sessões.");
  };

  return (
    <Section
      title="Dispositivos"
      description="Termina a sessão em todos os sítios onde a conta esteja aberta, incluindo este."
    >
      <Button
        type="button"
        variant="outline"
        className="h-11 rounded-xl px-5 font-medium"
        disabled={isPending}
        onClick={handleLogoutAll}
      >
        {isPending ? <Loader2 className="animate-spin" /> : <TriangleAlert />}
        Terminar todas as sessões
      </Button>
    </Section>
  );
}
