"use client";

import { useEffect, useState } from "react";
import { appPath } from "@/lib/app-path";
import { cn } from "@/lib/utils";

/**
 * The panel that sits beside the auth forms.
 *
 * A fotografia sangra a coluna inteira e o texto assenta por cima dela. Antes a imagem era um
 * cartão pequeno a flutuar num painel escuro com o texto por baixo, o que deixava muito espaço
 * vazio e fazia o texto competir com a fotografia em vez de a acompanhar.
 *
 * As imagens são placeholders (Rawpixel Ltd, CC BY 2.0 — ver public/auth/CREDITS.md) e são
 * deliberadamente sobre o produto, não sobre pagamentos: esta é uma plataforma de automação, e
 * uma loja a passar um cartão não diria nada sobre o que aqui se faz. Por isso o texto fala de
 * ligar ferramentas e de acompanhar execuções.
 */
const SLIDES = [
  {
    image: "/auth/slide-1.jpg",
    title: "Automatize o que é repetitivo",
    description: "Ligue as suas ferramentas e deixe o trabalho fluir sozinho.",
  },
  {
    image: "/auth/slide-2.jpg",
    title: "Construa sem escrever código",
    description: "Arraste, ligue e publique — do rascunho à produção num só sítio.",
  },
  {
    image: "/auth/slide-3.jpg",
    title: "Acompanhe cada execução",
    description: "Histórico, erros e resultados num painel só.",
  },
] as const;

const SLIDE_INTERVAL_MS = 6000;

export function AuthSlider() {
  const [active, setActive] = useState(0);
  const [isPaused, setIsPaused] = useState(false);

  useEffect(() => {
    // Quem pediu menos movimento no sistema não leva com um carrossel a andar sozinho. Parar com o
    // rato por cima também conta: quem está a ler não quer o texto a mudar debaixo dos olhos.
    if (isPaused || window.matchMedia("(prefers-reduced-motion: reduce)").matches) return;

    const id = window.setInterval(
      () => setActive((current) => (current + 1) % SLIDES.length),
      SLIDE_INTERVAL_MS,
    );
    return () => window.clearInterval(id);
  }, [isPaused]);

  return (
    <div
      className="relative hidden overflow-hidden lg:flex lg:w-[46%] lg:flex-col xl:w-[48%]"
      onMouseEnter={() => setIsPaused(true)}
      onMouseLeave={() => setIsPaused(false)}
    >
      {SLIDES.map((slide, index) => (
        <img
          key={slide.image}
          src={appPath(slide.image)}
          alt=""
          aria-hidden={index !== active}
          decoding="async"
          className={cn(
            "absolute inset-0 size-full object-cover transition-opacity duration-700",
            index === active ? "opacity-100" : "opacity-0",
          )}
        />
      ))}

      {/* Véu de baixo para cima. Sem ele a legibilidade do texto dependeria de a fotografia calhar
          a ter uma zona escura onde o texto assenta — e nenhuma destas tem. */}
      <div className="absolute inset-0 bg-gradient-to-t from-black/85 via-black/35 to-black/5" />

      <div className="relative mt-auto p-10 xl:p-14">
        {/* Altura reservada: sem isto os indicadores sobem e descem a cada slide, porque os textos
            têm comprimentos diferentes */}
        <div className="flex min-h-[172px] flex-col justify-end xl:min-h-[188px]">
          <h2 className="font-heading text-3xl font-bold leading-[1.15] tracking-tight text-balance text-white xl:text-4xl">
            {SLIDES[active].title}
          </h2>
          <p className="mt-3 max-w-md text-sm leading-relaxed text-white/75 xl:text-base">
            {SLIDES[active].description}
          </p>
        </div>

        {/* Pontos circulares: vazados os inactivos, cheios e com halo o activo. As pastilhas da
            referência são barras; um círculo vazado contra um cheio diz o mesmo sem se parecer.
            O botão é maior que o ponto para continuar a ser um alvo de clique decente. */}
        <div className="mt-8 flex items-center gap-1">
          {SLIDES.map((slide, index) => {
            const isActive = index === active;
            return (
              <button
                key={slide.title}
                type="button"
                onClick={() => setActive(index)}
                aria-label={`Ir para o slide ${index + 1}`}
                aria-current={isActive}
                className="group flex size-6 items-center justify-center"
              >
                <span
                  className={cn(
                    "rounded-full transition-all duration-300",
                    isActive
                      ? "size-2.5 bg-white shadow-[0_0_0_4px_rgba(255,255,255,0.16)]"
                      : "size-2 border border-white/45 group-hover:border-white/80",
                  )}
                />
              </button>
            );
          })}
        </div>
      </div>
    </div>
  );
}
