"use client";

import { useNavigate } from "@tanstack/react-router";
import { ChevronsUpDown, LogOut, SunMoon, UserRound } from "lucide-react";
import { Avatar, AvatarFallback, AvatarImage } from "@/components/ui/avatar";
import {
  DropdownMenu,
  DropdownMenuCheckboxItem,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { SidebarMenuButton, SidebarMenuItem } from "@/components/ui/sidebar";
import { appPath } from "@/lib/app-path";
import { useAppTheme } from "@/lib/theme-store";
import { logoutAction } from "../actions/auth.actions";
import type { AuthUser } from "@/lib/session";

/**
 * Onde estava "Terminar Sessão" passa a estar a conta.
 *
 * O botão antigo era uma saída e mais nada. Aqui fica também o que se quer saber antes de sair —
 * com que conta é que se está a trabalhar — e o caminho para o perfil.
 *
 * O gatilho tem de funcionar com a barra recolhida: em modo ícone só fica a fotografia, e é o
 * `SidebarMenuButton` que trata disso, escondendo o texto que não cabe.
 */
export function ProfileMenu({ user }: { user: AuthUser }) {
  const navigate = useNavigate();
  const { isDark, setTheme } = useAppTheme();

  const initials = user.name
    .split(" ")
    .filter(Boolean)
    .slice(0, 2)
    .map((part) => part[0]?.toUpperCase())
    .join("");

  const handleLogout = async () => {
    await logoutAction();
    // Recarrega em vez de navegar: a sessão acabou de ser apagada no servidor, e uma navegação
    // suave deixaria estado em memória (átomos do editor, caches do react-query) da conta anterior.
    //
    // `appPath` e não "/login": o SPA vive sob a base `/app`, e um URL cru é resolvido pelo browser
    // contra a origem. Fica a faltar o prefixo e o servidor responde com o aviso de que a base é
    // "/app/" — o mesmo motivo pelo qual o `appPath` existe.
    window.location.href = appPath("/login");
  };

  return (
    <SidebarMenuItem>
      <DropdownMenu>
        {/* `render` e não `asChild`: este design system assenta em Base UI, que substitui o
            elemento por esta prop. O `asChild` é vocabulário do Radix — era ignorado e passado
            para o DOM, e o gatilho criava o seu próprio <button> por fora do botão da barra, com
            um botão dentro do outro.

            Sem `tooltip` de propósito: o `SidebarMenuButton` envolve-o num `TooltipTrigger`, que é
            outro botão — e aqui não faz falta, porque o menu já mostra o nome e o email por
            extenso. */}
        <DropdownMenuTrigger
          render={
            <SidebarMenuButton
              size="lg"
              className="data-[state=open]:bg-sidebar-accent data-[state=open]:text-sidebar-accent-foreground"
            />
          }
        >
          {/* As três peças do avatar levam a mesma forma: sem o `rounded-md` na imagem e no anel
              de contorno, a fotografia ficava recortada em círculo dentro de uma moldura quadrada. */}
          <Avatar className="size-7 shrink-0 rounded-md after:rounded-md">
            {user.avatar_url ? (
              <AvatarImage src={user.avatar_url} alt="" className="rounded-md" />
            ) : null}
            <AvatarFallback className="rounded-md text-[11px] font-medium">
              {initials || "?"}
            </AvatarFallback>
          </Avatar>
          {/* `min-w-0` é o que faz o botão respeitar a largura da barra. Num contentor flex o
              `min-width` por omissão é `auto`, que impede o filho de encolher abaixo do
              conteúdo — e sem ele o `truncate` lá dentro nunca chega a actuar: um nome ou email
              comprido empurra as setas para fora e o botão transborda. */}
          <div className="grid min-w-0 flex-1 text-left leading-tight">
            <span className="truncate text-[13px] font-medium">{user.name}</span>
            <span className="truncate text-[11px] text-muted-foreground">{user.email}</span>
          </div>
          <ChevronsUpDown className="ml-auto size-4 shrink-0 opacity-60" />
        </DropdownMenuTrigger>

        <DropdownMenuContent align="end" side="top" className="w-60">
          {/* O rótulo tem de estar dentro de um Group. No Base UI o GroupLabel pertence ao grupo —
              ao contrário do Radix, onde é um <div> solto — e fora dele o menu rebenta com
              "MenuGroupContext is missing". */}
          <DropdownMenuGroup>
            <DropdownMenuLabel className="font-normal">
              <div className="flex flex-col gap-1">
                <span className="truncate text-[13px] font-medium">{user.name}</span>
                <span className="truncate text-[11px] text-muted-foreground">{user.email}</span>
              </div>
            </DropdownMenuLabel>
          </DropdownMenuGroup>

          <DropdownMenuSeparator />

          <DropdownMenuItem onClick={() => void navigate({ to: "/profile" })}>
            <UserRound className="size-4" />
            Perfil
          </DropdownMenuItem>

          {/* Um interruptor, não um item que navega: o visto à direita diz em que estado está, e o
              ícone é o do assunto (claro/escuro) em vez de mostrar a lua quando está escuro — um
              ícone que muda com o estado é lido como estado, e ficava a repetir o visto ao lado.

              `closeOnClick={false}` é o que faz isto ser um interruptor e não um comando: o menu
              fica aberto e vê-se o tema a mudar por trás dele. Fechar a cada clique obrigava a
              reabrir o menu para voltar atrás. */}
          <DropdownMenuCheckboxItem
            checked={isDark}
            onCheckedChange={(checked) => setTheme(checked ? "dark" : "light")}
            closeOnClick={false}
          >
            <SunMoon className="size-4" />
            Tema escuro
          </DropdownMenuCheckboxItem>

          <DropdownMenuSeparator />

          <DropdownMenuItem
            onClick={handleLogout}
            className="text-destructive focus:text-destructive"
          >
            <LogOut className="size-4" />
            Terminar sessão
          </DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>
    </SidebarMenuItem>
  );
}
