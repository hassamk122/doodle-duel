import type { CurrentUser } from '../../api/types';
import type { NavItem } from '../../types/common';
import { formatTrophyCount } from '../../utils/formatters';
import { Avatar } from '../Avatar/Avatar';
import { Badge } from '../Badge/Badge';
import { Icon } from '../Icon/Icon';
import { Logo } from '../Logo/Logo';
import { HeaderNav } from './HeaderNav';
import styles from './Header.module.css';

export interface HeaderProps {
  navItems: NavItem[];
  currentUser: CurrentUser;
  onLogout?: () => void;
}

export function Header({ navItems, currentUser, onLogout }: HeaderProps) {
  return (
    <header className={styles.header}>
      <div className={styles.inner}>
        <Logo to="/" />
        <HeaderNav items={navItems} />

        <div className={styles.actions}>
          <Badge
            variant="gold"
            size="default"
            icon={<Icon name="trophy" size="sm" tone="ink" />}
          >
            <span className={styles.trophyValue}>
              {formatTrophyCount(currentUser.trophies)}
            </span>
          </Badge>

          <div className={styles.profile}>
            <Avatar
              src={currentUser.avatarUrl}
              alt={`${currentUser.name} avatar`}
              size="sm"
            />
            <div className={styles.profileText}>
              <span className={styles.userName}>{currentUser.name}</span>
              <span className={styles.userTitle}>{currentUser.title}</span>
            </div>
          </div>

          {onLogout && (
            <button
              type="button"
              className={styles.logoutBtn}
              onClick={onLogout}
              aria-label="Log out"
            >
              Log Out
            </button>
          )}
        </div>
      </div>
    </header>
  );
}
