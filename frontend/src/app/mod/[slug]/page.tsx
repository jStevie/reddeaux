import { ModQueue } from "@/components/moderation/mod-queue";

export default async function ModPage({ params }: { params: Promise<{ slug: string }> }) {
  return <ModQueue slug={(await params).slug} />;
}
