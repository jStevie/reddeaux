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

export type Post = {
  id: string;
  communitySlug: string;
  communityName: string;
  authorUsername: string;
  authorDisplayName: string;
  postType: "text" | "link" | "gallery";
  title: string;
  body: string;
  linkUrl?: string;
  ogTitle?: string;
  ogDescription?: string;
  ogImageUrl?: string;
  flairLabel?: string;
  flairColor?: string;
  score: number;
  upvotes: number;
  downvotes: number;
  viewerVote: number;
  commentCount: number;
  media: PostMedia[];
  isPinned: boolean;
  isLocked: boolean;
  createdAt: string;
};

export type PostMedia = {
  id?: string;
  storageKey: string;
  url: string;
  contentType: string;
  position: number;
};

export type Comment = {
  id: string;
  postId: string;
  authorUsername: string;
  authorDisplayName: string;
  parentId?: string;
  body: string;
  score: number;
  viewerVote: number;
  depth: number;
  isRemoved: boolean;
  createdAt: string;
  children: Comment[];
};

export type SearchResult = {
  type: "community" | "post" | "user";
  id: string;
  title: string;
  subtitle: string;
  url: string;
};

export type Report = {
  id: string;
  targetType: "post" | "comment";
  targetId: string;
  postId: string;
  targetExcerpt: string;
  reporterUsername: string;
  reason: string;
  details: string;
  status: "open" | "actioned" | "dismissed";
  resolution: string;
  createdAt: string;
};

export type ModAction = {
  id: string;
  moderatorUsername: string;
  action: string;
  targetType: string;
  targetId: string;
  note: string;
  createdAt: string;
};

export type Notification = {
  id: string;
  kind: string;
  title: string;
  body: string;
  link: string;
  isRead: boolean;
  createdAt: string;
};

export type Conversation = {
  peerId: string;
  peerUsername: string;
  peerDisplayName: string;
  lastMessage: string;
  lastAt: string;
  unread: number;
};

export type DirectMessage = {
  id: string;
  senderId: string;
  senderUsername: string;
  body: string;
  isRead: boolean;
  createdAt: string;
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
