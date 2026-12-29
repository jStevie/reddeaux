"use client";

import { ArrowLeft, Bell, Send } from "lucide-react";
import Link from "next/link";
import { useCallback, useEffect, useState } from "react";

import { AuthLinks } from "@/components/auth/auth-links";
import { Button } from "@/components/ui/button";
import { api, type Conversation, type DirectMessage, type Notification } from "@/lib/api";

export function Inbox() {
  const [tab, setTab] = useState<"notifications" | "messages">("notifications");
  const [notifications, setNotifications] = useState<Notification[]>([]);
  const [conversations, setConversations] = useState<Conversation[]>([]);
  const [peer, setPeer] = useState("");
  const [thread, setThread] = useState<DirectMessage[]>([]);
  const [draft, setDraft] = useState("");
  const [error, setError] = useState<string | null>(null);

  const loadNotifications = useCallback(async () => {
    try {
      setNotifications((await api<{ notifications: Notification[] }>("/api/v1/inbox")).notifications);
    } catch (requestError) {
      setError(requestError instanceof Error ? requestError.message : "Unable to load inbox");
    }
  }, []);

  const loadConversations = useCallback(async () => {
    try {
      setConversations((await api<{ conversations: Conversation[] }>("/api/v1/messages")).conversations);
    } catch (requestError) {
      setError(requestError instanceof Error ? requestError.message : "Unable to load messages");
    }
  }, []);

  const openThread = useCallback(async (username: string) => {
    setPeer(username);
    try {
      setThread((await api<{ messages: DirectMessage[] }>(`/api/v1/messages/${encodeURIComponent(username)}`)).messages);
      setError(null);
      await loadConversations();
    } catch (requestError) {
      setThread([]);
      setError(requestError instanceof Error ? requestError.message : "Unable to open conversation");
    }
  }, [loadConversations]);

  useEffect(() => {
    void loadNotifications();
    void loadConversations();
  }, [loadNotifications, loadConversations]);

  async function markRead(id: string) {
    await api(`/api/v1/inbox/${id}/read`, { method: "POST" }).catch(() => undefined);
    await loadNotifications();
  }

  async function markAllRead() {
    await api("/api/v1/inbox/read-all", { method: "POST" }).catch(() => undefined);
    await loadNotifications();
  }

  async function send(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    try {
      await api("/api/v1/messages", { method: "POST", body: JSON.stringify({ recipient: peer, body: draft }) });
      setDraft("");
      await openThread(peer);
    } catch (requestError) {
      setError(requestError instanceof Error ? requestError.message : "Message failed");
    }
  }

  return (
    <main className="min-h-screen bg-background">
      <header className="border-b border-border bg-card">
        <div className="mx-auto flex max-w-4xl items-center gap-4 px-6 py-4">
          <Link href="/"><ArrowLeft className="h-5 w-5" /></Link>
          <span className="text-lg font-black">Inbox</span>
          <div className="ml-auto"><AuthLinks /></div>
        </div>
      </header>
      <div className="mx-auto max-w-4xl px-6 py-8">
        {error ? <div className="mb-4 rounded-lg border border-red-200 bg-red-50 p-4 text-sm text-red-700">{error}</div> : null}
        <div className="mb-4 flex gap-2">
          <Button size="sm" variant={tab === "notifications" ? "default" : "outline"} onClick={() => setTab("notifications")}>Notifications</Button>
          <Button size="sm" variant={tab === "messages" ? "default" : "outline"} onClick={() => setTab("messages")}>Messages</Button>
          {tab === "notifications" ? <Button className="ml-auto" size="sm" variant="outline" onClick={() => void markAllRead()}>Mark all read</Button> : null}
        </div>

        {tab === "notifications" ? <section className="space-y-2">
          {notifications.map((item) => (
            <article className={`rounded-xl border border-border p-4 ${item.isRead ? "bg-card" : "bg-orange-50"}`} key={item.id}>
              <div className="flex items-start gap-3">
                <Bell className="mt-1 h-4 w-4 text-primary" />
                <div className="min-w-0 flex-1">
                  <Link className="font-semibold hover:underline" href={item.link || "/"} onClick={() => void markRead(item.id)}>{item.title}</Link>
                  {item.body ? <p className="mt-1 truncate text-sm text-slate-500">{item.body}</p> : null}
                </div>
                <time className="text-xs text-slate-400">{new Date(item.createdAt).toLocaleString()}</time>
              </div>
            </article>
          ))}
          {!notifications.length ? <p className="rounded-xl border border-dashed border-border p-8 text-center text-sm text-slate-500">You are all caught up.</p> : null}
        </section> : <section className="grid gap-4 md:grid-cols-[16rem_1fr]">
          <aside className="space-y-2">
            <form className="flex gap-2" onSubmit={(event) => { event.preventDefault(); if (peer) void openThread(peer); }}>
              <input className="min-w-0 flex-1 rounded-md border border-border bg-background px-3 py-2 text-sm" placeholder="Username" value={peer} onChange={(event) => setPeer(event.target.value)} />
              <Button size="sm" variant="outline">Open</Button>
            </form>
            {conversations.map((conversation) => (
              <button className="w-full rounded-lg border border-border bg-card p-3 text-left hover:bg-muted" onClick={() => void openThread(conversation.peerUsername)} key={conversation.peerId}>
                <span className="flex items-center justify-between text-sm font-bold">@{conversation.peerUsername}
                  {conversation.unread ? <span className="rounded-full bg-primary px-2 text-xs text-white">{conversation.unread}</span> : null}
                </span>
                <span className="block truncate text-xs text-slate-500">{conversation.lastMessage}</span>
              </button>
            ))}
          </aside>
          <div className="rounded-xl border border-border bg-card p-4">
            <div className="max-h-96 space-y-2 overflow-y-auto">
              {thread.map((message) => (
                <p className={`max-w-[80%] whitespace-pre-wrap break-words rounded-lg px-3 py-2 text-sm ${message.senderUsername === peer ? "bg-muted" : "ml-auto bg-primary text-white"}`} key={message.id}>{message.body}</p>
              ))}
              {!thread.length ? <p className="text-center text-sm text-slate-500">Open a conversation or enter a username to start one.</p> : null}
            </div>
            <form className="mt-4 flex gap-2" onSubmit={send}>
              <input className="min-w-0 flex-1 rounded-md border border-border bg-background px-3 py-2 text-sm" placeholder="Write a message" value={draft} onChange={(event) => setDraft(event.target.value)} required />
              <Button size="sm" disabled={!peer}><Send className="h-4 w-4" /></Button>
            </form>
          </div>
        </section>}
      </div>
    </main>
  );
}
