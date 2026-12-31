import { useNavigate, useSearchParams } from 'react-router-dom';
import { Button } from '../../components/Button/Button';
import { useDocumentTitle } from '../../hooks/useDocumentTitle';
import styles from './ArenaPage.module.css';

export function ArenaPage() {
  const navigate = useNavigate();
  const [searchParams] = useSearchParams();
  const isWarmUp = searchParams.get('mode') === 'warmup';

  useDocumentTitle(isWarmUp ? 'DoodleDuel — Warm-Up Sketch' : 'DoodleDuel — 1v1 Arena');

  return (
    <section className={styles.panel}>
      <h1 className={styles.heading}>
        {isWarmUp ? 'Warm-Up Sketch Mode' : '1v1 Arena'}
      </h1>
      <p className={styles.copy}>
        {isWarmUp
          ? 'Practice sketching freely before joining a ranked duel. Coming soon.'
          : 'Matchmaking and the live drawing canvas will be built here next.'}
      </p>
      <Button
        label="Back to Lobby"
        variant="secondary"
        onClick={() => navigate('/')}
      />
    </section>
  );
}
