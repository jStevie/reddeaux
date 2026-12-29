import { DynamicRoute } from "@/components/community/dynamic-route";

export default async function DynamicPage({ params }: { params: Promise<{ path: string[] }> }) {
  return <DynamicRoute path={(await params).path} />;
}
