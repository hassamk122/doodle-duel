import { Navigate, Outlet, useLocation } from 'react-router-dom';
import { useAuth } from './useAuth';
import styles from './AuthPage.module.css';

export function RequireAuth() {
  const { status } = useAuth();
  const location = useLocation();

  if (status === 'loading') {
    return (
      <div className={styles.loadingScreen} role="status" aria-live="polite">
        <div className={styles.loadingCard}>
          <span className={styles.spinner} aria-hidden="true" />
          <p className={styles.loadingText}>Checking artist pass...</p>
        </div>
      </div>
    );
  }

  if (status === 'unauthenticated') {
    return <Navigate to="/login" replace state={{ from: location }} />;
  }

  return <Outlet />;
}
