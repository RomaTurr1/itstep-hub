const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080/api';

function getToken(): string | null {
  return localStorage.getItem('token');
}

async function request<T>(
  path: string,
  options: RequestInit = {},
): Promise<T> {
  const headers: Record<string, string> = {
    'Content-Type': 'application/json',
    ...(options.headers as Record<string, string>),
  };
  const token = getToken();
  if (token) headers.Authorization = `Bearer ${token}`;

  const res = await fetch(`${API_URL}${path}`, { ...options, headers });
  if (res.status === 204) return undefined as T;
  const data = await res.json().catch(() => ({}));
  if (!res.ok) {
    throw new Error(data.error || res.statusText || 'Request failed');
  }
  return data as T;
}

export const api = {
  register: (body: object) =>
    request<{ user: import('../types').User; token: string }>('/auth/register', {
      method: 'POST',
      body: JSON.stringify(body),
    }),
  login: (body: object) =>
    request<{ user: import('../types').User; token: string }>('/auth/login', {
      method: 'POST',
      body: JSON.stringify(body),
    }),
  me: () => request<import('../types').User>('/auth/me'),
  updateMe: (body: object) =>
    request<import('../types').User>('/users/me', {
      method: 'PUT',
      body: JSON.stringify(body),
    }),
  getUser: (id: number) =>
    request<{
      user: import('../types').User;
      friends: import('../types').User[];
      clubs: import('../types').Club[];
      posts: import('../types').Post[];
    }>(`/users/${id}`),
  posts: () => request<import('../types').Post[]>('/posts'),
  createPost: (content: string) =>
    request<import('../types').Post>('/posts', {
      method: 'POST',
      body: JSON.stringify({ content }),
    }),
  updatePost: (id: number, content: string) =>
    request<import('../types').Post>(`/posts/${id}`, {
      method: 'PUT',
      body: JSON.stringify({ content }),
    }),
  deletePost: (id: number) =>
    request<void>(`/posts/${id}`, { method: 'DELETE' }),
  addComment: (postId: number, content: string) =>
    request(`/posts/${postId}/comments`, {
      method: 'POST',
      body: JSON.stringify({ content }),
    }),
  addReaction: (postId: number, emoji: string) =>
    request(`/posts/${postId}/reactions`, {
      method: 'POST',
      body: JSON.stringify({ emoji }),
    }),
  friends: () => request<import('../types').User[]>('/friends'),
  friendRequests: () => request<import('../types').Friendship[]>('/friends/requests'),
  sendFriendRequest: (userId: number) =>
    request(`/friends/request/${userId}`, { method: 'POST' }),
  acceptFriend: (requestId: number) =>
    request(`/friends/accept/${requestId}`, { method: 'POST' }),
  rejectFriend: (requestId: number) =>
    request(`/friends/reject/${requestId}`, { method: 'POST' }),
  removeFriend: (userId: number) =>
    request<void>(`/friends/${userId}`, { method: 'DELETE' }),
  conversations: () =>
    request<{ conversations: { userId: number; user: import('../types').User }[]; mongoEnabled: boolean }>(
      '/chat/conversations',
    ),
  messages: (userId: number) =>
    request<import('../types').ChatMessage[]>(`/chat/${userId}/messages`),
  sendMessage: (userId: number, content: string) =>
    request<import('../types').ChatMessage>(`/chat/${userId}/messages`, {
      method: 'POST',
      body: JSON.stringify({ content }),
    }),
  clubs: () => request<import('../types').Club[]>('/clubs'),
  club: (id: number) => request<import('../types').Club>(`/clubs/${id}`),
  joinClub: (id: number) => request(`/clubs/${id}/join`, { method: 'POST' }),
  leaveClub: (id: number) => request<void>(`/clubs/${id}/leave`, { method: 'DELETE' }),
  news: () => request<import('../types').News[]>('/news'),
  navigation: () => request<import('../types').NavItem[]>('/navigation'),
  search: (q: string, type = 'all') =>
    request<Record<string, unknown>>(`/search?q=${encodeURIComponent(q)}&type=${type}`),
  adminUsers: () => request<import('../types').User[]>('/admin/users'),
  adminHidePost: (id: number) => request(`/admin/posts/${id}/hide`, { method: 'POST' }),
  adminCreateNews: (body: object) =>
    request('/admin/news', { method: 'POST', body: JSON.stringify(body) }),
  adminDeleteNews: (id: number) =>
    request<void>(`/admin/news/${id}`, { method: 'DELETE' }),
  adminCreateClub: (body: object) =>
    request('/admin/clubs', { method: 'POST', body: JSON.stringify(body) }),
  adminDeleteClub: (id: number) =>
    request<void>(`/admin/clubs/${id}`, { method: 'DELETE' }),
};
