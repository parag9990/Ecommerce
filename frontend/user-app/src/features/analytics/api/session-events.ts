import { apiPost } from '../../../lib/http';
import { useSessionStore } from '../../../stores/session-store';

export async function trackSessionEvent(input: {
  eventName: string;
  metadata?: Record<string, unknown> | undefined;
  pageUrl: string;
}): Promise<void> {
  const { anonymousId, sessionId } = useSessionStore.getState();
  await apiPost('/api/v1/sessions/events', {
    event_type: input.eventName,
    anonymous_id: anonymousId,
    session_id: sessionId,
    occurred_at: new Date().toISOString(),
    path: input.pageUrl,
    properties: input.metadata ?? {},
  });
}
