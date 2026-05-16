import { useState, type FormEvent } from 'react';
import { Link } from 'react-router-dom';
import { api } from '../shared/api/client';
import type { Club, News, Post, User } from '../shared/types';

type Tab = 'all' | 'users' | 'posts' | 'clubs' | 'news';

export function SearchPage() {
  const [q, setQ] = useState('');
  const [tab, setTab] = useState<Tab>('all');
  const [result, setResult] = useState<Record<string, unknown> | null>(null);

  const search = async (e?: FormEvent) => {
    e?.preventDefault();
    if (!q.trim()) return;
    const data = await api.search(q, tab);
    setResult(data);
  };

  const users = (result?.users as User[]) || [];
  const posts = (result?.posts as Post[]) || [];
  const clubs = (result?.clubs as Club[]) || [];
  const news = (result?.news as News[]) || [];

  return (
    <div className="page">
      <h1>Поиск</h1>
      <form onSubmit={search} className="search-bar card">
        <input value={q} onChange={(e) => setQ(e.target.value)} placeholder="Имя, пост, клуб..." />
        <select value={tab} onChange={(e) => setTab(e.target.value as Tab)}>
          <option value="all">Везде</option>
          <option value="users">Люди</option>
          <option value="posts">Посты</option>
          <option value="clubs">Клубы</option>
          <option value="news">Новости</option>
        </select>
        <button type="submit" className="btn btn-primary">
          Найти
        </button>
      </form>

      {result && (
        <div className="search-results">
          {(tab === 'all' || tab === 'users') && users.length > 0 && (
            <section className="card">
              <h2>Люди</h2>
              {users.map((u) => (
                <Link key={u.id} to={`/profile/${u.id}`} className="search-item">
                  {u.firstName} {u.lastName} — {u.groupName}
                </Link>
              ))}
            </section>
          )}
          {(tab === 'all' || tab === 'posts') && posts.length > 0 && (
            <section className="card">
              <h2>Посты</h2>
              {posts.map((p) => (
                <p key={p.id} className="search-item">
                  {p.content.slice(0, 120)}...
                </p>
              ))}
            </section>
          )}
          {(tab === 'all' || tab === 'clubs') && clubs.length > 0 && (
            <section className="card">
              <h2>Клубы</h2>
              {clubs.map((c) => (
                <p key={c.id} className="search-item">
                  {c.name}
                </p>
              ))}
            </section>
          )}
          {(tab === 'all' || tab === 'news') && news.length > 0 && (
            <section className="card">
              <h2>Новости</h2>
              {news.map((n) => (
                <p key={n.id} className="search-item">
                  {n.title}
                </p>
              ))}
            </section>
          )}
        </div>
      )}
    </div>
  );
}
