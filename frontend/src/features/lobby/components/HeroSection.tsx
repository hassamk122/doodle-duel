import { Badge } from '../../../components/Badge/Badge';
import { Button } from '../../../components/Button/Button';
import { Icon } from '../../../components/Icon/Icon';
import { FeatureStrip } from './FeatureStrip';
import type { FeatureHighlight } from './FeatureStrip';
import styles from './HeroSection.module.css';

const FEATURES: FeatureHighlight[] = [
  { id: 'instant', title: 'Instant 1v1', subtitle: 'Paired by rank', icon: 'bolt', iconTone: 'cyan' },
  { id: 'timer', title: '5:00 Limit', subtitle: 'Same AI prompt', icon: 'timer', iconTone: 'crimson' },
  { id: 'reward', title: '+30 Trophies', subtitle: 'AI picks winner', icon: 'trophy', iconTone: 'gold' },
];

export interface HeroSectionProps {
  onlineCount: number;
  rewardTrophies: number;
  onFindDuel: () => void;
  onWarmUp: () => void;
}

export function HeroSection({
  onlineCount,
  rewardTrophies,
  onFindDuel,
  onWarmUp,
}: HeroSectionProps) {
  return (
    <section className={styles.heroColumn} aria-label="DoodleDuel Lobby Hero">
      <Badge variant="neutral" size="default" showOnlineDot>
        <strong className={styles.onlineCount}>{onlineCount}</strong> Artists
        Online Now
      </Badge>

      <h1 className={styles.headline}>
        <span className={styles.headlineLine}>Grab Your Brush.</span>
        <span className={styles.headlineLine}>
          Win the{' '}
          <span className={styles.duelBadge}>1v1 Duel!</span>
        </span>
      </h1>

      <p className={styles.description}>
        Match with an artist online right now. Both of you get the same surprise
        prompt and 5 minutes to draw. AI judge picks the winner.
      </p>

      <div className={styles.ctaRow}>
        <Button
          label="Find 1v1 Duel"
          variant="primary"
          onClick={onFindDuel}
          icon={<Icon name="brush" size="md" tone="white" />}
        />
        <Button
          label="Warm-Up Sketch"
          variant="secondary"
          onClick={onWarmUp}
          icon={<Icon name="sketch" size="md" tone="ink" />}
        />
      </div>

      <div className={styles.featureWrap}>
        <FeatureStrip items={FEATURES} />
      </div>
    </section>
  );
}
