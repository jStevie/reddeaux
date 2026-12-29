import { ArrowRight, Boxes, Database, ShieldCheck } from "lucide-react";
import Link from "next/link";

import { SystemStatusPanel } from "@/components/system-status";
import { AuthLinks } from "@/components/auth/auth-links";
import { Button } from "@/components/ui/button";

const capabilities = [
  { icon: Database, title: "Portable persistence", copy: "SQLite for zero-config local operation and PostgreSQL for pooled production workloads." },
  { icon: Boxes, title: "Replica-safe runtime", copy: "Stateless services with Redis-backed caching and distributed locks for scheduled work." },
  { icon: ShieldCheck, title: "Security foundations", copy: "Strict configuration validation, isolated providers, and readiness-aware deployment." },
];

export default function Home() {
  return (
    <main className="min-h-screen">
      <header className="border-b border-border bg-card/80">
        <div className="mx-auto flex max-w-6xl items-center justify-between px-6 py-4">
          <Link href="/" className="text-xl font-black tracking-tight">
            reddeaux<span className="text-primary">.</span>
          </Link>
          <div className="flex items-center gap-3">
            <Button asChild variant="outline" size="sm">
              <Link href="#status">
                System status <ArrowRight className="ml-2 h-4 w-4" />
              </Link>
            </Button>
            <AuthLinks />
          </div>
        </div>
      </header>
      <section className="mx-auto max-w-6xl px-6 py-20">
        <div className="max-w-3xl">
          <span className="rounded-full border border-orange-200 bg-orange-50 px-3 py-1 text-xs font-bold uppercase tracking-widest text-orange-700">
            Milestone 2 authentication
          </span>
          <h1 className="mt-6 text-5xl font-black tracking-tight sm:text-6xl">
            A modern community platform, built for replicas.
          </h1>
          <p className="mt-6 max-w-2xl text-lg leading-8 text-slate-600">
            Local sign-in, modular external identity providers, platform-admin settings, and encrypted dynamic configuration now sit on the replica-safe foundation.
          </p>
        </div>
        <div className="mt-14 grid gap-5 md:grid-cols-3">
          {capabilities.map(({ icon: Icon, title, copy }) => (
            <article className="rounded-xl border border-border bg-card p-6" key={title}>
              <Icon className="h-6 w-6 text-primary" />
              <h2 className="mt-5 text-lg font-bold">{title}</h2>
              <p className="mt-2 text-sm leading-6 text-slate-600">{copy}</p>
            </article>
          ))}
        </div>
        <div id="status" className="mt-8">
          <SystemStatusPanel />
        </div>
      </section>
    </main>
  );
}
