import React from "react";
import { Link } from "@tanstack/react-router";
import { AuthSlider } from "@/features/auth/components/auth-slider";

/**
 * Split auth screen: the product's story on one side, the form on the other.
 *
 * A altura do painel é fixada ao ecrã (`lg:h-svh`) em vez de ser deixada ao conteúdo. Sem isto o
 * painel da fotografia esticava até à altura do formulário, e como o registo tem quatro campos em
 * vez de dois, a imagem crescia até virar uma tira vertical enorme — o oposto do que uma
 * fotografia quer. Agora é o formulário que rola dentro do seu lado, e a fotografia fica sempre
 * do tamanho da janela.
 *
 * O `overflow-y-auto` fica só a partir de `lg`; abaixo disso o carrossel desaparece e a página
 * rola normalmente, que é o comportamento certo num telemóvel.
 */
export function AuthLayout({ children }: { children: React.ReactNode }) {
  return (
    <div className="flex min-h-svh lg:h-svh lg:overflow-hidden">
      <AuthSlider />

      {/* A lavagem radial usa o acento, que agora é preto no claro e branco no escuro: a 15%
          pintava meio painel e tirava contraste aos campos que assentam nele. A 8% lê-se como
          luz de fundo sem competir com o formulário. */}
      <div className="relative flex flex-1 flex-col bg-radial-[circle_at_top_right] from-primary/[0.08] via-background to-background px-6 py-8 sm:px-10 lg:overflow-y-auto lg:py-10">
        {/* `my-auto` em vez de `justify-center`: num contentor que rola, centrar por
            justify-content corta o topo do conteúdo quando ele é mais alto que o painel — e o topo
            fica inalcançável. Com margens automáticas, centra quando há espaço e alinha ao topo
            quando não há. */}
        <div className="mx-auto my-auto flex w-full max-w-sm flex-col gap-6">
          <Link
            to="/"
            aria-label="Autoyetu"
            className="flex items-center self-center rounded-md transition-transform duration-200 hover:scale-[1.02] focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary/40 focus-visible:ring-offset-4 focus-visible:ring-offset-background"
          >
            {/* Assinatura da marca, não um título: fica abaixo do h1 do formulário para não
                haver dois cabeçalhos do mesmo peso à disputa pela atenção. */}
            <span className="font-heading text-xl font-semibold tracking-tight">Autoyetu</span>
          </Link>
          {children}
        </div>

        <p className="mt-8 text-center text-[11px] text-muted-foreground/70">
          © {new Date().getFullYear()} Autoyetu. Todos os direitos reservados.
        </p>
      </div>
    </div>
  );
}
