import { useCallback } from 'react';

import { useSessionStore } from '../../../stores/session-store';
import { trackSessionEvent } from '../api/session-events.grpc';

function currentPageUrl(): string {
  return window.location.pathname;
}

export function useTrackEvent() {
  return useCallback((eventName: string, metadata?: Record<string, unknown>) => {
    useSessionStore.getState().touchSession();
    void trackSessionEvent({
      eventName,
      metadata,
      pageUrl: currentPageUrl(),
    }).catch(() => {
      // Analytics transport failure must not block the buyer journey.
    });
  }, []);
}
