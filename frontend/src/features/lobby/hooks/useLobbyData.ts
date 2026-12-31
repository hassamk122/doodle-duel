import { getLobbySummary } from '../../../api/lobbyApi';
import type { LobbySummaryResponse } from '../../../api/types';

export function useLobbyData(): LobbySummaryResponse {
  return getLobbySummary();
}
