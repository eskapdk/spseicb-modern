import { useQuery } from '@tanstack/react-query';

import { fetchHealth } from '@/lib/api';

/** Root screen: confirms the SPA is wired to the API gateway. */
export function App(): React.JSX.Element {
  const { data, isPending, isError, error, refetch, isFetching } = useQuery({
    queryKey: ['health'],
    queryFn: fetchHealth,
    retry: false,
  });

  return (
    <main className="shell">
      <p className="eyebrow">Boilerplate</p>
      <h1>SPSE ICB Modern</h1>
      <p className="lede">
        React 19 + TypeScript + TanStack, served through the Go API gateway.
      </p>

      <section className="card" aria-labelledby="gateway-status">
        <h2 id="gateway-status">Gateway status</h2>
        <p role="status" className={statusClass(isPending, isError)}>
          {isPending && 'Checking gateway…'}
          {isError && `Unreachable — ${(error as Error).message}`}
          {data && `${data.service} responded: ${data.status}`}
        </p>
        <button type="button" onClick={() => void refetch()} disabled={isFetching}>
          {isFetching ? 'Checking…' : 'Re-check'}
        </button>
      </section>
    </main>
  );
}

function statusClass(isPending: boolean, isError: boolean): string {
  if (isPending) return 'status status--pending';
  return isError ? 'status status--error' : 'status status--ok';
}
