import { useCallback, useEffect, useState, type FormEvent } from 'react';
import { PostCard } from '../components/PostCard';
import { api } from '../shared/api/client';
import type { Post } from '../shared/types';

export function FeedPage() {
  const [posts, setPosts] = useState<Post[]>([]);
  const [content, setContent] = useState('');
  const [loading, setLoading] = useState(true);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const data = await api.posts();
      setPosts(data);
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    load();
  }, [load]);

  const onSubmit = async (e: FormEvent) => {
    e.preventDefault();
    if (!content.trim()) return;
    await api.createPost(content);
    setContent('');
    load();
  };

  return (
    <div className="page feed-page">
      <header className="page-header">
        <h1>Лента</h1>
        <p className="muted">Новости группы, клубов и колледжа</p>
      </header>

      <form onSubmit={onSubmit} className="card composer">
        <textarea
          value={content}
          onChange={(e) => setContent(e.target.value)}
          placeholder="Что нового?"
          rows={3}
        />
        <button type="submit" className="btn btn-primary">
          Опубликовать
        </button>
      </form>

      {loading ? (
        <p className="muted">Загрузка...</p>
      ) : (
        <div className="posts-list">
          {posts.map((p) => (
            <PostCard key={p.id} post={p} onUpdate={load} />
          ))}
        </div>
      )}
    </div>
  );
}
