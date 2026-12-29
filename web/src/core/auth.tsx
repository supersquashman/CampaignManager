import { createContext, type ComponentChildren } from 'preact';
import { useContext, useEffect, useState } from 'preact/hooks';
import { ApiError, http } from './http';

export interface CurrentUser {
  id: number;
  discord_id: string;
  handle: string;
  display_name: string;
  is_admin: boolean;
}

interface AuthState {
  currentUser: CurrentUser | null;
  loading: boolean;
  signOut: () => Promise<void>;
}

const AuthContext = createContext<AuthState>({ currentUser: null, loading: true, signOut: async () => {} });

export const useAuth = () => useContext(AuthContext);

export function AuthProvider({ children }: { children: ComponentChildren }) {
  const [currentUser, setCurrentUser] = useState<CurrentUser | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    http
      .get<CurrentUser>('/me')
      .then(setCurrentUser)
      .catch((failure) => {
        // 401 just means "not signed in"; anything else is worth seeing.
        if (!(failure instanceof ApiError && failure.status === 401)) console.error(failure);
      })
      .finally(() => setLoading(false));
  }, []);

  async function signOut() {
    await http.post('/logout', {});
    setCurrentUser(null);
  }

  return <AuthContext.Provider value={{ currentUser, loading, signOut }}>{children}</AuthContext.Provider>;
}
