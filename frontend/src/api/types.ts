export interface Artist {
  id: string;
  rank: number;
  name: string;
  avatarUrl: string;
  trophies: number;
  isOnline: boolean;
  isCurrentUser: boolean;
  winStreak: number;
}

export interface CurrentUser {
  id: string;
  name: string;
  title: string;
  trophies: number;
  avatarUrl: string;
}

export interface PromptSample {
  id: string;
  title: string;
  packName: string;
  modeLabel: string;
  durationSeconds: number;
  rewardTrophies: number;
  imageUrl: string;
  imageAlt: string;
}

export interface LobbySummaryResponse {
  onlineCount: number;
  currentUser: CurrentUser;
  samplePrompt: PromptSample;
  topArtists: Artist[];
}

export interface ApiResponse<T = unknown> {
  message: string;
  data?: T;
}

export interface LoginRequest {
  email: string;
  password: string;
}

export interface RegisterRequest {
  username: string;
  email: string;
  password: string;
}

export interface LoginResponse {
  access_token: string;
  expires_in: number;
}

export interface RegisterResponse {
  username: string;
  email: string;
}

export interface UserProfile {
  id: string;
  email: string;
  username: string;
}
