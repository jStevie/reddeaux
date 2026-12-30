import { NextRequest, NextResponse } from "next/server";

export const dynamic = "force-dynamic";

type RouteContext = { params: Promise<{ path: string[] }> };

export async function GET(request: NextRequest, context: RouteContext) {
  const path = (await context.params).path.map(encodeURIComponent).join("/");
  const upstream = process.env.API_INTERNAL_URL ?? "http://api:8080";
  const target = new URL(`/media/${path}`, upstream);
  target.search = request.nextUrl.search;
  const response = await fetch(target, { cache: "no-store", redirect: "manual" });
  return new NextResponse(response.body, {
    status: response.status,
    headers: response.headers,
  });
}
