/**
 * Type declarations for the `next/*` modules this app imports.
 *
 * There is no Next.js here: `vite.config.ts` aliases every one of these specifiers to
 * `src/lib/next-compat.tsx`, which implements them for a Vite + TanStack Router application. The
 * alias is what makes the code build — but it is invisible to TypeScript, so without these
 * declarations the project only type-checked while a stray `next` package happened to be sitting in
 * node_modules. It was not in any lockfile, so a clean install removed it and `npm run build`
 * (`tsc && vite build`) failed on files that had never changed.
 *
 * Declaring them here makes the repository self-consistent, and states plainly the small surface
 * that is actually implemented instead of pulling in a framework-sized dependency for its types.
 */
declare module "next/link" {
  import type * as React from "react";

  export interface LinkProps extends React.AnchorHTMLAttributes<HTMLAnchorElement> {
    href: string;
    children?: React.ReactNode;
    /** Accepted and ignored; see the compat implementation. */
    prefetch?: boolean;
  }

  export const Link: React.ForwardRefExoticComponent<
    LinkProps & React.RefAttributes<HTMLAnchorElement>
  >;
  export default Link;
}

declare module "next/navigation" {
  export function useRouter(): {
    push: (url: string) => void;
    replace: (url: string) => void;
    back: () => void;
    forward: () => void;
    refresh: () => void;
    prefetch: (url: string) => void;
  };
  export function usePathname(): string;
  export function useSearchParams(): URLSearchParams;
  export function useParams<T extends Record<string, string> = Record<string, string>>(): T;
  export function redirect(url: string): void;
}

declare module "next/image" {
  import type * as React from "react";

  export interface ImageProps extends React.ImgHTMLAttributes<HTMLImageElement> {
    src: string;
    alt: string;
    width?: number;
    height?: number;
    fill?: boolean;
    priority?: boolean;
  }

  export function Image(props: ImageProps): React.ReactElement;
  export default Image;
}

declare module "next/font/google" {
  export function Inter(options?: unknown): { className: string; variable: string };
  export function JetBrains_Mono(options?: unknown): { className: string; variable: string };
}
