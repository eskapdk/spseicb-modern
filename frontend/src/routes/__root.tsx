import { createRootRoute, Link, Outlet, useNavigate } from '@tanstack/react-router';

import { useAuthStore } from '@/stores/auth-store';

function RootLayout(): React.JSX.Element {
  const navigate = useNavigate();
  const user = useAuthStore((s) => s.user);
  const clear = useAuthStore((s) => s.clear);

  function signOut(): void {
    clear();
    void navigate({ to: '/login' });
  }

  return (
    <>
      <header className="topbar">
        <div className="topbar__inner">
          <Link to="/" className="brand">
            SPSE ICB
          </Link>
          {user && (
            <div className="topbar__session">
              <span className="topbar__email">{user.email}</span>
              <button type="button" className="button--ghost" onClick={signOut}>
                Sign out
              </button>
            </div>
          )}
        </div>
      </header>
      <main className="shell">
        <Outlet />
      </main>
    </>
  );
}

export const rootRoute = createRootRoute({ component: RootLayout });
