import type { ReactNode } from 'react';
import styles from './Badge.module.css';

export interface BadgeProps {
  children: ReactNode;
  variant?: 'neutral' | 'subtle' | 'gold' | 'cyan';
  size?: 'compact' | 'default' | 'large';
  showOnlineDot?: boolean;
  icon?: ReactNode;
  className?: string;
}

export function Badge({
  children,
  variant = 'neutral',
  size = 'default',
  showOnlineDot = false,
  icon,
  className,
}: BadgeProps) {
  const sizeClass = size !== 'default' ? styles[size] : '';
  const content = (
    <>
      {showOnlineDot ? <span className={styles.dot} aria-hidden="true" /> : null}
      {icon}
      <span>{children}</span>
    </>
  );

  if (variant === 'gold') {
    const goldClasses = [styles.goldShell, sizeClass, className]
      .filter(Boolean)
      .join(' ');
    return (
      <span className={goldClasses}>
        <span className={styles.goldFace}>
          <span className={styles.shine} aria-hidden="true" />
          <span className={styles.shineDot} aria-hidden="true" />
          <span className={styles.goldContent}>{content}</span>
        </span>
      </span>
    );
  }

  const classes = [styles.badge, styles[variant], sizeClass, className]
    .filter(Boolean)
    .join(' ');

  return <span className={classes}>{content}</span>;
}
