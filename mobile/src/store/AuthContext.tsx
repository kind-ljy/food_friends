import React, {createContext, useContext, useState, useEffect, ReactNode} from 'react';
import AsyncStorage from '@react-native-async-storage/async-storage';
import {User} from '../types';
import * as api from '../api';

interface AuthState {
  user: User | null;
  token: string | null;
  isLoading: boolean;
  signIn: (username: string, password: string) => Promise<void>;
  signUp: (username: string, password: string, nickname?: string) => Promise<void>;
  signOut: () => Promise<void>;
  refreshUser: () => Promise<void>;
}

const AuthContext = createContext<AuthState>({} as AuthState);

export const useAuth = () => useContext(AuthContext);

export const AuthProvider = ({children}: {children: ReactNode}) => {
  const [user, setUser] = useState<User | null>(null);
  const [token, setToken] = useState<string | null>(null);
  const [isLoading, setIsLoading] = useState(true);

  useEffect(() => {
    loadToken();
  }, []);

  const loadToken = async () => {
    try {
      const savedToken = await AsyncStorage.getItem('token');
      if (savedToken) {
        setToken(savedToken);
        const res = await api.getMe();
        if (res.data) {
          setUser(res.data);
        }
      }
    } catch {
      await AsyncStorage.removeItem('token');
    } finally {
      setIsLoading(false);
    }
  };

  const signIn = async (username: string, password: string) => {
    const res = await api.login(username, password);
    if (res.data) {
      await AsyncStorage.setItem('token', res.data.token);
      setToken(res.data.token);
      setUser(res.data.user);
    }
  };

  const signUp = async (username: string, password: string, nickname?: string) => {
    await api.register(username, password, nickname);
    await signIn(username, password);
  };

  const signOut = async () => {
    await AsyncStorage.removeItem('token');
    setToken(null);
    setUser(null);
  };

  const refreshUser = async () => {
    const res = await api.getMe();
    if (res.data) {
      setUser(res.data);
    }
  };

  return (
    <AuthContext.Provider value={{user, token, isLoading, signIn, signUp, signOut, refreshUser}}>
      {children}
    </AuthContext.Provider>
  );
};
