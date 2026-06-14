import {
  createContext,
  useCallback,
  useEffect,
  useMemo,
  useState,
  type ReactNode,
} from 'react';
import { api } from '../api/client';
import type {
  LoginRequest,
  LoginResponse,
  RegisterRequest,
  UpdateProfileRequest,
  User,
} from '../types';

type AuthState = {
  user: User | null;
  token: string | null;
  isAuthenticated: boolean;
  loading: boolean;
};

type AuthContextValue = AuthState & {
  login: (req: LoginRequest) => Promise<void>;
  register: (req: RegisterRequest) => Promise<void>;
  logout: () => void;
  updateProfile: (req: UpdateProfileRequest) => Promise<void>;
};

export const AuthContext = createContext<AuthContextValue | null>(null);

export function AuthProvider({ children }: { children: ReactNode }) {
  const [state, setState] = useState<AuthState>({
    user: null,
    token: null,
    isAuthenticated: false,
    loading: true,
  });

  // restore token from localStorage on mount
  useEffect(() => {
    const savedToken = localStorage.getItem('token');
    const savedUser = localStorage.getItem('user');
    if (savedToken && savedUser) {
      try {
        const user = JSON.parse(savedUser) as User;
        setState({
          user,
          token: savedToken,
          isAuthenticated: true,
          loading: false,
        });
        api.setGetToken(() => savedToken);
        return;
      } catch {
        // invalid stored data, clear
      }
    }
    setState((s) => ({ ...s, loading: false }));
  }, []);

  const logout = useCallback(() => {
    localStorage.removeItem('token');
    localStorage.removeItem('user');
    api.setGetToken(() => null);
    setState({
      user: null,
      token: null,
      isAuthenticated: false,
      loading: false,
    });
  }, []);

  // wire up API unauthorized callback
  useEffect(() => {
    api.setOnUnauthorized(logout);
  }, [logout]);

  const login = useCallback(async (req: LoginRequest) => {
    const data = await api.post<LoginResponse>('/api/auth/login', req);
    localStorage.setItem('token', data.token);
    localStorage.setItem('user', JSON.stringify(data.user));
    api.setGetToken(() => data.token);
    setState({
      user: data.user,
      token: data.token,
      isAuthenticated: true,
      loading: false,
    });
  }, []);

  const register = useCallback(async (req: RegisterRequest) => {
    await api.post<User>('/api/auth/register', req);
    // after registration, auto login
    await login({ username: req.username, password: req.password });
  }, [login]);

  const updateProfile = useCallback(async (req: UpdateProfileRequest) => {
    const user = await api.put<User>('/api/auth/profile', req);
    localStorage.setItem('user', JSON.stringify(user));
    setState((s) => ({ ...s, user }));
  }, []);

  const value = useMemo<AuthContextValue>(
    () => ({ ...state, login, register, logout, updateProfile }),
    [state, login, register, logout, updateProfile],
  );

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}
