import { Icon } from '../../../components/Icon/Icon';
import type { IconName } from '../../../types/common';
import styles from './FeatureStrip.module.css';

export interface FeatureHighlight {
  id: string;
  title: string;
  subtitle: string;
  icon: IconName;
  iconTone: 'cyan' | 'crimson' | 'gold';
}

export interface FeatureStripProps {
  items: FeatureHighlight[];
}

export function FeatureStrip({ items }: FeatureStripProps) {
  return (
    <div className={styles.strip}>
      {items.map((item) => (
        <div
          key={item.id}
          className={`${styles.card} ${styles[item.iconTone]}`}
        >
          <div className={styles.face}>
            <span className={styles.iconBox}>
              <span className={styles.iconFace}>
                <span className={styles.shine} aria-hidden="true" />
                <span className={styles.shineDot} aria-hidden="true" />
                <Icon name={item.icon} size="lg" className={styles.icon} />
              </span>
            </span>
            <div className={styles.textGroup}>
              <span className={styles.title}>{item.title}</span>
              <span className={styles.subtitle}>{item.subtitle}</span>
            </div>
          </div>
        </div>
      ))}
    </div>
  );
}
