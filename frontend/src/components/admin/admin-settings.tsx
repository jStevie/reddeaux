"use client";

import { Check, Loader2, LockKeyhole, RotateCcw, Save, ShieldCheck } from "lucide-react";
import { useCallback, useEffect, useMemo, useState } from "react";
import { useRouter } from "next/navigation";

import { Button } from "@/components/ui/button";
import { api, ApiError, type Setting, type User } from "@/lib/api";

const sectionNames: Record<string, string> = {
  branding: "Branding",
  auth: "Authentication & SSO",
};

export function AdminSettings() {
  const router = useRouter();
  const [settings, setSettings] = useState<Setting[]>([]);
  const [edited, setEdited] = useState<Record<string, string>>({});
  const [user, setUser] = useState<User | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);
  const [saved, setSaved] = useState(false);

  const load = useCallback(async () => {
    try {
      const current = await api<{ user: User }>("/api/v1/auth/me");
      if (!current.user.roles.includes("platform_admin")) {
        router.replace("/");
        return;
      }
      setUser(current.user);
      const result = await api<{ settings: Setting[] }>("/api/v1/admin/settings/");
      setSettings(result.settings);
      setEdited({});
      setError(null);
    } catch (requestError) {
      if (requestError instanceof ApiError && (requestError.status === 401 || requestError.status === 403)) {
        router.replace(requestError.status === 401 ? "/login" : "/");
        return;
      }
      setError(requestError instanceof Error ? requestError.message : "Unable to load settings");
    }
  }, [router]);

  useEffect(() => {
    void load();
  }, [load]);

  const grouped = useMemo(() => {
    return settings.reduce<Record<string, Setting[]>>((groups, setting) => {
      const section = setting.key.split(".")[0];
      groups[section] = [...(groups[section] ?? []), setting];
      return groups;
    }, {});
  }, [settings]);

  async function save() {
    setSaving(true);
    setSaved(false);
    try {
      await api("/api/v1/admin/settings/", {
        method: "PATCH",
        body: JSON.stringify({
          settings: Object.entries(edited).map(([key, value]) => ({ key, value })),
        }),
      });
      await load();
      setSaved(true);
    } catch (requestError) {
      setError(requestError instanceof Error ? requestError.message : "Settings update failed");
    } finally {
      setSaving(false);
    }
  }

  return (
    <main className="min-h-screen bg-background">
      <header className="border-b border-border bg-card">
        <div className="mx-auto flex max-w-5xl items-center gap-3 px-6 py-5">
          <ShieldCheck className="text-primary" />
          <div>
            <h1 className="font-black">Platform settings</h1>
            <p className="text-xs text-slate-500">{user ? `Signed in as ${user.displayName}` : "Verifying access…"}</p>
          </div>
          <div className="ml-auto flex gap-2">
            <Button variant="outline" size="sm" onClick={() => void load()}>
              <RotateCcw className="mr-2 h-4 w-4" />
              Reload
            </Button>
            <Button size="sm" disabled={saving || Object.keys(edited).length === 0} onClick={() => void save()}>
              {saving ? <Loader2 className="mr-2 h-4 w-4 animate-spin" /> : <Save className="mr-2 h-4 w-4" />}
              Save changes
            </Button>
          </div>
        </div>
      </header>

      <div className="mx-auto max-w-5xl space-y-6 px-6 py-10">
        {error ? <div className="rounded-lg border border-red-200 bg-red-50 p-4 text-sm text-red-700">{error}</div> : null}
        {saved ? (
          <div className="flex items-center gap-2 rounded-lg border border-emerald-200 bg-emerald-50 p-4 text-sm text-emerald-700">
            <Check className="h-4 w-4" /> Settings saved and cache invalidated.
          </div>
        ) : null}
        {Object.entries(grouped).map(([section, values]) => (
          <section className="rounded-xl border border-border bg-card p-6 shadow-sm" key={section}>
            <h2 className="text-xl font-bold">{sectionNames[section] ?? section}</h2>
            <div className="mt-6 grid gap-5 md:grid-cols-2">
              {values.map((setting) => (
                <label className="block text-sm font-semibold" key={setting.key}>
                  <span className="flex items-center gap-1.5">
                    {setting.secret ? <LockKeyhole className="h-3.5 w-3.5 text-slate-400" /> : null}
                    {humanize(setting.key)}
                  </span>
                  <input
                    className="mt-2 w-full rounded-lg border border-border bg-background px-3 py-2.5 font-normal outline-none transition focus:ring-2 focus:ring-primary"
                    type={setting.secret ? "password" : "text"}
                    value={edited[setting.key] ?? setting.value}
                    placeholder={setting.secret ? (setting.value ? "Leave unchanged or enter a new secret" : "Not configured") : ""}
                    onChange={(event) =>
                      setEdited((current) => ({ ...current, [setting.key]: event.target.value }))
                    }
                  />
                  <span className="mt-1 block truncate text-xs font-normal text-slate-400">{setting.key}</span>
                </label>
              ))}
            </div>
          </section>
        ))}
      </div>
    </main>
  );
}

function humanize(key: string) {
  return key
    .split(".")
    .slice(1)
    .join(" ")
    .replaceAll("_", " ")
    .replace(/\b\w/g, (character) => character.toUpperCase());
}
