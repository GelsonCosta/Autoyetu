import React from "react";
import { Link } from "@tanstack/react-router";
import { appPath } from "@/lib/app-path";

export function AuthLayout({ children }: { children: React.ReactNode }) {
  return (
    <div className="relative flex min-h-svh flex-col justify-center items-center p-6 md:p-10 bg-radial-[circle_at_top] from-primary/10 via-background to-background overflow-hidden">
      {/* Decorative blurred background shapes */}
      <div className="absolute top-[-20%] left-[-10%] -z-10 h-[600px] w-[600px] rounded-full bg-primary/10 blur-[120px] opacity-70 animate-pulse duration-[8000ms]" />
      <div className="absolute bottom-[-20%] right-[-10%] -z-10 h-[600px] w-[600px] rounded-full bg-orange-600/5 blur-[120px] opacity-70" />

      <div className="flex w-full max-w-md flex-col gap-8 z-10">
        <Link to="/" className="flex items-center self-center transition-transform hover:scale-102 duration-200">
          <img src={appPath("/logo.png")} alt="Autoyetu" className="h-auto max-h-16 w-auto object-contain drop-shadow-sm" />
        </Link>
        {children}
      </div>
    </div>
  );
}
