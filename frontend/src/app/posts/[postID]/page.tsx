import { PostDetail } from "@/components/feed/post-detail";

export default async function PostDetailPage({ params }: { params: Promise<{ postID: string }> }) {
  return <PostDetail postID={(await params).postID} />;
}
