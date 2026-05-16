import { useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import { api } from '../shared/api/client';
import type { NavItem } from '../shared/types';

const categoryTitles: Record<string, string> = {
  clubs: 'Кружки',
  contacts: 'Куда обращаться',
  schedule: 'Расписание',
  staff: 'Преподаватели',
  activities: 'Активности',
};

export function GuidePage() {
  const [items, setItems] = useState<NavItem[]>([]);

  useEffect(() => {
    api.navigation().then(setItems);
  }, []);

  const grouped = items.reduce<Record<string, NavItem[]>>((acc, item) => {
    (acc[item.category] ||= []).push(item);
    return acc;
  }, {});

  return (
    <div className="page guide-page">
      <h1>Навигация для студентов</h1>
      <p className="muted lead">
        Всё, что нужно новичку: кружки, контакты, расписание и активности — в одном месте.
      </p>

      {Object.entries(grouped).map(([cat, list]) => (
        <section key={cat} className="card">
          <h2>{categoryTitles[cat] || cat}</h2>
          <ul className="guide-list">
            {list.map((item) => (
              <li key={item.id}>
                <strong>{item.title}</strong>
                <p>{item.description}</p>
                {item.contact && <p className="muted">📧 {item.contact}</p>}
                {item.link && (
                  item.link.startsWith('http') ? (
                    <a href={item.link} target="_blank" rel="noreferrer">
                      Открыть
                    </a>
                  ) : (
                    <Link to={item.link}>Перейти →</Link>
                  )
                )}
              </li>
            ))}
          </ul>
        </section>
      ))}
    </div>
  );
}
