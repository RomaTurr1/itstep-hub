import { useEffect, useState } from 'react';
import { api } from '../shared/api/client';
import { useAuth } from '../shared/context/AuthContext';
import type { Club } from '../shared/types';

export function ClubsPage() {
  const { user } = useAuth();
  const [clubs, setClubs] = useState<Club[]>([]);

  const load = () => api.clubs().then(setClubs);

  useEffect(() => {
    load();
  }, []);

  const isMember = (club: Club) =>
    club.members?.some((m) => m.userId === user?.id);

  const toggle = async (club: Club) => {
    if (isMember(club)) await api.leaveClub(club.id);
    else await api.joinClub(club.id);
    load();
  };

  return (
    <div className="page">
      <h1>Клубы и кружки</h1>
      <p className="muted">Найди своё сообщество в ITSTEP</p>
      <div className="clubs-grid">
        {clubs.map((c) => (
          <article key={c.id} className="card club-card">
            <h2>{c.name}</h2>
            <p>{c.description}</p>
            <p className="muted">📅 {c.schedule}</p>
            <p className="muted">✉️ {c.contact}</p>
            <p>Участников: {c.members?.length || 0}</p>
            <button type="button" className="btn btn-primary" onClick={() => toggle(c)}>
              {isMember(c) ? 'Выйти' : 'Вступить'}
            </button>
          </article>
        ))}
      </div>
    </div>
  );
}
