import { NavLink } from 'react-router-dom';
import type { NavItem } from '../../types/common';
import styles from './HeaderNav.module.css';

export interface HeaderNavProps {
  items: NavItem[];
}

export function HeaderNav({ items }: HeaderNavProps) {
  return (
    <nav className={styles.nav} aria-label="Main navigation">
      {items.map((item) => (
        <NavLink
          key={item.to}
          to={item.to}
          end={item.to === '/'}
          className={({ isActive }) =>
            isActive ? `${styles.link} ${styles.active}` : styles.link
          }
        >
          <span className={styles.face}>
            <span className={styles.shine} aria-hidden="true" />
            <span className={styles.shineDot} aria-hidden="true" />
            <span className={styles.label}>{item.label}</span>
          </span>
        </NavLink>
      ))}
    </nav>
  );
}
