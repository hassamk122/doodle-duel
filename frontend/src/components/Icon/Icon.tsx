import type { IconName } from '../../types/common';
import { renderIconPath } from './iconPaths';
import styles from './Icon.module.css';

export interface IconProps {
  name: IconName;
  size?: 'sm' | 'md' | 'lg';
  tone?: 'ink' | 'white' | 'crimson' | 'gold' | 'cyan';
  className?: string;
}

export function Icon({
  name,
  size = 'md',
  tone = 'ink',
  className,
}: IconProps) {
  const classes = [styles.icon, styles[size], styles[tone], className]
    .filter(Boolean)
    .join(' ');

  return (
    <svg
      viewBox="0 0 24 24"
      aria-hidden="true"
      focusable="false"
      className={classes}
    >
      {renderIconPath(name)}
    </svg>
  );
}
