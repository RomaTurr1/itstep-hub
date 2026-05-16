import { useEffect, useState, type FormEvent } from 'react';
import { useParams } from 'react-router-dom';
import { PostCard } from '../components/PostCard';
import { api } from '../shared/api/client';
import { useAuth } from '../shared/context/AuthContext';
import type { Club, Post, User } from '../shared/types';

export function ProfilePage() {
  const { id } = useParams();
  const { user: me } = useAuth();
  const [profile, setProfile] = useState<User | null>(null);
  const [friends, setFriends] = useState<User[]>([]);
  const [clubs, setClubs] = useState<Club[]>([]);
  const [posts, setPosts] = useState<Post[]>([]);
  const [editing, setEditing] = useState(false);
  const [form, setForm] = useState({
    firstName: '',
    lastName: '',
    groupName: '',
    course: 1,
    direction: '',
    bio: '',
    interests: '',
  });

  const userId = Number(id);
  const isMe = me?.id === userId;

  useEffect(() => {
    api.getUser(userId).then((data) => {
      setProfile(data.user);
      setFriends(data.friends);
      setClubs(data.clubs);
      setPosts(data.posts);
      setForm({
        firstName: data.user.firstName,
        lastName: data.user.lastName,
        groupName: data.user.groupName,
        course: data.user.course,
        direction: data.user.direction,
        bio: data.user.bio,
        interests: data.user.interests,
      });
    });
  }, [userId]);

  const save = async (e: FormEvent) => {
    e.preventDefault();
    const updated = await api.updateMe(form);
    setProfile(updated);
    setEditing(false);
  };

  const addFriend = async () => {
    await api.sendFriendRequest(userId);
    alert('Заявка отправлена');
  };

  if (!profile) return <p className="muted">Загрузка профиля...</p>;

  return (
    <div className="page profile-page">
      <div className="card profile-hero">
        <span className="avatar avatar-lg">{profile.firstName[0]}</span>
        <div>
          <h1>
            {profile.firstName} {profile.lastName}
          </h1>
          <p className="muted">
            {profile.groupName} · курс {profile.course} · {profile.direction}
          </p>
          <p>{profile.bio}</p>
          <p className="tags">Интересы: {profile.interests || '—'}</p>
          {!isMe && (
            <button type="button" className="btn btn-primary" onClick={addFriend}>
              Добавить в друзья
            </button>
          )}
          {isMe && (
            <button type="button" className="btn btn-ghost" onClick={() => setEditing(!editing)}>
              Редактировать профиль
            </button>
          )}
        </div>
      </div>

      {editing && (
        <form onSubmit={save} className="card form">
          {Object.entries(form).map(([key, val]) => (
            <label key={key}>
              {key}
              <input
                value={String(val)}
                onChange={(e) =>
                  setForm((f) => ({
                    ...f,
                    [key]: key === 'course' ? Number(e.target.value) : e.target.value,
                  }))
                }
              />
            </label>
          ))}
          <button type="submit" className="btn btn-primary">
            Сохранить
          </button>
        </form>
      )}

      <section className="grid-2">
        <div className="card">
          <h2>Друзья ({friends.length})</h2>
          <ul className="list">
            {friends.map((f) => (
              <li key={f.id}>
                {f.firstName} {f.lastName}
              </li>
            ))}
          </ul>
        </div>
        <div className="card">
          <h2>Клубы</h2>
          <ul className="list">
            {clubs.map((c) => (
              <li key={c.id}>{c.name}</li>
            ))}
          </ul>
        </div>
      </section>

      <h2>Посты</h2>
      {posts.map((p) => (
        <PostCard key={p.id} post={p} onUpdate={() => api.getUser(userId).then((d) => setPosts(d.posts))} />
      ))}
    </div>
  );
}
