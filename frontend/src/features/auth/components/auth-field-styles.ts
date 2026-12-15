import { cn } from "@/lib/utils";

/**
 * Estilo dos campos dos ecrãs de autenticação, num sítio só.
 *
 * Os campos são preenchidos em vez de transparentes: sobre o fundo do painel, um input só com
 * contorno lia-se como uma caixa vazia, e a área onde se pode clicar não se distinguia do resto.
 *
 * O contorno usa `foreground` com opacidade em vez do `border-input` do design system. Aquele tom
 * (quase branco no modo claro, quase preto no escuro) existe para separar superfícies encostadas
 * umas às outras; sobre o fundo lavado deste painel, um campo branco com uma borda quase branca
 * lia-se como um borrão sem limites. O `shadow-xs` acrescenta o relevo que faltava. Em ambos os
 * modos a borda é o mesmo preto/branco a 15%, por isso o campo lê-se igual nos dois.
 *
 * O foco é um halo macio em vez de um contorno duro — o contorno duro compete com o texto que se
 * está a escrever, que é a única coisa que importa naquele momento.
 *
 * O `aria-invalid` já tem estilo definido no próprio Input do design system, mas nunca era usado:
 * basta marcar o campo para o erro ficar visível no campo e não só na mensagem por baixo.
 */
export const authFieldClassName = cn(
  "h-11 rounded-xl bg-card px-3.5 shadow-xs",
  "border-foreground/15",
  "transition-[color,box-shadow,border-color,background-color] duration-200",
  "placeholder:text-muted-foreground/55",
  "hover:border-foreground/25",
  "focus-visible:border-primary focus-visible:ring-4 focus-visible:ring-primary/15",
  "aria-invalid:border-destructive aria-invalid:ring-4 aria-invalid:ring-destructive/20",
  // No escuro o preenchimento sobe para o cinza das superfícies: sobre preto puro, um campo que
  // ficasse preto fundia-se com a tela e voltava a parecer solto, que é o que se está a corrigir.
  "dark:bg-muted dark:border-foreground/20 dark:hover:border-foreground/35 dark:focus-visible:ring-primary/25",
);

/**
 * Rótulo do campo: um pouco mais pequeno que o corpo do texto e ligeiramente apagado. Identifica o
 * campo sem competir com o valor que está lá dentro.
 */
export const authLabelClassName = "text-[13px] font-medium text-foreground/75";

/** Mensagem de erro por baixo do campo. */
export const authErrorClassName = "text-[13px] font-medium text-destructive";

/** Botão principal. Alto o suficiente para não ser um alvo pequeno no telemóvel. */
export const authSubmitClassName =
  "h-11 w-full rounded-xl font-semibold shadow-sm transition-all duration-200 active:scale-[0.99] disabled:shadow-none";

/** Link no rodapé do formulário, com foco visível para quem navega por teclado. */
export const authLinkClassName =
  "rounded-sm font-semibold text-primary underline-offset-4 transition-colors hover:text-primary/80 hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary/40 focus-visible:ring-offset-2 focus-visible:ring-offset-background";
