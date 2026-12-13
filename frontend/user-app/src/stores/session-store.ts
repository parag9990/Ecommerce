import { create } from 'zustand';
import { persist } from 'zustand/middleware';

type SessionSnapshot = {
  sessionId: string;
  startedAt: string;
};

type SessionState = SessionSnapshot & {
  anonymousId: string;
  lastActivityAt?: number;
  touchSession: () => void;
  resetSession: () => void;
};

function createSession(): SessionSnapshot {
  return {
    sessionId: crypto.randomUUID(),
    startedAt: new Date().toISOString(),
  };
}

export const useSessionStore = create<SessionState>()(
  persist(
    (set) => ({
      anonymousId: crypto.randomUUID(),
      ...createSession(),
      touchSession: () => set((state) => {
        const now = Date.now();
        // Older saved sessions have a start time but no last-activity time.
        const previous = state.lastActivityAt ?? Date.parse(state.startedAt);
        if (!Number.isFinite(previous) || now - previous >= 30 * 60_000) {
          return { ...createSession(), lastActivityAt: now };
        }
        return { lastActivityAt: now };
      }),
      resetSession: () => {
        set({ ...createSession(), lastActivityAt: Date.now() });
      },
    }),
    {
      name: 'user-app-session',
    },
  ),
);
