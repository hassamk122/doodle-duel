import styles from './Avatar.module.css';

export interface AvatarProps {
  src: string;
  alt: string;
  size?: 'sm' | 'lg';
  rank?: number;
}

export function Avatar({ src, alt, size = 'lg', rank }: AvatarProps) {
  return (
    <div className={`${styles.wrapper} ${styles[size]}`}>
      <img className={styles.image} src={src} alt={alt} />
      {rank !== undefined ? (
        <span className={styles.rankBadge} aria-label={`Rank ${rank}`}>
          {rank}
        </span>
      ) : null}
    </div>
  );
}
