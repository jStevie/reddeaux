"use client";

import { ArrowLeft, MessageSquare } from "lucide-react";
import Link from "next/link";
import { useEffect, useState } from "react";
import ReactMarkdown from "react-markdown";
import rehypeSanitize from "rehype-sanitize";
import remarkGfm from "remark-gfm";

import { AuthLinks } from "@/components/auth/auth-links";
import { api, type Post } from "@/lib/api";

export function PostDetail({ postID }: { postID: string }) {
  const [post, setPost] = useState<Post | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    void api<Post>(`/api/v1/posts/${postID}`).then(setPost).catch((requestError: unknown) => {
      setError(requestError instanceof Error ? requestError.message : "Post not found");
    });
  }, [postID]);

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
        {error ? <div className="rounded-lg border border-red-200 bg-red-50 p-5 text-red-700">{error}</div> : null}
        {!post && !error ? <p className="text-sm text-slate-500">Loading post…</p> : null}
        {post ? (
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
            {post.body ? <div className="prose mt-6 max-w-none text-slate-700">
              <ReactMarkdown remarkPlugins={[remarkGfm]} rehypePlugins={[rehypeSanitize]} skipHtml>{post.body}</ReactMarkdown>
            </div> : null}
            <div className="mt-8 border-t border-border pt-5 text-sm font-semibold text-slate-500">
              <MessageSquare className="mr-2 inline h-4 w-4" /> Comments unlock in Milestone 5.
            </div>
          </article>
        ) : null}
      </div>
    </main>
  );
}
