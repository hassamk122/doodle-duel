export function formatDuration(totalSeconds: number): string {
  const minutes = Math.floor(totalSeconds / 60);
  const seconds = totalSeconds % 60;
  return `${minutes}:${String(seconds).padStart(2, '0')}`;
}

export function formatTrophyCount(count: number): string {
  return count.toLocaleString('en-US');
}

export function formatWinStreak(streak: number): string {
  return `${streak}-win streak`;
}
