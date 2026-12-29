"use client";

import { Check, Plus, Shield, Users } from "lucide-react";
import { useEffect, useState } from "react";
import Link from "next/link";

import { Button } from "@/components/ui/button";
import { api, type Community, type CommunityRule, type Flair } from "@/lib/api";

export function CommunityPage({ community: initial }: { community: Community }) {
  const [community, setCommunity] = useState(initial);
  const [rules, setRules] = useState<CommunityRule[]>([]);
  const [flairs, setFlairs] = useState<Flair[]>([]);
  const [pending, setPending] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [flairLabel, setFlairLabel] = useState("");

  useEffect(() => {
    void Promise.all([
      api<{ rules: CommunityRule[] }>(`/api/v1/communities/${community.slug}/rules`),
      api<{ flairs: Flair[] }>(`/api/v1/communities/${community.slug}/flairs`),
    ]).then(([ruleResult, flairResult]) => {
      setRules(ruleResult.rules);
      setFlairs(flairResult.flairs);
    }).catch(() => undefined);
  }, [community.slug]);

  async function membership() {
    setPending(true);
    setError(null);
    try {
      setCommunity(await api<Community>(
        `/api/v1/communities/${community.slug}/${community.joined ? "membership" : "join"}`,
        { method: community.joined ? "DELETE" : "POST" },
      ));
    } catch (requestError) {
      setError(requestError instanceof Error ? requestError.message : "Membership update failed");
    } finally {
      setPending(false);
    }
  }

  async function assignFlair(flair: Flair) {
    try {
      await api(`/api/v1/communities/${community.slug}/flair`, {
        method: "PUT",
        body: JSON.stringify({ flairId: flair.id }),
      });
    } catch (requestError) {
      setError(requestError instanceof Error ? requestError.message : "Flair assignment failed");
    }
  }

  async function createFlair(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    try {
      const form = new FormData(event.currentTarget);
      const created = await api<Flair>(`/api/v1/communities/${community.slug}/flairs`, {
        method: "POST",
        body: JSON.stringify({
          kind: form.get("kind"),
          label: flairLabel,
          color: form.get("color"),
          position: flairs.length,
        }),
      });
      setFlairs((current) => [...current, created]);
      setFlairLabel("");
    } catch (requestError) {
      setError(requestError instanceof Error ? requestError.message : "Flair creation failed");
    }
  }

  return (
    <main className="min-h-screen bg-background">
      <header className="border-b border-border bg-gradient-to-r from-orange-500 to-orange-400 text-white">
        <div className="mx-auto max-w-6xl px-6 py-14">
          <div className="flex items-end justify-between gap-6">
            <div>
              <p className="text-sm font-bold uppercase tracking-widest">Community</p>
              <h1 className="mt-2 text-4xl font-black">{community.name}</h1>
              <p className="mt-3 max-w-2xl text-orange-50">{community.description || "A community for people with something in common."}</p>
            </div>
            <Button variant="outline" className="border-white/50 text-white hover:text-foreground" onClick={() => void membership()} disabled={pending}>
              {community.joined ? <Check className="mr-2 h-4 w-4" /> : <Plus className="mr-2 h-4 w-4" />}
              {community.joined ? "Joined" : "Join community"}
            </Button>
          </div>
        </div>
      </header>
      <div className="mx-auto grid max-w-6xl gap-6 px-6 py-8 md:grid-cols-[minmax(0,1fr)_320px]">
        <section className="rounded-xl border border-border bg-card p-8">
          <h2 className="text-xl font-bold">Latest conversations</h2>
          <div className="mt-8 rounded-lg border border-dashed border-border p-12 text-center text-sm text-slate-500">
            Posts arrive in Milestone 4. For now, rules, membership, flairs, and routing are fully wired.
          </div>
          {error ? <p className="mt-4 rounded-lg bg-red-50 p-3 text-sm text-red-700">{error}</p> : null}
        </section>
        <aside className="space-y-5">
          <Card title="About" icon={<Users className="h-4 w-4" />}>
            <p className="text-sm text-slate-600">{community.description || "No description yet."}</p>
            <p className="mt-4 font-bold">{community.memberCount.toLocaleString()} members</p>
          </Card>
          <Card title="Community rules" icon={<Shield className="h-4 w-4" />}>
            {rules.length ? rules.map((rule) => (
              <div className="border-b border-border py-3 last:border-0" key={rule.id}>
                <p className="font-semibold">{rule.position}. {rule.title}</p>
                <p className="mt-1 text-xs leading-5 text-slate-500">{rule.description}</p>
              </div>
            )) : <p className="text-sm text-slate-500">No rules have been published.</p>}
          </Card>
          {flairs.length ? <Card title="Flairs"><div className="flex flex-wrap gap-2">{flairs.map((flair) => (
            community.joined && flair.kind === "user" ? (
              <button className="rounded-full px-3 py-1 text-xs font-semibold text-white" style={{ backgroundColor: flair.color }} key={flair.id} onClick={() => void assignFlair(flair)}>
                {flair.label}
              </button>
            ) : <span className="rounded-full px-3 py-1 text-xs font-semibold text-white" style={{ backgroundColor: flair.color }} key={flair.id}>{flair.label}</span>
          ))}</div></Card> : null}
          {community.role === "moderator" ? <Button asChild variant="outline" size="sm" className="w-full"><Link href={`/mod/${community.slug}`}>Moderation queue</Link></Button> : null}
          {community.role === "moderator" ? <Card title="Create flair">
            <form className="space-y-3" onSubmit={createFlair}>
              <input className="w-full rounded-md border border-border bg-background px-3 py-2 text-sm" placeholder="Flair label" value={flairLabel} onChange={(event) => setFlairLabel(event.target.value)} required />
              <div className="flex gap-2">
                <select className="rounded-md border border-border bg-background px-2 py-2 text-sm" name="kind">
                  <option value="post">Post</option>
                  <option value="user">User</option>
                </select>
                <input aria-label="Flair color" className="h-9 w-14 rounded-md border border-border" type="color" name="color" defaultValue="#2563eb" />
                <Button size="sm">Add</Button>
              </div>
            </form>
          </Card> : null}
          <Card title="Create your own">
            <p className="text-sm text-slate-500">Start a focused space for your topic.</p>
            <Button asChild variant="outline" className="mt-4 w-full" size="sm"><Link href="/communities/create">Create community</Link></Button>
          </Card>
        </aside>
      </div>
    </main>
  );
}

function Card({ title, icon, children }: { title: string; icon?: React.ReactNode; children: React.ReactNode }) {
  return <section className="rounded-xl border border-border bg-card p-5">
    <h2 className="flex items-center gap-2 font-bold">{icon}{title}</h2>
    <div className="mt-4">{children}</div>
  </section>;
}
