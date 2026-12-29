"use client";

import { useEffect, useState } from "react";

import { CommunityPage } from "@/components/community/community-page";
import { api, type Community, type RoutingConfig } from "@/lib/api";

export function DynamicRoute({ path }: { path: string[] }) {
  const [result, setResult] = useState<"loading" | "missing" | Community | UserProfile>("loading");

  useEffect(() => {
    void resolve(path);
  }, [path]);

  async function resolve(segments: string[]) {
    try {
      const routing = await api<RoutingConfig>("/api/v1/routing");
      if (segments[0] === routing.communityPrefix && segments[1]) {
        setResult(await api<Community>(`/api/v1/communities/${encodeURIComponent(segments[1])}`));
        return;
      }
      if (routing.userPrefix === "@" && segments.length === 1 && segments[0].startsWith("@")) {
        setResult(await api<UserProfile>(`/api/v1/@${encodeURIComponent(segments[0].slice(1))}`));
        return;
      }
      if (segments[0] === routing.userPrefix && segments[1]) {
        setResult(await api<UserProfile>(`/api/v1/${routing.userPrefix}/${encodeURIComponent(segments[1])}`));
        return;
      }
      setResult("missing");
    } catch {
      setResult("missing");
    }
  }

  if (result === "loading") {
    return <div className="grid min-h-screen place-items-center text-sm text-slate-500">Loading route…</div>;
  }
  if (result === "missing") {
    return (
      <main className="grid min-h-screen place-items-center px-6 text-center">
        <div>
          <p className="text-6xl font-black text-primary">404</p>
          <h1 className="mt-3 text-2xl font-bold">This route does not exist</h1>
        </div>
      </main>
    );
  }
  if ("slug" in result) {
    return <CommunityPage community={result} />;
  }
  return <UserProfilePage user={result} />;
}

type UserProfile = {
  id: string;
  username: string;
  displayName: string;
  roles: string[];
  createdAt: string;
};

function UserProfilePage({ user }: { user: UserProfile }) {
  return (
    <main className="min-h-screen bg-background px-6 py-16">
      <section className="mx-auto max-w-3xl rounded-2xl border border-border bg-card p-8">
        <div className="flex h-16 w-16 items-center justify-center rounded-full bg-primary text-2xl font-black text-white">
          {user.displayName[0]?.toUpperCase()}
        </div>
        <h1 className="mt-5 text-3xl font-black">{user.displayName}</h1>
        <p className="mt-1 text-slate-500">@{user.username}</p>
        <div className="mt-6 flex gap-2">
          {user.roles.map((role) => (
            <span className="rounded-full bg-muted px-3 py-1 text-xs font-semibold" key={role}>{role}</span>
          ))}
        </div>
      </section>
    </main>
  );
}
