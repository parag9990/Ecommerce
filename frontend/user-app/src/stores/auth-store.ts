import { create } from 'zustand';
import { persist } from 'zustand/middleware';

import { useSessionStore } from './session-store';

export type AuthUser = {
  email?: string | undefined;
  name?: string | undefined;
  roles: string[];
  userId: string;
};

type AuthState = {
  clearUser: () => void;
  isHydrated: boolean;
  markHydrated: () => void;
  sessionId?: string | undefined;
  setUser: (user: AuthUser, sessionId?: string) => void;
  user?: AuthUser | undefined;
};

export const useAuthStore = create<AuthState>()(
  persist(
    (set, get) => ({
      clearUser: () => {
        if (get().user) useSessionStore.getState().resetSession();
        set({ sessionId: undefined, user: undefined });
      },
      isHydrated: false,
      markHydrated: () => {
        set({ isHydrated: true });
      },
      setUser: (user, sessionId) => {
        const previous = get().user;
        if (previous && previous.userId !== user.userId) useSessionStore.getState().resetSession();
        set({ sessionId, user });
      },
    }),
    {
      name: 'user-app-auth',
      onRehydrateStorage: () => (state) => {
        state?.markHydrated();
      },
      partialize: (state) => ({
        sessionId: state.sessionId,
        user: state.user,
      }),
    },
  ),
);
