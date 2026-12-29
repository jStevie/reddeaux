"use client";

import { Plus, Trash2 } from "lucide-react";
import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";

import { Button } from "@/components/ui/button";
import { api, type Community, type RoutingConfig } from "@/lib/api";

type RuleInput = { title: string; description: string };

export function CreateCommunityForm() {
  const router = useRouter();
  const [rules, setRules] = useState<RuleInput[]>([]);
  const [routing, setRouting] = useState<RoutingConfig | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [pending, setPending] = useState(false);

  useEffect(() => {
    void api<RoutingConfig>("/api/v1/routing").then(setRouting).catch(() => null);
  }, []);

  async function submit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setPending(true);
    setError(null);
    const form = new FormData(event.currentTarget);
    try {
      const community = await api<Community>("/api/v1/communities", {
        method: "POST",
        body: JSON.stringify({
          slug: form.get("slug"),
          name: form.get("name"),
          description: form.get("description"),
          visibility: form.get("visibility"),
          rules,
        }),
      });
      router.push(`/${routing?.communityPrefix ?? "r"}/${community.slug}`);
    } catch (requestError) {
      setError(requestError instanceof Error ? requestError.message : "Community creation failed");
    } finally {
      setPending(false);
    }
  }

  return (
    <main className="min-h-screen bg-background px-6 py-12">
      <form className="mx-auto max-w-3xl space-y-6" onSubmit={submit}>
        <div>
          <h1 className="text-4xl font-black tracking-tight">Create a community</h1>
          <p className="mt-2 text-slate-600">Give people a focused place to connect, share, and moderate.</p>
        </div>
        <section className="rounded-xl border border-border bg-card p-6 space-y-5">
          <Field name="name" label="Community name" maxLength={80} />
          <label className="block text-sm font-semibold">
            URL slug
            <div className="mt-2 flex items-center rounded-lg border border-border bg-background px-3 focus-within:ring-2 focus-within:ring-primary">
              <span className="text-slate-400">/{routing?.communityPrefix ?? "r"}/</span>
              <input className="w-full bg-transparent py-2.5 outline-none" name="slug" minLength={3} maxLength={24} pattern="[a-z0-9_]+" required />
            </div>
          </label>
          <label className="block text-sm font-semibold">
            Description
            <textarea className="mt-2 w-full rounded-lg border border-border bg-background px-3 py-2.5 outline-none focus:ring-2 focus:ring-primary" name="description" maxLength={1000} rows={4} />
          </label>
          <label className="block text-sm font-semibold">
            Visibility
            <select className="mt-2 w-full rounded-lg border border-border bg-background px-3 py-2.5" name="visibility">
              <option value="public">Public</option>
              <option value="private">Private</option>
            </select>
          </label>
        </section>
        <section className="rounded-xl border border-border bg-card p-6">
          <div className="flex items-center justify-between">
            <h2 className="text-lg font-bold">Community rules</h2>
            <Button type="button" variant="outline" size="sm" onClick={() => setRules((value) => [...value, { title: "", description: "" }])}>
              <Plus className="mr-2 h-4 w-4" /> Add rule
            </Button>
          </div>
          <div className="mt-5 space-y-4">
            {rules.map((rule, index) => <div className="rounded-lg bg-muted p-4" key={index}>
              <div className="flex justify-between">
                <span className="text-sm font-bold">Rule {index + 1}</span>
                <button type="button" onClick={() => setRules((value) => value.filter((_, candidate) => candidate !== index))}><Trash2 className="h-4 w-4 text-slate-400" /></button>
              </div>
              <input className="mt-3 w-full rounded-md border border-border bg-background px-3 py-2 text-sm" placeholder="Rule title" value={rule.title} maxLength={120} onChange={(event) => updateRule(index, "title", event.target.value)} required />
              <textarea className="mt-2 w-full rounded-md border border-border bg-background px-3 py-2 text-sm" placeholder="Description" value={rule.description} maxLength={1000} onChange={(event) => updateRule(index, "description", event.target.value)} rows={2} />
            </div>)}
          </div>
        </section>
        {error ? <p className="rounded-lg bg-red-50 p-4 text-sm text-red-700">{error}</p> : null}
        <Button className="w-full" disabled={pending}>{pending ? "Creating…" : "Create community"}</Button>
      </form>
    </main>
  );

  function updateRule(index: number, field: keyof RuleInput, value: string) {
    setRules((current) => current.map((rule, candidate) => candidate === index ? { ...rule, [field]: value } : rule));
  }
}

function Field({ name, label, maxLength }: { name: string; label: string; maxLength: number }) {
  return <label className="block text-sm font-semibold">{label}
    <input className="mt-2 w-full rounded-lg border border-border bg-background px-3 py-2.5 outline-none focus:ring-2 focus:ring-primary" name={name} maxLength={maxLength} required />
  </label>;
}
