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
