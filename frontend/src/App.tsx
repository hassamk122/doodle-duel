import { Navigate, Route, Routes } from 'react-router-dom';
import { ArenaPage } from './features/arena/ArenaPage';
import { AuthProvider } from './features/auth/AuthContext';
import { LoginPage } from './features/auth/LoginPage';
import { RequireAuth } from './features/auth/RequireAuth';
import { SignupPage } from './features/auth/SignupPage';
import { LeaderboardPage } from './features/leaderboard/LeaderboardPage';
import { LobbyPage } from './features/lobby/LobbyPage';
import { AppLayout } from './layouts/AppLayout';

export function App() {
  return (
    <AuthProvider>
      <Routes>
        <Route path="/login" element={<LoginPage />} />
        <Route path="/signup" element={<SignupPage />} />

        <Route element={<RequireAuth />}>
          <Route element={<AppLayout />}>
            <Route index element={<LobbyPage />} />
            <Route path="arena" element={<ArenaPage />} />
            <Route path="leaderboard" element={<LeaderboardPage />} />
          </Route>
        </Route>

        <Route path="*" element={<Navigate to="/" replace />} />
      </Routes>
    </AuthProvider>
  );
}
