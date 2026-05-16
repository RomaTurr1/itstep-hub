import { useState } from 'react';
import { Link } from 'react-router-dom';
import { api } from '../shared/api/client';
import { useAuth } from '../shared/context/AuthContext';
import type { Post } from '../shared/types';

const REACTIONS = ['👍', '❤️', '😂', '🔥'];

interface Props {
  post: Post;
  onUpdate: () => void;
}

export function PostCard({ post, onUpdate }: Props) {
  const { user } = useAuth();
  const [comment, setComment] = useState('');
  const [editing, setEditing] = useState(false);
  const [editText, setEditText] = useState(post.content);

  const author = post.user;
  const isOwner = user?.id === post.userId;

  const reactionCounts = (post.reactions || []).reduce<Record<string, number>>(
    (acc, r) => {
      acc[r.emoji] = (acc[r.emoji] || 0) + 1;
      return acc;
    },
    {},
  );

  const handleReaction = async (emoji: string) => {
    await api.addReaction(post.id, emoji);
    onUpdate();
  };

  const handleComment = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!comment.trim()) return;
    await api.addComment(post.id, comment);
    setComment('');
    onUpdate();
  };

  const handleSave = async () => {
    await api.updatePost(post.id, editText);
    setEditing(false);
    onUpdate();
  };

  const handleDelete = async () => {
    if (confirm('Удалить пост?')) {
      await api.deletePost(post.id);
      onUpdate();
    }
  };

  return (
    <article className="card post-card">
      <header className="post-header">
        <Link to={`/profile/${post.userId}`} className="post-author">
          <span className="avatar">
            {(author?.firstName?.[0] || '?').toUpperCase()}
          </span>
          <div>
            <strong>
              {author?.firstName} {author?.lastName}
            </strong>
            <span className="muted">
              {author?.groupName} · {new Date(post.createdAt).toLocaleString('ru')}
            </span>
          </div>
        </Link>
        {isOwner && (
          <div className="post-actions">
            <button type="button" className="btn btn-ghost btn-sm" onClick={() => setEditing(!editing)}>
              Edit
            </button>
            <button type="button" className="btn btn-ghost btn-sm" onClick={handleDelete}>
              Del
            </button>
          </div>
        )}
      </header>

      {editing ? (
        <div className="edit-block">
          <textarea value={editText} onChange={(e) => setEditText(e.target.value)} rows={3} />
          <button type="button" className="btn btn-primary btn-sm" onClick={handleSave}>
            Сохранить
          </button>
        </div>
      ) : (
        <p className="post-content">{post.content}</p>
      )}

      <div className="reactions">
        {REACTIONS.map((emoji) => (
          <button
            key={emoji}
            type="button"
            className="reaction-btn"
            onClick={() => handleReaction(emoji)}
          >
            {emoji} {reactionCounts[emoji] || ''}
          </button>
        ))}
      </div>

      <div className="comments">
        {(post.comments || []).map((c) => (
          <div key={c.id} className="comment">
            <strong>{c.user?.firstName || 'User'}:</strong> {c.content}
          </div>
        ))}
        <form onSubmit={handleComment} className="comment-form">
          <input
            value={comment}
            onChange={(e) => setComment(e.target.value)}
            placeholder="Написать комментарий..."
          />
          <button type="submit" className="btn btn-primary btn-sm">
            Send
          </button>
        </form>
      </div>
    </article>
  );
}
