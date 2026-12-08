import { useEffect, useRef } from 'react';
import { useTrackEvent } from '../features/analytics/hooks/use-track-event';
import { Outlet, useLocation } from 'react-router-dom';

import { Header } from './header';
import { MobileNav } from './mobile-nav';

export function AppShell() {
  const location = useLocation();
  const lastNavigation = useRef<string | null>(null);
  const track = useTrackEvent();
  useEffect(() => {
    if (lastNavigation.current === location.key) return;
    lastNavigation.current = location.key;
    track('page_view');
  }, [location.key, track]);

  return (
    <div className="min-h-screen bg-slate-50 text-slate-950">
      <Header />
      <MobileNav />

      <main className="mx-auto w-full max-w-7xl px-4 py-6 sm:px-6 lg:px-8">
        <Outlet />
      </main>
    </div>
  );
}
