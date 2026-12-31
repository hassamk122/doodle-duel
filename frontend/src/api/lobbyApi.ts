import avatarLeo from '../assets/avatar-leo.jpg';
import avatarMaya from '../assets/avatar-maya.jpg';
import avatarSam from '../assets/avatar-sam.jpg';
import giraffePrompt from '../assets/giraffe-prompt.jpg';
import type { LobbySummaryResponse } from './types';

export const INITIAL_LOBBY_SUMMARY: LobbySummaryResponse = {
  onlineCount: 148,
  currentUser: {
    id: 'user-leo',
    name: 'Leo_Draws',
    title: 'Sketch Star',
    trophies: 240,
    avatarUrl: avatarLeo,
  },
  samplePrompt: {
    id: 'prompt-giraffe',
    title: '“Draw a Giraffe!”',
    packName: 'Wild Animals Pack',
    modeLabel: '1v1 Duel',
    durationSeconds: 300,
    rewardTrophies: 30,
    imageUrl: giraffePrompt,
    imageAlt: 'Cartoon giraffe wearing a red beret painting at an easel outdoors',
  },
  topArtists: [
    {
      id: 'user-maya',
      rank: 1,
      name: 'Maya_Sketch',
      avatarUrl: avatarMaya,
      trophies: 480,
      isOnline: true,
      isCurrentUser: false,
      winStreak: 4,
    },
    {
      id: 'user-leo',
      rank: 2,
      name: 'Leo_Draws (You)',
      avatarUrl: avatarLeo,
      trophies: 240,
      isOnline: true,
      isCurrentUser: true,
      winStreak: 2,
    },
    {
      id: 'user-sam',
      rank: 3,
      name: 'Sam_Splash',
      avatarUrl: avatarSam,
      trophies: 195,
      isOnline: true,
      isCurrentUser: false,
      winStreak: 1,
    },
  ],
};

export function getLobbySummary(): LobbySummaryResponse {
  return INITIAL_LOBBY_SUMMARY;
}
