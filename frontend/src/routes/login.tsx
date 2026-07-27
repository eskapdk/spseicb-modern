import { createRoute, redirect } from '@tanstack/react-router';

import { LoginForm } from '@/features/auth/login-form';
import { rootRoute } from '@/routes/__root';
import { getToken } from '@/stores/auth-store';

function LoginPage(): React.JSX.Element {
  return (
    <section className="panel">
      <p className="eyebrow">Sign in</p>
      <h1>Welcome back</h1>
      <p className="lede">Use your SPSE ICB account to continue.</p>

      <LoginForm />

      <p className="hint">
        Authentication is still a stub: the credentials below are prefilled and any
        non-empty password that satisfies the rules is accepted.
      </p>
    </section>
  );
}

export const loginRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/login',
  component: LoginPage,
  // Already signed in? Nothing to do here.
  beforeLoad: () => {
    if (getToken() !== null) {
      throw redirect({ to: '/' });
    }
  },
});
