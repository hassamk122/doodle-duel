import { Link } from 'react-router-dom';
import type { Artist } from '../../../api/types';
import { Icon } from '../../../components/Icon/Icon';
import { ArtistCard } from './ArtistCard';
import styles from './TopArtistsSection.module.css';

export interface TopArtistsSectionProps {
  artists: Artist[];
}

export function TopArtistsSection({ artists }: TopArtistsSectionProps) {
  return (
    <section className={styles.section} aria-label="Top Artists Online">
      <div className={styles.header}>
        <div className={styles.titleGroup}>
          <Icon name="bars" size="lg" tone="gold" />
          <h2 className={styles.heading}>Top Artists Online Right Now</h2>
        </div>

        <Link to="/leaderboard" className={styles.viewAll}>
          <span>View Full Leaderboard</span>
          <Icon name="arrowRight" size="sm" tone="cyan" />
        </Link>
      </div>

      <div className={styles.grid}>
        {artists.map((artist) => (
          <ArtistCard key={artist.id} artist={artist} />
        ))}
      </div>
    </section>
  );
}
