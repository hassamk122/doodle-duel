import { useNavigate } from 'react-router-dom';
import { Button } from '../../components/Button/Button';
import { useDocumentTitle } from '../../hooks/useDocumentTitle';
import styles from './LeaderboardPage.module.css';

export function LeaderboardPage() {
  const navigate = useNavigate();
  useDocumentTitle('DoodleDuel — Leaderboard');

  return (
    <section className={styles.panel}>
      <h1 className={styles.heading}>Leaderboard</h1>
      <p className={styles.copy}>
        Full artist rankings and win streaks will be displayed here soon.
      </p>
      <Button
        label="Back to Lobby"
        variant="secondary"
        onClick={() => navigate('/')}
      />
    </section>
  );
}
