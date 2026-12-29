"use client";

import { ArrowDown, ArrowLeft, ArrowUp, ChevronDown, ChevronRight, Flag, Lock, MessageSquare, Reply, Send, Trash2 } from "lucide-react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useCallback, useEffect, useState } from "react";
import ReactMarkdown from "react-markdown";
import rehypeSanitize from "rehype-sanitize";
import remarkGfm from "remark-gfm";

import { AuthLinks } from "@/components/auth/auth-links";
import { Button } from "@/components/ui/button";
import { api, type Comment, type Community, type Post, type User } from "@/lib/api";

export function PostDetail({ postID }: { postID: string }) {
  const [post, setPost] = useState<Post | null>(null);
  const [comments, setComments] = useState<Comment[]>([]);
  const [error, setError] = useState<string | null>(null);
  const [body, setBody] = useState("");
  const [pending, setPending] = useState(false);
  const [canModerate, setCanModerate] = useState(false);
  const router = useRouter();

  const load = useCallback(async () => {
    try {
      const [loadedPost, loadedComments] = await Promise.all([
        api<Post>(`/api/v1/posts/${postID}`),
        api<{ comments: Comment[] }>(`/api/v1/posts/${postID}/comments`),
      ]);
      setPost(loadedPost);
      setComments(loadedComments.comments);
      const [community, me] = await Promise.all([
        api<Community>(`/api/v1/communities/${loadedPost.communitySlug}`).catch(() => null),
        api<{ user: User }>("/api/v1/auth/me").catch(() => null),
      ]);
      setCanModerate(community?.role === "moderator" || Boolean(me?.user.roles.includes("platform_admin")));
      setError(null);
    } catch (requestError) {
      setError(requestError instanceof Error ? requestError.message : "Post not found");
    }
  }, [postID]);

  useEffect(() => {
    void load();
  }, [load]);

  async function create(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setPending(true);
    try {
      await api(`/api/v1/posts/${postID}/comments`, {
        method: "POST",
        body: JSON.stringify({ body }),
      });
      setBody("");
      await load();
    } catch (requestError) {
      setError(requestError instanceof Error ? requestError.message : "Comment failed");
    } finally {
      setPending(false);
    }
  }

  async function moderatePost(action: "remove" | "lock" | "unlock") {
    try {
      await api(`/api/v1/moderation/posts/${postID}/${action}`, { method: "POST", body: JSON.stringify({}) });
      if (action === "remove") {
        router.push("/");
        return;
      }
      await load();
    } catch (requestError) {
      setError(requestError instanceof Error ? requestError.message : "Moderation action failed");
    }
  }

  function replaceComment(updated: Comment) {
    setComments((current) => replaceNode(current, updated));
  }

  return (
    <main className="min-h-screen bg-background">
      <header className="border-b border-border bg-card">
        <div className="mx-auto flex max-w-4xl items-center gap-4 px-6 py-4">
          <Link href="/"><ArrowLeft className="h-5 w-5" /></Link>
          <span className="text-lg font-black">reddeaux<span className="text-primary">.</span></span>
          <div className="ml-auto"><AuthLinks /></div>
        </div>
      </header>
      <div className="mx-auto max-w-4xl px-6 py-8">
        {error ? <div className="mb-4 rounded-lg border border-red-200 bg-red-50 p-5 text-red-700">{error}</div> : null}
        {!post && !error ? <p className="text-sm text-slate-500">Loading post…</p> : null}
        {post ? (
          <>
            <article className="rounded-xl border border-border bg-card p-7">
              <p className="text-sm text-slate-500">{post.communityName} · posted by {post.authorDisplayName}</p>
              <h1 className="mt-3 text-3xl font-black tracking-tight">{post.title}</h1>
              {post.postType === "link" ? (
                <a className="mt-5 block rounded-lg border border-border p-4 hover:bg-muted" href={post.linkUrl} target="_blank" rel="noreferrer">
                  {post.ogImageUrl ? <img className="mb-4 max-h-96 w-full rounded-lg object-cover" src={post.ogImageUrl} alt="" /> : null}
                  <p className="font-bold">{post.ogTitle || post.linkUrl}</p>
                  <p className="mt-2 text-sm text-slate-500">{post.ogDescription}</p>
                </a>
              ) : null}
              {post.media.length ? <div className="mt-5 grid gap-3 sm:grid-cols-2">{post.media.map((media) => (
                <img className="w-full rounded-lg object-cover" src={media.url} alt="" key={media.id ?? media.storageKey} />
              ))}</div> : null}
              {post.body ? <Markdown body={post.body} /> : null}
              <div className="mt-6 flex flex-wrap items-center gap-3 border-t border-border pt-4 text-sm text-slate-500">
                <ReportButton path={`/api/v1/posts/${postID}/report`} />
                {canModerate ? <>
                  <button className="flex items-center gap-1 hover:text-foreground" onClick={() => void moderatePost(post.isLocked ? "unlock" : "lock")}><Lock className="h-4 w-4" />{post.isLocked ? "Unlock" : "Lock"}</button>
                  <button className="flex items-center gap-1 hover:text-red-600" onClick={() => void moderatePost("remove")}><Trash2 className="h-4 w-4" />Remove</button>
                  <Link className="ml-auto hover:underline" href={`/mod/${post.communitySlug}`}>Mod queue</Link>
                </> : null}
              </div>
            </article>

            <section className="mt-5 rounded-xl border border-border bg-card p-5">
              <form onSubmit={create}>
                <textarea className="w-full rounded-lg border border-border bg-background px-3 py-3 text-sm outline-none focus:ring-2 focus:ring-primary" rows={4} placeholder="Join the conversation" value={body} onChange={(event) => setBody(event.target.value)} maxLength={10000} required />
                <Button className="mt-3" size="sm" disabled={pending}><Send className="mr-2 h-4 w-4" />{pending ? "Posting…" : "Comment"}</Button>
              </form>
            </section>

            <section className="mt-6">
              <h2 className="mb-3 flex items-center gap-2 text-lg font-bold"><MessageSquare className="h-5 w-5" />{post.commentCount} comments</h2>
              <div className="space-y-3">
                {comments.map((comment) => <CommentNode comment={comment} postID={postID} canModerate={canModerate} onChanged={replaceComment} onAdded={() => void load()} key={comment.id} />)}
                {!comments.length ? <p className="rounded-xl border border-dashed border-border p-8 text-center text-sm text-slate-500">No comments yet.</p> : null}
              </div>
            </section>
          </>
        ) : null}
      </div>
    </main>
  );
}

function CommentNode({ comment, postID, canModerate, onChanged, onAdded }: { comment: Comment; postID: string; canModerate: boolean; onChanged: (comment: Comment) => void; onAdded: () => void }) {
  const [collapsed, setCollapsed] = useState(false);
  const [replying, setReplying] = useState(false);
  const [reply, setReply] = useState("");

  async function vote(direction: number) {
    const nextVote = comment.viewerVote === direction ? 0 : direction;
    onChanged({ ...comment, viewerVote: nextVote, score: comment.score - comment.viewerVote + nextVote });
    try {
      onChanged(await api<Comment>(`/api/v1/comments/${comment.id}/vote`, {
        method: "POST",
        body: JSON.stringify({ direction }),
      }));
    } catch {
      onChanged(comment);
    }
  }

  async function removeComment() {
    try {
      await api(`/api/v1/moderation/comments/${comment.id}/remove`, { method: "POST", body: JSON.stringify({}) });
      onAdded();
    } catch {
      return;
    }
  }

  async function submitReply(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    try {
      await api(`/api/v1/posts/${postID}/comments`, {
        method: "POST",
        body: JSON.stringify({ parentId: comment.id, body: reply }),
      });
      setReply("");
      setReplying(false);
      onAdded();
    } catch {
      return;
    }
  }

  return (
    <article className="rounded-r-xl border-l-2 border-border bg-card p-4">
      <div className="flex items-center gap-2 text-xs text-slate-500">
        <button aria-label={collapsed ? "Expand comment" : "Collapse comment"} onClick={() => setCollapsed((value) => !value)}>
          {collapsed ? <ChevronRight className="h-4 w-4" /> : <ChevronDown className="h-4 w-4" />}
        </button>
        <span className="font-bold text-slate-700">{comment.authorDisplayName}</span>
        <span>@{comment.authorUsername}</span>
      </div>
      {!collapsed ? <>
        <Markdown body={comment.body} compact />
        <div className="mt-3 flex items-center gap-3 text-xs text-slate-500">
          <button className={comment.viewerVote === 1 ? "text-primary" : ""} onClick={() => void vote(1)}><ArrowUp className="h-4 w-4" /></button>
          <span className="font-bold">{comment.score}</span>
          <button className={comment.viewerVote === -1 ? "text-blue-600" : ""} onClick={() => void vote(-1)}><ArrowDown className="h-4 w-4" /></button>
          <button className="flex items-center gap-1" onClick={() => setReplying((value) => !value)}><Reply className="h-3.5 w-3.5" />Reply</button>
          <ReportButton path={`/api/v1/comments/${comment.id}/report`} />
          {canModerate && !comment.isRemoved ? <button className="flex items-center gap-1 hover:text-red-600" onClick={() => void removeComment()}><Trash2 className="h-3.5 w-3.5" />Remove</button> : null}
        </div>
        {replying ? <form className="mt-3" onSubmit={submitReply}>
          <textarea className="w-full rounded-lg border border-border bg-background p-3 text-sm" rows={3} value={reply} onChange={(event) => setReply(event.target.value)} maxLength={10000} required />
          <Button className="mt-2" size="sm">Reply</Button>
        </form> : null}
        {comment.children.length ? <div className="mt-4 space-y-3 pl-3 sm:pl-6">
          {comment.children.map((child) => <CommentNode comment={child} postID={postID} canModerate={canModerate} onChanged={onChanged} onAdded={onAdded} key={child.id} />)}
        </div> : null}
      </> : null}
    </article>
  );
}

function ReportButton({ path }: { path: string }) {
  const [open, setOpen] = useState(false);
  const [reason, setReason] = useState("");
  const [status, setStatus] = useState<string | null>(null);

  async function submit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    try {
      await api(path, { method: "POST", body: JSON.stringify({ reason, details: "" }) });
      setStatus("Reported");
      setOpen(false);
    } catch (requestError) {
      setStatus(requestError instanceof Error ? requestError.message : "Report failed");
    }
  }

  if (status === "Reported") {
    return <span className="text-xs text-slate-500">Reported</span>;
  }
  return <span className="inline-flex items-center gap-2">
    <button className="flex items-center gap-1 hover:text-foreground" onClick={() => setOpen((value) => !value)}><Flag className="h-3.5 w-3.5" />Report</button>
    {open ? <form className="flex items-center gap-2" onSubmit={submit}>
      <input className="rounded-md border border-border bg-background px-2 py-1 text-xs" placeholder="Reason" value={reason} onChange={(event) => setReason(event.target.value)} maxLength={100} required />
      <Button size="sm" variant="outline">Send</Button>
    </form> : null}
    {status ? <span className="text-xs text-red-600">{status}</span> : null}
  </span>;
}

function Markdown({ body, compact = false }: { body: string; compact?: boolean }) {
  return <div className={`prose max-w-none text-slate-700 ${compact ? "prose-sm mt-3" : "mt-6"}`}>
    <ReactMarkdown remarkPlugins={[remarkGfm]} rehypePlugins={[rehypeSanitize]} skipHtml>{body}</ReactMarkdown>
  </div>;
}

function replaceNode(nodes: Comment[], updated: Comment): Comment[] {
  return nodes.map((node) => node.id === updated.id
    ? { ...updated, children: updated.children?.length ? updated.children : node.children }
    : { ...node, children: replaceNode(node.children, updated) });
}

