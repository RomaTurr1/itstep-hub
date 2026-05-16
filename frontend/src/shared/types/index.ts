export type Role = 'student' | 'admin';

export interface User {
  id: number;
  email: string;
  firstName: string;
  lastName: string;
  groupName: string;
  course: number;
  direction: string;
  avatarUrl: string;
  bio: string;
  interests: string;
  role: Role;
  createdAt?: string;
}

export interface Post {
  id: number;
  userId: number;
  user?: User;
  content: string;
  imageUrl?: string;
  isHidden?: boolean;
  createdAt: string;
  comments?: Comment[];
  reactions?: Reaction[];
}

export interface Comment {
  id: number;
  postId: number;
  userId: number;
  user?: User;
  content: string;
  createdAt: string;
}

export interface Reaction {
  id: number;
  postId: number;
  userId: number;
  emoji: string;
}

export interface Friendship {
  id: number;
  requesterId: number;
  requester?: User;
  addresseeId: number;
  addressee?: User;
  status: string;
}

export interface Club {
  id: number;
  name: string;
  description: string;
  schedule: string;
  contact: string;
  imageUrl?: string;
  members?: { userId: number; user?: User }[];
}

export interface News {
  id: number;
  title: string;
  content: string;
  category: 'news' | 'announcement' | 'event' | 'deadline';
  eventDate?: string;
  createdAt: string;
}

export interface NavItem {
  id: number;
  category: string;
  title: string;
  description: string;
  link: string;
  contact: string;
  sortOrder: number;
}

export interface ChatMessage {
  id?: string;
  senderId: number;
  receiverId: number;
  content: string;
  createdAt: string;
}
