import { useMemo, useState } from "react";

import type {
  ActiveSessionDeviceType,
  ActiveSessionsRequest
} from "../../../api/session-api";
import { ActiveSessionSummary } from "../components/active-session-summary";
import { ActiveSessionsTable } from "../components/active-sessions-table";
import { ActiveUserMap } from "../components/active-user-map";
import { DeviceBreakdownPanel } from "../components/device-breakdown-panel";
import { EntryPagesPanel } from "../components/entry-pages-panel";
import { LiveSessionFilters } from "../components/live-session-filters";
import { useActiveSessions } from "../hooks/use-active-sessions";

export function LiveSessionsPage() {
  const [page, setPage] = useState(1);
  const [status, setStatus] = useState<"active" | "all">("active");
  const [historyDays, setHistoryDays] = useState(7);
  const [historyEnd, setHistoryEnd] = useState(Date.now);
  const [query, setQuery] = useState("");
  const [deviceType, setDeviceType] = useState<ActiveSessionDeviceType | "all">(
    "all"
  );
  const [country, setCountry] = useState("");
  const [entryPage, setEntryPage] = useState("");
  const [autoRefresh, setAutoRefresh] = useState(true);

  const request = useMemo<ActiveSessionsRequest>(
    () => ({
      country: country.trim() || undefined,
      deviceType,
      entryPage: entryPage.trim() || undefined,
      limit: 50,
      page,
      status,
      ...(status === "all" ? { from: new Date(historyEnd - historyDays * 86400000).toISOString(), to: new Date(historyEnd).toISOString() } : {}),
      q: query.trim() || undefined
    }),
    [country, deviceType, entryPage, query, page, status, historyDays, historyEnd]
  );

  const activeSessionsQuery = useActiveSessions({ autoRefresh, request });
  const data = activeSessionsQuery.data;

  return (
    <div className="p-4 lg:p-6">
      <div className="mb-5 flex flex-col gap-3 xl:flex-row xl:items-end xl:justify-between">
        <div>
          <p className="text-xs font-semibold uppercase text-emerald-700">
            Live traffic
          </p>
          <h1 className="mt-1 text-2xl font-semibold text-zinc-950">
            {status === "active" ? "Active sessions" : "Session history"}
          </h1>
        </div>
        <p className="text-sm text-zinc-500">
          {autoRefresh ? "Auto refresh on" : "Auto refresh paused"}
        </p>
      </div>

      <div className="space-y-5">
        <LiveSessionFilters
          autoRefresh={autoRefresh}
          country={country}
          deviceType={deviceType}
          entryPage={entryPage}
          isRefreshing={activeSessionsQuery.isFetching}
          query={query}
          onAutoRefreshChange={setAutoRefresh}
          onCountryChange={(value) => { setPage(1); setCountry(value); }}
          onDeviceTypeChange={(value) => { setPage(1); setDeviceType(value); }}
          onEntryPageChange={(value) => { setPage(1); setEntryPage(value); }}
          onQueryChange={(value) => { setPage(1); setQuery(value); }}
          onRefresh={() => {
            if (status === "all") { setHistoryEnd(Date.now()); setPage(1); }
            else void activeSessionsQuery.refetch();
          }}
        />

        <label>Sessions <select value={status} onChange={(event) => {
          setHistoryEnd(Date.now());
          setStatus(event.target.value === "all" ? "all" : "active");
          setPage(1);
        }}>
          <option value="active">Active only</option>
          <option value="all">All statuses</option>
        </select></label>
        {status === "all" && <label>History range <select value={historyDays} onChange={(event) => {
          setHistoryEnd(Date.now());
          setHistoryDays(Number(event.target.value));
          setPage(1);
        }}>
          <option value={1}>Last 24 hours</option>
          <option value={7}>Last 7 days</option>
          <option value={30}>Last 30 days</option>
          <option value={90}>Last 90 days</option>
        </select></label>}
        {status === "active" && <ActiveSessionSummary
          data={data}
          isFetching={activeSessionsQuery.isFetching}
          isLoading={activeSessionsQuery.isPending}
        />}

        <div className="grid gap-5 xl:grid-cols-[minmax(0,1fr)_360px]">
          <ActiveSessionsTable
            error={activeSessionsQuery.error}
            isLoading={activeSessionsQuery.isPending}
            onRetry={() => void activeSessionsQuery.refetch()}
            sessions={data?.sessions ?? []}
          />

          <aside className="space-y-5">
            <ActiveUserMap locations={data?.locationBreakdown ?? []} />
            <DeviceBreakdownPanel devices={data?.deviceBreakdown ?? []} />
            <EntryPagesPanel pages={data?.entryPageBreakdown ?? []} />
          </aside>
        </div>
        <nav aria-label="Session pages" className="flex items-center gap-4">
          <button disabled={page === 1} onClick={() => setPage(page - 1)}>Previous</button>
          <span>Page {page}</span>
          <button disabled={!data?.hasNext} onClick={() => setPage(page + 1)}>Next</button>
        </nav>
      </div>
    </div>
  );
}
