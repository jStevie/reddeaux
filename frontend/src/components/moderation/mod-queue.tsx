"use client";

import { ArrowLeft, Check, X } from "lucide-react";
import Link from "next/link";
import { useCallback, useEffect, useState } from "react";

import { AuthLinks } from "@/components/auth/auth-links";
import { Button } from "@/components/ui/button";
import { api, type ModAction, type Report } from "@/lib/api";

export function ModQueue({ slug }: { slug: string }) {
  const [tab, setTab] = useState<"open" | "log">("open");
  const [reports, setReports] = useState<Report[]>([]);
  const [log, setLog] = useState<ModAction[]>([]);
  const [error, setError] = useState<string | null>(null);

  const load = useCallback(async () => {
    try {
      const [queue, actions] = await Promise.all([
        api<{ reports: Report[] }>(`/api/v1/communities/${slug}/reports?status=open`),
        api<{ actions: ModAction[] }>(`/api/v1/communities/${slug}/modlog`),
      ]);
      setReports(queue.reports);
      setLog(actions.actions);
      setError(null);
    } catch (requestError) {
      setError(requestError instanceof Error ? requestError.message : "Unable to load moderation queue");
    }
  }, [slug]);

  useEffect(() => {
    void load();
  }, [load]);

  async function resolve(report: Report, action: "dismiss" | "remove") {
    try {
      await api(`/api/v1/communities/${slug}/reports/${report.id}/resolve`, {
        method: "POST",
        body: JSON.stringify({ action, note: "" }),
      });
      await load();
    } catch (requestError) {
      setError(requestError instanceof Error ? requestError.message : "Unable to resolve report");
      await load();
    }
  }

  return (
    <main className="min-h-screen bg-background">
      <header className="border-b border-border bg-card">
        <div className="mx-auto flex max-w-4xl items-center gap-4 px-6 py-4">
          <Link href="/"><ArrowLeft className="h-5 w-5" /></Link>
          <span className="text-lg font-black">Moderation · {slug}</span>
          <div className="ml-auto"><AuthLinks /></div>
        </div>
      </header>
      <div className="mx-auto max-w-4xl px-6 py-8">
        {error ? <div className="mb-4 rounded-lg border border-red-200 bg-red-50 p-4 text-sm text-red-700">{error}</div> : null}
        <div className="mb-4 flex gap-2">
          <Button size="sm" variant={tab === "open" ? "default" : "outline"} onClick={() => setTab("open")}>Report queue ({reports.length})</Button>
          <Button size="sm" variant={tab === "log" ? "default" : "outline"} onClick={() => setTab("log")}>Mod log</Button>
        </div>
        {tab === "open" ? <section className="space-y-3">
          {reports.map((report) => (
            <article className="rounded-xl border border-border bg-card p-5" key={report.id}>
              <p className="text-xs uppercase tracking-wide text-slate-500">{report.targetType} reported by @{report.reporterUsername} · {report.reason}</p>
              <Link className="mt-2 block font-semibold hover:underline" href={`/posts/${report.postId}`}>{report.targetExcerpt || "(content unavailable)"}</Link>
              {report.details ? <p className="mt-2 text-sm text-slate-500">{report.details}</p> : null}
              <div className="mt-4 flex gap-2">
                <Button size="sm" variant="outline" onClick={() => void resolve(report, "dismiss")}><Check className="mr-2 h-4 w-4" />Dismiss</Button>
                <Button size="sm" onClick={() => void resolve(report, "remove")}><X className="mr-2 h-4 w-4" />Remove content</Button>
              </div>
            </article>
          ))}
          {!reports.length ? <p className="rounded-xl border border-dashed border-border p-8 text-center text-sm text-slate-500">The queue is empty.</p> : null}
        </section> : <section className="space-y-2">
          {log.map((entry) => (
            <p className="rounded-lg border border-border bg-card px-4 py-3 text-sm" key={entry.id}>
              <span className="font-bold">@{entry.moderatorUsername}</span> {entry.action} a {entry.targetType}
              {entry.note ? <span className="text-slate-500"> — {entry.note}</span> : null}
              <time className="ml-2 text-xs text-slate-400">{new Date(entry.createdAt).toLocaleString()}</time>
            </p>
          ))}
          {!log.length ? <p className="text-sm text-slate-500">No moderation actions yet.</p> : null}
        </section>}
      </div>
    </main>
  );
}
