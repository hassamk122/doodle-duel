import type { Artist } from '../../../api/types';
import { Avatar } from '../../../components/Avatar/Avatar';
import { Badge } from '../../../components/Badge/Badge';
import { Icon } from '../../../components/Icon/Icon';
import {
  formatTrophyCount,
  formatWinStreak,
} from '../../../utils/formatters';
import styles from './ArtistCard.module.css';

export interface ArtistCardProps {
  artist: Artist;
}

export function ArtistCard({ artist }: ArtistCardProps) {
  return (
    <article className={styles.card}>
      <div className={styles.left}>
        <Avatar
          src={artist.avatarUrl}
          alt={`${artist.name} avatar`}
          size="lg"
          rank={artist.rank}
        />
        <div className={styles.info}>
          <div className={styles.nameRow}>
            <span className={styles.name}>{artist.name}</span>
            {artist.isOnline ? (
              <span className={styles.onlineDot} aria-label="Online" />
            ) : null}
          </div>
          <span className={styles.activity}>
            {formatWinStreak(artist.winStreak)}
          </span>
        </div>
      </div>

      <Badge
        variant="gold"
        icon={<Icon name="trophy" size="sm" tone="ink" />}
        className={styles.scoreBadge}
      >
        <span
          className={styles.scoreValue}
          aria-label={`${artist.trophies} trophies`}
        >
          {formatTrophyCount(artist.trophies)}
        </span>
      </Badge>
    </article>
  );
}
