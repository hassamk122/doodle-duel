import { Link } from 'react-router-dom';
import { Icon } from '../Icon/Icon';
import styles from './Logo.module.css';

export interface LogoProps {
  to?: string;
}

export function Logo({ to = '/' }: LogoProps) {
  return (
    <Link to={to} className={styles.logo} aria-label="DoodleDuel Home">
      <span className={styles.mark}>
        <Icon name="palette" size="lg" tone="white" />
      </span>
      <span className={styles.wordmark}>DoodleDuel</span>
    </Link>
  );
}
