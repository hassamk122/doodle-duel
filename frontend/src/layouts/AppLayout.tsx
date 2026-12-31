import { Outlet, useNavigate } from 'react-router-dom';
import { Header } from '../components/Header/Header';
import { useAuth } from '../features/auth/useAuth';
import { useLobbyData } from '../features/lobby/hooks/useLobbyData';
import type { NavItem } from '../types/common';
import styles from './AppLayout.module.css';

const NAV_ITEMS: NavItem[] = [
  { label: 'Lobby', to: '/' },
  { label: '1v1 Arena', to: '/arena' },
  { label: 'Leaderboard', to: '/leaderboard' },
];

export interface AppLayoutProps {
  className?: string;
}

export function AppLayout({ className }: AppLayoutProps) {
  const { currentUser } = useLobbyData();
  const { user, logout } = useAuth();
  const navigate = useNavigate();

  const resolvedUser = user
    ? {
        ...currentUser,
        id: user.id,
        name: user.username,
      }
    : currentUser;

  async function handleLogout() {
    await logout();
    navigate('/login', { replace: true });
  }

  const rootClass = className ? `${styles.shell} ${className}` : styles.shell;

  return (
    <div className={rootClass}>
      <Header
        navItems={NAV_ITEMS}
        currentUser={resolvedUser}
        onLogout={handleLogout}
      />
      <main className={styles.main}>
        <Outlet />
      </main>
    </div>
  );
}
