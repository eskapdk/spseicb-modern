import { createRoute, redirect } from '@tanstack/react-router';
import { useQuery } from '@tanstack/react-query';

import { useSession } from '@/features/auth/api/use-session';
import { fetchHealth } from '@/lib/api';
import { rootRoute } from '@/routes/__root';
import { getToken } from '@/stores/auth-store';

function HomePage(): React.JSX.Element {
  const session = useSession();
  const health = useQuery({ queryKey: ['health'], queryFn: fetchHealth, retry: false });

  return (
    <section>
      <p className="eyebrow">Dashboard</p>
      <h1>SPSE ICB Modern</h1>
      <p className="lede">
        You are signed in. The identity below was resolved by the gateway over gRPC —
        the browser never sends it.
      </p>

      <div className="card" aria-labelledby="session-heading">
        <h2 id="session-heading">Your session</h2>
        {session.isPending && <p className="status status--pending">Loading session…</p>}
        {session.isError && (
          <p className="status status--error" role="alert">
            {session.error.message}
          </p>
        )}
        {session.data && (
          <dl className="facts">
            <dt>User ID</dt>
            <dd className="facts__mono">{session.data.user_id}</dd>
            <dt>Email</dt>
            <dd>{session.data.email}</dd>
            <dt>Roles</dt>
            <dd>{session.data.roles.join(', ') || '—'}</dd>
          </dl>
        )}
      </div>

      <div className="card" aria-labelledby="gateway-heading">
        <h2 id="gateway-heading">Gateway status</h2>
        <p className={health.isError ? 'status status--error' : 'status status--ok'}>
          {health.isPending && 'Checking gateway…'}
          {health.isError && `Unreachable — ${health.error.message}`}
          {health.data && `${health.data.service} responded: ${health.data.status}`}
        </p>
      </div>
    </section>
  );
}

export const indexRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/',
  component: HomePage,
  // Guard: no token means no dashboard. The gateway enforces this too — this
  // only saves the user a pointless 401.
  beforeLoad: () => {
    if (getToken() === null) {
      throw redirect({ to: '/login' });
    }
  },
});
