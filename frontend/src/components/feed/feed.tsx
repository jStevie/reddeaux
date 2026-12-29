"use client";

import { ArrowDown, ArrowUp, Columns3, ExternalLink, Image, LayoutList, MessageSquare, Plus, Search, Send } from "lucide-react";
import { useEffect, useState } from "react";
import ReactMarkdown from "react-markdown";
import remarkGfm from "remark-gfm";
import rehypeSanitize from "rehype-sanitize";
import Link from "next/link";

import { AuthLinks } from "@/components/auth/auth-links";
import { Button } from "@/components/ui/button";
import { api, ApiError, type Community, type Post, type PostMedia, type RoutingConfig, type SearchResult } from "@/lib/api";

type Sort = "hot" | "new" | "top" | "controversial";
type View = "card" | "compact";

export function Feed() {
  const [posts, setPosts] = useState<Post[]>([]);
  const [communities, setCommunities] = useState<Community[]>([]);
  const [routing, setRouting] = useState<RoutingConfig>({ communityPrefix: "r", userPrefix: "u" });
  const [sort, setSort] = useState<Sort>("hot");
  const [time, setTime] = useState("day");
  const [view, setView] = useState<View>("card");
  const [community, setCommunity] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [composing, setComposing] = useState(false);

  useEffect(() => {
    void Promise.all([
      api<RoutingConfig>("/api/v1/routing").catch(() => ({ communityPrefix: "r", userPrefix: "u" })),
      api<{ communities: Community[] }>("/api/v1/communities").catch(() => ({ communities: [] })),
    ]).then(([prefixes, listed]) => {
      setRouting(prefixes);
      setCommunities(listed.communities);
    });
  }, []);

  useEffect(() => {
    setError(null);
    const query = new URLSearchParams({ sort, time });
    if (community) query.set("community", community);
    void api<{ posts: Post[] }>(`/api/v1/posts?${query}`)
      .then((result) => setPosts(result.posts))
      .catch((requestError: unknown) => setError(requestError instanceof Error ? requestError.message : "Unable to load feed"));
  }, [sort, time, community]);

  function replacePost(updated: Post) {
    setPosts((current) => current.map((post) => post.id === updated.id ? updated : post));
  }

  return (
    <div className="min-h-screen bg-background">
      <Header routing={routing} />
      <div className="mx-auto grid max-w-[1500px] grid-cols-1 gap-5 px-4 py-5 lg:grid-cols-[250px_minmax(0,760px)_300px]">
        <aside className="hidden lg:block">
          <nav className="sticky top-20 space-y-2 rounded-xl border border-border bg-card p-3 text-sm">
            <button className="w-full rounded-lg bg-primary/10 px-3 py-2 text-left font-bold text-primary" onClick={() => setCommunity("")}>Home feed</button>
            <Button className="w-full" size="sm" asChild><Link href="/communities/create"><Plus className="mr-2 h-4 w-4" />Create community</Link></Button>
            <p className="px-3 pt-4 text-xs font-bold uppercase tracking-widest text-slate-400">Communities</p>
            {communities.map((item) => (
              <button className={`w-full truncate rounded-lg px-3 py-2 text-left hover:bg-muted ${community === item.slug ? "font-bold" : ""}`} key={item.id} onClick={() => setCommunity(item.slug)}>
                /{routing.communityPrefix}/{item.slug}
              </button>
            ))}
          </nav>
        </aside>

        <main className="min-w-0">
          <div className="mb-4 flex flex-wrap items-center gap-2 rounded-xl border border-border bg-card p-3">
            <Button variant="outline" size="sm" onClick={() => setComposing(true)}><Plus className="mr-2 h-4 w-4" />Create post</Button>
            <select aria-label="Feed sort" className="rounded-lg bg-muted px-3 py-2 text-sm font-semibold" value={sort} onChange={(event) => setSort(event.target.value as Sort)}>
              <option value="hot">Hot</option><option value="new">New</option><option value="top">Top</option><option value="controversial">Controversial</option>
            </select>
            <select aria-label="Time range" className="rounded-lg bg-muted px-3 py-2 text-sm font-semibold" value={time} onChange={(event) => setTime(event.target.value)}>
              <option value="hour">Past hour</option><option value="day">Today</option><option value="week">This week</option><option value="month">This month</option><option value="year">This year</option><option value="all">All time</option>
            </select>
            <div className="ml-auto flex rounded-lg bg-muted p-1">
              <button className={`rounded px-2 py-1 ${view === "card" ? "bg-card shadow" : ""}`} onClick={() => setView("card")} aria-label="Card view"><Columns3 className="h-4 w-4" /></button>
              <button className={`rounded px-2 py-1 ${view === "compact" ? "bg-card shadow" : ""}`} onClick={() => setView("compact")} aria-label="Compact view"><LayoutList className="h-4 w-4" /></button>
            </div>
          </div>
          {composing ? <Composer communities={communities} onClose={() => setComposing(false)} onCreated={(post) => { setPosts((current) => [post, ...current]); setComposing(false); }} /> : null}
          {error ? <div className="mb-4 rounded-lg border border-red-200 bg-red-50 p-4 text-sm text-red-700">{error}</div> : null}
          <div className="space-y-3">
            {posts.map((post) => <PostCard post={post} view={view} routing={routing} onVote={replacePost} key={post.id} />)}
            {!posts.length && !error ? <div className="rounded-xl border border-dashed border-border p-12 text-center text-sm text-slate-500">No posts yet. Start the conversation.</div> : null}
          </div>
        </main>

        <aside className="hidden lg:block">
          <div className="sticky top-20 space-y-4">
            <section className="rounded-xl border border-border bg-card p-5">
              <h2 className="font-bold">Welcome to Reddeaux</h2>
              <p className="mt-2 text-sm leading-6 text-slate-500">Join communities, vote on ideas, and build a better place for focused conversation.</p>
              <Button className="mt-4 w-full" size="sm" onClick={() => setComposing(true)}>Start a post</Button>
            </section>
            <section className="rounded-xl border border-border bg-card p-5">
              <h2 className="font-bold">Feed ranking</h2>
              <p className="mt-2 text-sm leading-6 text-slate-500">Hot balances score and age. Top ranks by score, New by recency, and Controversial by balanced disagreement.</p>
            </section>
          </div>
        </aside>
      </div>
    </div>
  );
}

function Header({ routing }: { routing: RoutingConfig }) {
  return <header className="sticky top-0 z-20 border-b border-border bg-card/95 backdrop-blur">
    <div className="mx-auto flex max-w-[1500px] items-center gap-3 px-4 py-3">
      <Link href="/" className="text-xl font-black">reddeaux<span className="text-primary">.</span></Link>
      <span className="hidden rounded bg-muted px-2 py-1 text-xs text-slate-500 sm:block">/{routing.communityPrefix}/</span>
      <SearchBox />
      <div className="ml-auto"><AuthLinks /></div>
    </div>
  </header>;
}

function SearchBox() {
  const [query, setQuery] = useState("");
  const [results, setResults] = useState<SearchResult[]>([]);
  const [open, setOpen] = useState(false);

  useEffect(() => {
    const controller = new AbortController();
    const timeout = window.setTimeout(() => {
      if (query.trim().length < 2) {
        setResults([]);
        return;
      }
      void api<{ results: SearchResult[] }>(`/api/v1/search?q=${encodeURIComponent(query)}`, { signal: controller.signal })
        .then((response) => { setResults(response.results); setOpen(true); })
        .catch(() => setResults([]));
    }, 300);
    return () => {
      window.clearTimeout(timeout);
      controller.abort();
    };
  }, [query]);

  return <div className="relative mx-auto hidden w-full max-w-lg sm:block">
    <Search className="absolute left-3 top-2.5 h-4 w-4 text-slate-400" />
    <input
      className="w-full rounded-full bg-muted py-2 pl-10 pr-4 text-sm outline-none focus:ring-2 focus:ring-primary"
      value={query}
      onChange={(event) => setQuery(event.target.value)}
      onFocus={() => setOpen(true)}
      placeholder="Search communities, posts, and people"
      aria-label="Global search"
    />
    {open && query.trim().length >= 2 ? <div className="absolute left-0 right-0 top-11 overflow-hidden rounded-xl border border-border bg-card shadow-xl">
      {results.length ? results.map((result) => (
        <Link className="block border-b border-border px-4 py-3 last:border-0 hover:bg-muted" href={result.url} onClick={() => setOpen(false)} key={`${result.type}-${result.id}`}>
          <span className="mr-2 text-[10px] font-bold uppercase text-primary">{result.type}</span>
          <span className="font-semibold">{result.title}</span>
          <p className="mt-1 truncate text-xs text-slate-500">{result.subtitle}</p>
        </Link>
      )) : <p className="px-4 py-6 text-center text-sm text-slate-500">No results</p>}
    </div> : null}
  </div>;
}

function PostCard({ post, view, routing, onVote }: { post: Post; view: View; routing: RoutingConfig; onVote: (post: Post) => void }) {
  const [pending, setPending] = useState(false);
  async function vote(direction: number) {
    if (pending) return;
    const nextVote = post.viewerVote === direction ? 0 : direction;
    const optimisticScore = post.score - post.viewerVote + nextVote;
    onVote({ ...post, score: optimisticScore, viewerVote: nextVote });
    setPending(true);
    try {
      onVote(await api<Post>(`/api/v1/posts/${post.id}/vote`, { method: "POST", body: JSON.stringify({ direction }) }));
    } catch {
      onVote(post);
    } finally {
      setPending(false);
    }
  }

  return <article className={`overflow-hidden rounded-xl border border-border bg-card ${view === "compact" ? "p-3" : "p-4"}`}>
    <div className="flex gap-4">
      <div className="flex w-9 shrink-0 flex-col items-center gap-1 rounded-lg bg-muted py-2">
        <button aria-label="Upvote" className={post.viewerVote === 1 ? "text-primary" : "text-slate-400"} onClick={() => void vote(1)} disabled={pending}><ArrowUp className="h-5 w-5" /></button>
        <span className="text-xs font-black">{post.score}</span>
        <button aria-label="Downvote" className={post.viewerVote === -1 ? "text-blue-600" : "text-slate-400"} onClick={() => void vote(-1)} disabled={pending}><ArrowDown className="h-5 w-5" /></button>
      </div>
      <div className="min-w-0 flex-1">
        <div className="flex flex-wrap items-center gap-2 text-xs text-slate-500">
          <Link className="font-bold text-slate-700 hover:underline" href={`/${routing.communityPrefix}/${post.communitySlug}`}>/{routing.communityPrefix}/{post.communitySlug}</Link>
          <span>posted by {post.authorDisplayName}</span>
          {post.isPinned ? <span className="font-bold text-emerald-600">Pinned</span> : null}
          {post.flairLabel ? <span className="rounded-full px-2 py-0.5 font-semibold text-white" style={{ backgroundColor: post.flairColor }}>{post.flairLabel}</span> : null}
        </div>
        <Link href={`/posts/${post.id}`} className="mt-2 block text-lg font-bold leading-6 hover:underline">{post.title}</Link>
        {view === "card" && post.postType === "text" && post.body ? <div className="prose prose-sm mt-3 max-w-none text-slate-600">
          <ReactMarkdown remarkPlugins={[remarkGfm]} rehypePlugins={[rehypeSanitize]} skipHtml>{post.body}</ReactMarkdown>
        </div> : null}
        {view === "card" && post.postType === "link" ? <a className="mt-3 block rounded-lg border border-border p-4 hover:bg-muted" href={post.linkUrl} target="_blank" rel="noreferrer">
          <div className="flex gap-3">
            {post.ogImageUrl ? <img className="h-20 w-28 rounded object-cover" src={post.ogImageUrl} alt="" /> : null}
            <div><p className="font-semibold">{post.ogTitle || post.title}</p><p className="mt-1 line-clamp-2 text-sm text-slate-500">{post.ogDescription || post.linkUrl}</p><span className="mt-2 flex items-center gap-1 text-xs text-primary"><ExternalLink className="h-3 w-3" />Open link</span></div>
          </div>
        </a> : null}
        {view === "card" && post.media.length ? <div className="mt-3 grid grid-cols-2 gap-2">{post.media.map((media) => <img className="max-h-72 w-full rounded-lg object-cover" src={media.url} alt="" key={media.id ?? media.storageKey} />)}</div> : null}
        <div className="mt-3 flex gap-4 text-xs font-semibold text-slate-500">
          <Link href={`/posts/${post.id}`} className="flex items-center gap-1 hover:text-foreground"><MessageSquare className="h-4 w-4" />{post.commentCount} comments</Link>
          {post.isLocked ? <span>Locked</span> : null}
        </div>
      </div>
    </div>
  </article>;
}

function Composer({ communities, onClose, onCreated }: { communities: Community[]; onClose: () => void; onCreated: (post: Post) => void }) {
  const [type, setType] = useState<Post["postType"]>("text");
  const [pending, setPending] = useState(false);
  const [error, setError] = useState<string | null>(null);
  async function submit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const form = new FormData(event.currentTarget);
    setPending(true);
    setError(null);
    try {
      const media: PostMedia[] = [];
      if (type === "gallery") {
        for (const file of form.getAll("files") as File[]) {
          if (!file.size) continue;
          const payload = new FormData();
          payload.set("file", file);
          const response = await fetch("/api/v1/media", { method: "POST", body: payload });
          if (!response.ok) throw new Error(`Upload failed with ${response.status}`);
          const uploaded = await response.json() as { key: string; contentType: string; url: string };
          media.push({
            storageKey: uploaded.key,
            contentType: uploaded.contentType,
            url: uploaded.url,
            position: media.length,
          });
        }
      }
      onCreated(await api<Post>("/api/v1/posts", {
        method: "POST",
        body: JSON.stringify({
          communitySlug: form.get("communitySlug"),
          postType: type,
          title: form.get("title"),
          body: form.get("body"),
          linkUrl: form.get("linkUrl"),
          media,
        }),
      }));
    } catch (requestError) {
      setError(requestError instanceof ApiError ? requestError.message : requestError instanceof Error ? requestError.message : "Post creation failed");
    } finally {
      setPending(false);
    }
  }
  return <section className="mb-4 rounded-xl border border-primary/30 bg-card p-5 shadow-lg">
    <div className="mb-4 flex gap-2">
      {(["text", "link", "gallery"] as const).map((value) => <Button key={value} type="button" size="sm" variant={type === value ? "default" : "outline"} onClick={() => setType(value)}>{value}</Button>)}
      <button className="ml-auto text-sm text-slate-500" onClick={onClose}>Close</button>
    </div>
    <form className="space-y-3" onSubmit={submit}>
      <select className="w-full rounded-lg border border-border bg-background px-3 py-2 text-sm" name="communitySlug" required defaultValue="">
        <option value="" disabled>Choose a community</option>
        {communities.map((community) => <option value={community.slug} key={community.id}>{community.name}</option>)}
      </select>
      <input className="w-full rounded-lg border border-border bg-background px-3 py-2 text-sm" name="title" placeholder="Post title" minLength={3} maxLength={300} required />
      {type === "link" ? <input className="w-full rounded-lg border border-border bg-background px-3 py-2 text-sm" type="url" name="linkUrl" placeholder="https://…" required /> : null}
      {type !== "gallery" ? <textarea className="w-full rounded-lg border border-border bg-background px-3 py-2 text-sm" name="body" placeholder="Write something…" rows={5} maxLength={40000} /> : null}
      {type === "gallery" ? <label className="block rounded-lg border border-dashed border-border p-5 text-center text-sm text-slate-500"><Image className="mx-auto mb-2 h-6 w-6" /><input className="block w-full" type="file" name="files" accept="image/jpeg,image/png,image/gif,image/webp" multiple required /></label> : null}
      {error ? <p className="rounded bg-red-50 p-3 text-sm text-red-700">{error}</p> : null}
      <Button disabled={pending}><Send className="mr-2 h-4 w-4" />{pending ? "Publishing…" : "Publish"}</Button>
    </form>
  </section>;
}
