import { useNavigate } from 'react-router-dom';
import { useDocumentTitle } from '../../hooks/useDocumentTitle';
import { HeroSection } from './components/HeroSection';
import { PromptCard } from './components/PromptCard';
import { TopArtistsSection } from './components/TopArtistsSection';
import { useLobbyData } from './hooks/useLobbyData';
import styles from './LobbyPage.module.css';

export function LobbyPage() {
  useDocumentTitle('DoodleDuel — Lobby');
  const navigate = useNavigate();
  const { onlineCount, samplePrompt, topArtists } = useLobbyData();

  return (
    <div className={styles.page}>
      <div className={styles.heroGrid}>
        <HeroSection
          onlineCount={onlineCount}
          rewardTrophies={samplePrompt.rewardTrophies}
          onFindDuel={() => navigate('/arena')}
          onWarmUp={() => navigate('/arena?mode=warmup')}
        />
        <PromptCard prompt={samplePrompt} />
      </div>

      <TopArtistsSection artists={topArtists} />
    </div>
  );
}
