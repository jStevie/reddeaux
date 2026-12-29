"use client";

import { Github, KeyRound, LogIn, UserPlus } from "lucide-react";
import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";

import { Button } from "@/components/ui/button";
import { api, type AuthMethods, type User } from "@/lib/api";

export function LoginForm() {
  const router = useRouter();
  const [methods, setMethods] = useState<AuthMethods | null>(null);
  const [registering, setRegistering] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [pending, setPending] = useState(false);

  useEffect(() => {
    void api<AuthMethods>("/api/v1/auth/methods")
      .then(setMethods)
      .catch((requestError: unknown) => setError(requestError instanceof Error ? requestError.message : "Unable to load login methods"));
  }, []);

  async function submit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setPending(true);
    setError(null);
    const form = new FormData(event.currentTarget);
    try {
      await api<{ user: User }>(registering ? "/api/v1/auth/register" : "/api/v1/auth/login", {
        method: "POST",
        body: JSON.stringify(Object.fromEntries(form)),
      });
      router.push("/");
      router.refresh();
    } catch (requestError) {
      setError(requestError instanceof Error ? requestError.message : "Authentication failed");
    } finally {
      setPending(false);
    }
  }

  return (
    <section className="w-full max-w-md rounded-2xl border border-border bg-card p-8 shadow-xl">
      <div className="flex h-12 w-12 items-center justify-center rounded-xl bg-primary/10 text-primary">
        <KeyRound />
      </div>
      <h1 className="mt-5 text-3xl font-black tracking-tight">
        {registering ? "Create an account" : "Welcome back"}
      </h1>
      <p className="mt-2 text-sm text-slate-600">Sign in to join conversations and manage your communities.</p>

      <div className="mt-6 space-y-3">
        {methods?.oidc ? (
          <Button className="w-full" variant="outline" asChild>
            <a href="/api/v1/auth/oidc/start">
              <KeyRound className="mr-2 h-4 w-4" />
              Continue with {methods.oidcProvider || "SSO"}
            </a>
          </Button>
        ) : null}
        {methods?.github ? (
          <Button className="w-full" variant="outline" asChild>
            <a href="/api/v1/auth/github/start">
              <Github className="mr-2 h-4 w-4" />
              Continue with GitHub
            </a>
          </Button>
        ) : null}
      </div>

      {methods?.local ? (
        <form className="mt-6 space-y-4" onSubmit={submit}>
          {registering ? (
            <>
              <Field label="Display name" name="displayName" type="text" autoComplete="name" />
              <Field label="Username" name="username" type="text" autoComplete="username" />
            </>
          ) : null}
          <Field label="Email" name="email" type="email" autoComplete="email" />
          <Field
            label="Password"
            name="password"
            type="password"
            autoComplete={registering ? "new-password" : "current-password"}
            minLength={registering ? 12 : undefined}
          />
          {error ? <p className="rounded-lg bg-red-50 p-3 text-sm text-red-700">{error}</p> : null}
          <Button className="w-full" disabled={pending}>
            {registering ? <UserPlus className="mr-2 h-4 w-4" /> : <LogIn className="mr-2 h-4 w-4" />}
            {pending ? "Please wait…" : registering ? "Create account" : "Sign in"}
          </Button>
          {methods.registration ? (
            <button
              className="w-full text-sm font-semibold text-primary hover:underline"
              type="button"
              onClick={() => setRegistering((value) => !value)}
            >
              {registering ? "Already have an account? Sign in" : "New here? Create an account"}
            </button>
          ) : null}
        </form>
      ) : null}
      {!methods && !error ? <p className="mt-6 text-sm text-slate-500">Loading available login methods…</p> : null}
    </section>
  );
}

function Field(props: {
  label: string;
  name: string;
  type: string;
  autoComplete?: string;
  minLength?: number;
}) {
  return (
    <label className="block text-sm font-semibold">
      {props.label}
      <input
        className="mt-2 w-full rounded-lg border border-border bg-background px-3 py-2.5 outline-none transition focus:ring-2 focus:ring-primary"
        name={props.name}
        type={props.type}
        autoComplete={props.autoComplete}
        minLength={props.minLength}
        required
      />
    </label>
  );
}
