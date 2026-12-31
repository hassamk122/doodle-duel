import {
  useCallback,
  useEffect,
  useMemo,
  useRef,
  useState,
  type ReactNode,
} from 'react';
import * as authApi from '../../api/authApi';
import {
  setAccessToken,
  setOnAuthExpired,
  setOnTokenRefreshed,
} from '../../api/client';
import type {
  LoginRequest,
  RegisterRequest,
  UserProfile,
} from '../../api/types';
import {
  AuthContext,
  type AuthContextValue,
  type AuthStatus,
} from './useAuth';

const REFRESH_BUFFER_SECONDS = 30;
const MIN_REFRESH_DELAY_MS = 5_000;

export function AuthProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<UserProfile | null>(null);
  const [status, setStatus] = useState<AuthStatus>('loading');
  const refreshTimerRef = useRef<number | null>(null);

  const clearRefreshTimer = useCallback(() => {
    if (refreshTimerRef.current !== null) {
      window.clearTimeout(refreshTimerRef.current);
      refreshTimerRef.current = null;
    }
  }, []);

  const scheduleSilentRefresh = useCallback(
    (expiresInSeconds: number) => {
      clearRefreshTimer();
      const delayMs = Math.max(
        MIN_REFRESH_DELAY_MS,
        (expiresInSeconds - REFRESH_BUFFER_SECONDS) * 1000,
      );
      refreshTimerRef.current = window.setTimeout(() => {
        authApi.refreshSession().catch(() => {
          setAccessToken(null);
          setUser(null);
          setStatus('unauthenticated');
        });
      }, delayMs);
    },
    [clearRefreshTimer],
  );

  useEffect(() => {
    setOnAuthExpired(() => {
      clearRefreshTimer();
      setAccessToken(null);
      setUser(null);
      setStatus('unauthenticated');
    });

    setOnTokenRefreshed((res) => {
      scheduleSilentRefresh(res.expires_in);
    });

    return () => {
      setOnAuthExpired(null);
      setOnTokenRefreshed(null);
      clearRefreshTimer();
    };
  }, [clearRefreshTimer, scheduleSilentRefresh]);

  useEffect(() => {
    let active = true;

    async function bootstrapSession() {
      try {
        const tokenRes = await authApi.refreshSession();
        if (!active) return;
        scheduleSilentRefresh(tokenRes.expires_in);

        const profile = await authApi.getProfile();
        if (!active) return;
        setUser(profile);
        setStatus('authenticated');
      } catch {
        if (!active) return;
        setAccessToken(null);
        setUser(null);
        setStatus('unauthenticated');
      }
    }

    bootstrapSession();

    return () => {
      active = false;
    };
  }, [scheduleSilentRefresh]);

  const login = useCallback(
    async (credentials: LoginRequest): Promise<UserProfile> => {
      const tokenRes = await authApi.login(credentials);
      scheduleSilentRefresh(tokenRes.expires_in);
      const profile = await authApi.getProfile();
      setUser(profile);
      setStatus('authenticated');
      return profile;
    },
    [scheduleSilentRefresh],
  );

  const register = useCallback(
    async (payload: RegisterRequest): Promise<UserProfile> => {
      await authApi.register(payload);
      return login({ email: payload.email, password: payload.password });
    },
    [login],
  );

  const logout = useCallback(async () => {
    clearRefreshTimer();
    try {
      await authApi.logout();
    } catch {
      // Clear local session even if cookie was already missing or expired.
    } finally {
      setAccessToken(null);
      setUser(null);
      setStatus('unauthenticated');
    }
  }, [clearRefreshTimer]);

  const refreshUser = useCallback(async (): Promise<UserProfile> => {
    const profile = await authApi.getProfile();
    setUser(profile);
    setStatus('authenticated');
    return profile;
  }, []);

  const value = useMemo<AuthContextValue>(
    () => ({
      user,
      status,
      login,
      register,
      logout,
      refreshUser,
    }),
    [user, status, login, register, logout, refreshUser],
  );

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}
