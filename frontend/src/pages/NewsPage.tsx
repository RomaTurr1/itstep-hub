import { useEffect, useState } from 'react';
import { api } from '../shared/api/client';
import type { News } from '../shared/types';

const labels: Record<string, string> = {
  news: 'Новость',
  announcement: 'Объявление',
  event: 'Мероприятие',
  deadline: 'Дедлайн',
};

export function NewsPage() {
  const [items, setItems] = useState<News[]>([]);

  useEffect(() => {
    api.news().then(setItems);
  }, []);

  return (
    <div className="page">
      <h1>Новости колледжа</h1>
      <div className="news-list">
        {items.map((n) => (
          <article key={n.id} className={`card news-card cat-${n.category}`}>
            <span className="badge">{labels[n.category] || n.category}</span>
            <h2>{n.title}</h2>
            <p>{n.content}</p>
            <time className="muted">{new Date(n.createdAt).toLocaleDateString('ru')}</time>
          </article>
        ))}
      </div>
    </div>
  );
}
