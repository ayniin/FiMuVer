import React, { useCallback, useEffect, useState } from 'react';
import { BrowserRouter, Navigate, Route, Routes } from 'react-router-dom';
import Auth from './pages/Auth';
import Landing from './pages/Landing';
import Admin from './pages/Admin';
import CollectionPage from './pages/CollectionPage';
import ItemDetailPage from './pages/ItemDetailPage';
import Layout from './components/Layout';
import FeedbackProvider from './feedback/FeedbackProvider';
import { useFeedback } from './feedback/context';
import { getCurrentUser, logout } from './services/userapi';

/**
 * Reagiert auf das 'auth:expired'-Event aus apiClient.
 * Muss innerhalb des FeedbackProviders liegen, damit toast() verfügbar ist.
 */
function AuthExpiredListener({ onExpired }) {
  const { toast } = useFeedback();

  useEffect(() => {
    const handler = (event) => {
      const expired = event.detail?.message === 'token expired';
      toast(
        expired
          ? 'Deine Sitzung ist abgelaufen. Bitte melde dich erneut an.'
          : 'Deine Anmeldung ist ungültig. Bitte melde dich erneut an.',
        'error'
      );
      onExpired();
    };
    window.addEventListener('auth:expired', handler);
    return () => window.removeEventListener('auth:expired', handler);
  }, [toast, onExpired]);

  return null;
}

function App() {
  const [user, setUser] = useState(getCurrentUser);

  const handleLoginSuccess = () => {
    setUser(getCurrentUser());
  };

  const handleLogout = () => {
    logout();
    setUser(null);
  };

  const handleSessionExpired = useCallback(() => setUser(null), []);

  return (
    <FeedbackProvider>
      <AuthExpiredListener onExpired={handleSessionExpired} />
      <BrowserRouter>
        {!user ? (
          <Routes>
            <Route path="*" element={<Auth onLoginSuccess={handleLoginSuccess} />} />
          </Routes>
        ) : (
          <Routes>
            <Route element={<Layout user={user} onLogout={handleLogout} />}>
              <Route index element={<Landing />} />
              <Route path="collections/:collectionId" element={<CollectionPage />} />
              <Route path="collections/:collectionId/items/:itemId" element={<ItemDetailPage />} />
              <Route
                path="admin"
                element={user.is_admin ? <Admin /> : <Navigate to="/" replace />}
              />
              <Route path="*" element={<Navigate to="/" replace />} />
            </Route>
          </Routes>
        )}
      </BrowserRouter>
    </FeedbackProvider>
  );
}

export default App;
