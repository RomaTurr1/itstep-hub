import { useEffect, useState, type FormEvent } from 'react';
import { api } from '../shared/api/client';
import type { Post, User } from '../shared/types';

export function AdminPage() {
  const [users, setUsers] = useState<User[]>([]);
  const [posts, setPosts] = useState<Post[]>([]);
  const [newsTitle, setNewsTitle] = useState('');
  const [newsContent, setNewsContent] = useState('');
  const [clubName, setClubName] = useState('');

  const load = async () => {
    const [u, p] = await Promise.all([api.adminUsers(), api.posts()]);
    setUsers(u);
    setPosts(p);
  };

  useEffect(() => {
    load();
  }, []);

  const createNews = async (e: FormEvent) => {
    e.preventDefault();
    await api.adminCreateNews({ title: newsTitle, content: newsContent, category: 'news' });
    setNewsTitle('');
    setNewsContent('');
    alert('Новость создана');
  };

  const createClub = async (e: FormEvent) => {
    e.preventDefault();
    await api.adminCreateClub({
      name: clubName,
      description: 'Новый клуб',
      schedule: 'TBD',
      contact: 'admin@itstep.local',
    });
    setClubName('');
    alert('Клуб создан');
  };

  return (
    <div className="page admin-page">
      <h1>Админ-панель</h1>

      <section className="card">
        <h2>Новая новость</h2>
        <form onSubmit={createNews} className="form">
          <input value={newsTitle} onChange={(e) => setNewsTitle(e.target.value)} placeholder="Заголовок" required />
          <textarea value={newsContent} onChange={(e) => setNewsContent(e.target.value)} placeholder="Текст" required />
          <button type="submit" className="btn btn-primary">
            Опубликовать
          </button>
        </form>
      </section>

      <section className="card">
        <h2>Новый клуб</h2>
        <form onSubmit={createClub} className="form inline">
          <input value={clubName} onChange={(e) => setClubName(e.target.value)} placeholder="Название" required />
          <button type="submit" className="btn btn-primary">
            Создать
          </button>
        </form>
      </section>

      <section className="card">
        <h2>Модерация постов</h2>
        {posts.map((p) => (
          <div key={p.id} className="admin-row">
            <span>{p.content.slice(0, 80)}...</span>
            {p.isHidden ? (
              <span className="badge">Скрыт</span>
            ) : (
              <button type="button" className="btn btn-ghost btn-sm" onClick={() => api.adminHidePost(p.id).then(load)}>
                Скрыть
              </button>
            )}
          </div>
        ))}
      </section>

      <section className="card">
        <h2>Пользователи</h2>
        <table className="table">
          <thead>
            <tr>
              <th>ID</th>
              <th>Имя</th>
              <th>Email</th>
              <th>Роль</th>
            </tr>
          </thead>
          <tbody>
            {users.map((u) => (
              <tr key={u.id}>
                <td>{u.id}</td>
                <td>
                  {u.firstName} {u.lastName}
                </td>
                <td>{u.email}</td>
                <td>{u.role}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </section>
    </div>
  );
}
