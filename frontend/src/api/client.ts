import type { ApiResponse, LoginResponse } from './types';

export interface ApiRequestOptions {
  method?: 'GET' | 'POST' | 'PUT' | 'DELETE';
  body?: unknown;
  signal?: AbortSignal;
  /** Attach Bearer token if present and auto-refresh on 401. Defaults to true. */
  auth?: boolean;
}

export class ApiError extends Error {
  status: number;
  fieldErrors?: Record<string, string>;

  constructor(
    status: number,
    message: string,
    fieldErrors?: Record<string, string>,
  ) {
    super(message);
    this.name = 'ApiError';
    this.status = status;
    this.fieldErrors = fieldErrors;
  }
}

let accessToken: string | null = null;
let refreshPromise: Promise<LoginResponse> | null = null;
let authExpiredListener: (() => void) | null = null;
let tokenRefreshedListener: ((res: LoginResponse) => void) | null = null;

export function getAccessToken(): string | null {
  return accessToken;
}

export function setAccessToken(token: string | null): void {
  accessToken = token;
}

export function setOnAuthExpired(listener: (() => void) | null): void {
  authExpiredListener = listener;
}

export function setOnTokenRefreshed(
  listener: ((res: LoginResponse) => void) | null,
): void {
  tokenRefreshedListener = listener;
}

async function parseResponseBody<T>(response: Response): Promise<ApiResponse<T> | null> {
  const contentType = response.headers.get('content-type') ?? '';
  if (!contentType.includes('application/json')) {
    return null;
  }
  try {
    return (await response.json()) as ApiResponse<T>;
  } catch {
    return null;
  }
}

function extractFieldErrors(data: unknown): Record<string, string> | undefined {
  if (!data || typeof data !== 'object' || Array.isArray(data)) {
    return undefined;
  }
  const entries = Object.entries(data as Record<string, unknown>);
  if (entries.length === 0) {
    return undefined;
  }
  const fieldErrors: Record<string, string> = {};
  for (const [key, value] of entries) {
    if (typeof value === 'string') {
      fieldErrors[key.toLowerCase()] = value;
    }
  }
  return Object.keys(fieldErrors).length > 0 ? fieldErrors : undefined;
}

/**
 * Calls POST /auth/refresh using the HttpOnly refresh_token cookie.
 * Concurrent calls share a single in-flight request to prevent token-reuse revocation.
 */
export async function refreshAccessToken(): Promise<LoginResponse> {
  if (refreshPromise) {
    return refreshPromise;
  }

  refreshPromise = (async () => {
    const response = await fetch('/auth/refresh', {
      method: 'POST',
      credentials: 'include',
      headers: { 'Content-Type': 'application/json' },
    });

    const payload = await parseResponseBody<LoginResponse>(response);

    if (!response.ok || !payload?.data?.access_token) {
      setAccessToken(null);
      throw new ApiError(
        response.status,
        payload?.message ?? 'Session expired. Please log in again.',
      );
    }

    setAccessToken(payload.data.access_token);
    tokenRefreshedListener?.(payload.data);
    return payload.data;
  })();

  try {
    return await refreshPromise;
  } finally {
    refreshPromise = null;
  }
}

export async function apiRequest<T>(
  path: string,
  options: ApiRequestOptions = {},
  isRetry = false,
): Promise<T> {
  const useAuth = options.auth ?? true;
  const headers: Record<string, string> = {
    'Content-Type': 'application/json',
  };

  if (useAuth && accessToken) {
    headers.Authorization = `Bearer ${accessToken}`;
  }

  const response = await fetch(path, {
    method: options.method ?? 'GET',
    credentials: 'include',
    headers,
    body: options.body !== undefined ? JSON.stringify(options.body) : undefined,
    signal: options.signal,
  });

  if (response.status === 401 && useAuth && !isRetry) {
    try {
      await refreshAccessToken();
      return apiRequest<T>(path, options, true);
    } catch (refreshError) {
      authExpiredListener?.();
      throw refreshError;
    }
  }

  const payload = await parseResponseBody<T>(response);

  if (!response.ok) {
    throw new ApiError(
      response.status,
      payload?.message ?? `Request failed with status ${response.status}`,
      extractFieldErrors(payload?.data),
    );
  }

  return (payload?.data ?? payload) as T;
}
