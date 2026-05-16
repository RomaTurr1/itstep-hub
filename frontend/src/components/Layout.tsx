import { Link, NavLink, Outlet } from 'react-router-dom';
import { useAuth } from '../shared/context/AuthContext';

const links = [
  { to: '/', label: 'Лента' },
  { to: '/clubs', label: 'Клубы' },
  { to: '/news', label: 'Новости' },
  { to: '/guide', label: 'Навигация' },
  { to: '/friends', label: 'Друзья' },
  { to: '/chat', label: 'Чат' },
  { to: '/search', label: 'Поиск' },
];

export function Layout() {
  const { user, logout } = useAuth();

  return (
    <div className="app">
      <header className="header">
        <Link to="/" className="logo">
          <span className="logo-mark">IT</span>
          STEP Hub
        </Link>
        <nav className="nav">
          {links.map((l) => (
            <NavLink key={l.to} to={l.to} end={l.to === '/'}>
              {l.label}
            </NavLink>
          ))}
          {user?.role === 'admin' && (
            <NavLink to="/admin">Админ</NavLink>
          )}
        </nav>
        <div className="header-actions">
          <Link to={`/profile/${user?.id}`} className="user-chip">
            {user?.firstName} {user?.lastName}
          </Link>
          <button type="button" className="btn btn-ghost" onClick={logout}>
            Выйти
          </button>
        </div>
      </header>
      <main className="main">
        <Outlet />
      </main>
    </div>
  );
}
