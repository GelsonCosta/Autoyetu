import React from "react";
import {
  Link as TanStackLink,
  useNavigate,
  useLocation,
  useSearch,
  useParams as useTanStackParams,
  redirect as tanstackRedirect,
} from "@tanstack/react-router";

// --- Next/Link Compatibility ---
export interface LinkProps extends React.AnchorHTMLAttributes<HTMLAnchorElement> {
  href: string;
  children?: React.ReactNode;
  /** Accepted and ignored: Next prefetches routes, TanStack Router does its own. */
  prefetch?: boolean;
}

export const Link = React.forwardRef<HTMLAnchorElement, LinkProps>(
  ({ href, children, prefetch: _prefetch, ...props }, ref) => {
    return (
      <TanStackLink to={href} ref={ref} {...props}>
        {children}
      </TanStackLink>
    );
  },
);
Link.displayName = "Link";

// --- Next/Navigation Compatibility ---
export function useRouter() {
  const navigate = useNavigate();
  const location = useLocation();

  return {
    push: (url: string) => navigate({ to: url }),
    replace: (url: string) => navigate({ to: url, replace: true }),
    back: () => window.history.back(),
    forward: () => window.history.forward(),
    refresh: () => window.location.reload(),
    pathname: location.pathname,
  };
}

export function usePathname(): string {
  const location = useLocation();
  return location.pathname;
}

export function useSearchParams(): URLSearchParams {
  const search = (useSearch as any)({ strict: false }) as Record<string, any>;
  const params = new URLSearchParams();
  if (search && typeof search === "object") {
    Object.entries(search).forEach(([key, value]) => {
      if (value !== undefined && value !== null) {
        params.set(key, String(value));
      }
    });
  }
  return params;
}

export function useParams<T extends Record<string, string> = Record<string, string>>(): T {
  try {
    return (useTanStackParams as any)({ strict: false }) as T;
  } catch {
    return {} as T;
  }
}

export function redirect(url: string) {
  throw tanstackRedirect({ to: url });
}

// --- Next/Image Compatibility ---
export interface ImageProps extends React.ImgHTMLAttributes<HTMLImageElement> {
  src: string;
  alt: string;
  width?: number | string;
  height?: number | string;
  fill?: boolean;
  priority?: boolean;
}

export function Image({ src, alt, width, height, fill, priority, className, style, ...props }: ImageProps) {
  const combinedStyle: React.CSSProperties = {
    ...(fill
      ? {
          position: "absolute",
          height: "100%",
          width: "100%",
          left: 0,
          top: 0,
          right: 0,
          bottom: 0,
          objectFit: "cover",
        }
      : {}),
    ...style,
  };

  return (
    <img
      src={src}
      alt={alt}
      width={width}
      height={height}
      className={className}
      style={combinedStyle}
      {...props}
    />
  );
}

// --- Next/Font/Google Compatibility ---
export function Inter(options?: any) {
  return { className: "font-sans", variable: "--font-sans" };
}

export function JetBrains_Mono(options?: any) {
  return { className: "font-mono", variable: "--font-geist-mono" };
}

export default Link;
