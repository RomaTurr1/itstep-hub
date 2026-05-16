import { useCallback, useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import { api } from '../shared/api/client';
import type { Friendship, User } from '../shared/types';

export function FriendsPage() {
  const [friends, setFriends] = useState<User[]>([]);
  const [requests, setRequests] = useState<Friendship[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  const load = useCallback(async () => {
    try {
      setLoading(true);
      setError('');

      const [f, r] = await Promise.all([
        api.friends(),
        api.friendRequests(),
      ]);

      setFriends(Array.isArray(f) ? f : []);
      setRequests(Array.isArray(r) ? r : []);
    } catch (err) {
      console.error(err);
      setFriends([]);
      setRequests([]);
      setError('Не удалось загрузить друзей. Проверьте backend и базу данных.');
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    load();
  }, [load]);

  if (loading) {
    return <p className="muted">Загрузка друзей...</p>;
  }

  return (
    <div className="page">
      <h1>Друзья</h1>

      {error && <p className="muted">{error}</p>}

      {requests.length > 0 && (
        <section className="card">
          <h2>Заявки</h2>

          {requests.map((r) => (
            <div key={r.id} className="request-row">
              <span>
                {r.requester?.firstName || 'Неизвестный'}{' '}
                {r.requester?.lastName || 'пользователь'}
              </span>

              <button
                type="button"
                className="btn btn-primary btn-sm"
                onClick={() => api.acceptFriend(r.id).then(load)}
              >
                Принять
              </button>

              <button
                type="button"
                className="btn btn-ghost btn-sm"
                onClick={() => api.rejectFriend(r.id).then(load)}
              >
                Отклонить
              </button>
            </div>
          ))}
        </section>
      )}

      <section className="card">
        <h2>Мои друзья ({friends.length})</h2>

        {friends.length === 0 ? (
          <p className="muted">У вас пока нет друзей.</p>
        ) : (
          <ul className="list">
            {friends.map((f) => (
              <li key={f.id} className="friend-row">
                <Link to={`/profile/${f.id}`}>
                  {f.firstName} {f.lastName} — {f.groupName || 'без группы'}
                </Link>

                <button
                  type="button"
                  className="btn btn-ghost btn-sm"
                  onClick={() => api.removeFriend(f.id).then(load)}
                >
                  Удалить
                </button>
              </li>
            ))}
          </ul>
        )}
      </section>
    </div>
  );
}