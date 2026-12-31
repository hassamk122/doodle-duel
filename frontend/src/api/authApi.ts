import { apiRequest, refreshAccessToken, setAccessToken } from './client';
import type {
  LoginRequest,
  LoginResponse,
  RegisterRequest,
  RegisterResponse,
  UserProfile,
} from './types';

export async function login(credentials: LoginRequest): Promise<LoginResponse> {
  const data = await apiRequest<LoginResponse>('/auth/login', {
    method: 'POST',
    body: credentials,
    auth: false,
  });
  setAccessToken(data.access_token);
  return data;
}

export async function register(
  payload: RegisterRequest,
): Promise<RegisterResponse> {
  return apiRequest<RegisterResponse>('/auth/register', {
    method: 'POST',
    body: payload,
    auth: false,
  });
}

export async function refreshSession(): Promise<LoginResponse> {
  return refreshAccessToken();
}

export async function logout(): Promise<void> {
  try {
    await apiRequest<void>('/auth/logout', {
      method: 'POST',
      auth: false,
    });
  } finally {
    setAccessToken(null);
  }
}

export async function getProfile(signal?: AbortSignal): Promise<UserProfile> {
  return apiRequest<UserProfile>('/profile', {
    method: 'GET',
    auth: true,
    signal,
  });
}
