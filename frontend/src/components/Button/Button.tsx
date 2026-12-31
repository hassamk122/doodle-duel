import type { ReactNode } from 'react';
import styles from './Button.module.css';

export interface ButtonProps {
  label: string;
  onClick?: () => void;
  variant?: 'primary' | 'secondary';
  type?: 'button' | 'submit';
  icon?: ReactNode;
  className?: string;
  disabled?: boolean;
}

export function Button({
  label,
  onClick,
  variant = 'primary',
  type = 'button',
  icon,
  className,
  disabled = false,
}: ButtonProps) {
  const classes = [styles.button, styles[variant], className]
    .filter(Boolean)
    .join(' ');

  return (
    <button type={type} className={classes} onClick={onClick} disabled={disabled}>
      <span className={styles.face}>
        <span className={styles.shine} aria-hidden="true" />
        <span className={styles.shineDot} aria-hidden="true" />
        <span className={styles.content}>
          {icon}
          <span>{label}</span>
        </span>
      </span>
    </button>
  );
}
