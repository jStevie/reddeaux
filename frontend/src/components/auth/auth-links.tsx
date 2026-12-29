"use client";

import { Bell, LogIn, LogOut, Settings } from "lucide-react";
import Link from "next/link";
import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";

import { Button } from "@/components/ui/button";
import { api, type User } from "@/lib/api";

export function AuthLinks() {
  const router = useRouter();
  const [user, setUser] = useState<User | null>(null);
  const [unread, setUnread] = useState(0);

  useEffect(() => {
    void api<{ user: User }>("/api/v1/auth/me").then(({ user: current }) => {
      setUser(current);
      return api<{ notifications: number; messages: number }>("/api/v1/inbox/unread-count");
    }).then((counts) => setUnread(counts.notifications + counts.messages)).catch(() => undefined);
  }, []);

  async function logout() {
    await api("/api/v1/auth/logout", { method: "DELETE" });
    setUser(null);
    router.refresh();
  }

  if (!user) {
    return (
      <Button asChild variant="outline" size="sm">
        <Link href="/login">
          <LogIn className="mr-2 h-4 w-4" />
          Sign in
        </Link>
      </Button>
    );
  }

  return (
    <div className="flex items-center gap-2">
      <span className="hidden text-sm font-semibold sm:block">{user.displayName}</span>
      <Button asChild variant="outline" size="sm">
        <Link href="/inbox" aria-label="Inbox" className="relative">
          <Bell className="h-4 w-4" />
          {unread ? <span className="absolute -right-2 -top-2 rounded-full bg-primary px-1.5 text-[10px] font-bold text-white">{unread}</span> : null}
        </Link>
      </Button>
      {user.roles.includes("platform_admin") ? (
        <Button asChild variant="outline" size="sm">
          <Link href="/admin/settings" aria-label="Platform settings">
            <Settings className="h-4 w-4" />
          </Link>
        </Button>
      ) : null}
      <Button variant="outline" size="sm" onClick={() => void logout()}>
        <LogOut className="h-4 w-4" />
      </Button>
    </div>
  );
}
