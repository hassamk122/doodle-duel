import type { PromptSample } from '../../../api/types';
import { Badge } from '../../../components/Badge/Badge';
import { Icon } from '../../../components/Icon/Icon';
import { formatDuration } from '../../../utils/formatters';
import styles from './PromptCard.module.css';

export interface PromptCardProps {
  prompt: PromptSample;
}

export function PromptCard({ prompt }: PromptCardProps) {
  return (
    <article className={styles.card} aria-label="Sample AI Prompt Preview">
      <div className={styles.artFrame}>
        <img
          src={prompt.imageUrl}
          alt={prompt.imageAlt}
          className={styles.artwork}
        />
      </div>

      <div className={styles.footer}>
        <div className={styles.meta}>
          <h2 className={styles.title}>{prompt.title}</h2>
          <p className={styles.subtitle}>
            {prompt.packName} · {prompt.modeLabel}
          </p>
        </div>

        <Badge
          variant="neutral"
          size="large"
          icon={<Icon name="timer" size="md" tone="crimson" />}
        >
          <span className={styles.timerValue}>
            {formatDuration(prompt.durationSeconds)}
          </span>
        </Badge>
      </div>
    </article>
  );
}
