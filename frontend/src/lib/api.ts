export type User = {
  id: string;
  email: string;
  username: string;
  displayName: string;
  roles: string[];
  createdAt: string;
  updatedAt: string;
};

export type AuthMethods = {
  local: boolean;
  registration: boolean;
  oidc: boolean;
  oidcProvider?: string;
  github: boolean;
  ecosystem: boolean;
};

export type Setting = {
  key: string;
  value: string;
  secret: boolean;
  updatedAt: string;
};

export type RoutingConfig = {
  communityPrefix: string;
  userPrefix: string;
};

export type Community = {
  id: string;
  slug: string;
  name: string;
  description: string;
  visibility: "public" | "private";
  memberCount: number;
  joined: boolean;
  role?: string;
  createdAt: string;
  updatedAt: string;
};

export type CommunityRule = {
  id: string;
  position: number;
  title: string;
  description: string;
};

export type Flair = {
  id: string;
  kind: "user" | "post";
  label: string;
  color: string;
  position: number;
};

export class ApiError extends Error {
  constructor(message: string, public readonly status: number) {
    super(message);
    this.name = "ApiError";
  }
}

export async function api<T>(path: string, init?: RequestInit): Promise<T> {
  const response = await fetch(path, {
    ...init,
    headers: {
      "Content-Type": "application/json",
      ...init?.headers,
    },
  });
  if (!response.ok) {
    const body = (await response.json().catch(() => null)) as { error?: string } | null;
    throw new ApiError(body?.error ?? `Request failed with ${response.status}`, response.status);
  }
  if (response.status === 204) {
    return undefined as T;
  }
  return (await response.json()) as T;
}
