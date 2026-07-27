import { create } from 'zustand';

import type { User } from '@/types/auth';

interface AuthState {
  token: string | null;
  user: User | null;
  setSession: (token: string, user: User) => void;
  clear: () => void;
}

/**
 * Session state. The access token is held in memory only — never localStorage,
 * never a readable cookie (constitution §7.1), so a reload signs the user out
 * until refresh-token rotation exists.
 */
export const useAuthStore = create<AuthState>((set) => ({
  token: null,
  user: null,
  setSession: (token, user) => set({ token, user }),
  clear: () => set({ token: null, user: null }),
}));

/** Reads the token outside React (axios interceptors, route guards). */
export function getToken(): string | null {
  return useAuthStore.getState().token;
}
