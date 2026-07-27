import { useForm } from '@tanstack/react-form';
import { zodValidator } from '@tanstack/zod-form-adapter';
import { useNavigate } from '@tanstack/react-router';

import { useLogin } from '@/features/auth/api/use-login';
import { apiErrorMessage } from '@/lib/api';
import { loginSchema } from '@/lib/schemas/auth.schema';

/** Credentials the stub verifier accepts, prefilled so the flow is clickable. */
const demoCredentials = {
  email: 'admin@spseicb.local',
  password: 'Admin#1234',
};

export interface LoginFormProps {
  /** Where to land after a successful sign-in. */
  redirectTo?: string;
}

export function LoginForm({ redirectTo = '/' }: LoginFormProps): React.JSX.Element {
  const navigate = useNavigate();
  const login = useLogin();

  const form = useForm({
    defaultValues: demoCredentials,
    validatorAdapter: zodValidator(),
    validators: { onChange: loginSchema },
    onSubmit: async ({ value }) => {
      await login.mutateAsync(value);
      await navigate({ to: redirectTo });
    },
  });

  return (
    <form
      className="form"
      noValidate
      onSubmit={(e) => {
        e.preventDefault();
        e.stopPropagation();
        void form.handleSubmit();
      }}
    >
      <form.Field name="email">
        {(field) => {
          const errors = field.state.meta.errors.filter(Boolean);
          const invalid = field.state.meta.isTouched && errors.length > 0;
          return (
            <div className="field">
              <label htmlFor={field.name}>Email</label>
              <input
                id={field.name}
                name={field.name}
                type="email"
                autoComplete="username"
                aria-invalid={invalid}
                aria-describedby={invalid ? `${field.name}-error` : undefined}
                value={field.state.value}
                onBlur={field.handleBlur}
                onChange={(e) => field.handleChange(e.target.value)}
              />
              {invalid && (
                <p id={`${field.name}-error`} className="field__error" role="alert">
                  {errors.join('. ')}
                </p>
              )}
            </div>
          );
        }}
      </form.Field>

      <form.Field name="password">
        {(field) => {
          const errors = field.state.meta.errors.filter(Boolean);
          const invalid = field.state.meta.isTouched && errors.length > 0;
          return (
            <div className="field">
              <label htmlFor={field.name}>Password</label>
              <input
                id={field.name}
                name={field.name}
                type="password"
                autoComplete="current-password"
                aria-invalid={invalid}
                aria-describedby={invalid ? `${field.name}-error` : undefined}
                value={field.state.value}
                onBlur={field.handleBlur}
                onChange={(e) => field.handleChange(e.target.value)}
              />
              {invalid && (
                <p id={`${field.name}-error`} className="field__error" role="alert">
                  {errors.join('. ')}
                </p>
              )}
            </div>
          );
        }}
      </form.Field>

      {login.isError && (
        <p className="form__error" role="alert">
          {apiErrorMessage(login.error, 'Login failed')}
        </p>
      )}

      <form.Subscribe selector={(state) => [state.canSubmit, state.isSubmitting] as const}>
        {([canSubmit, isSubmitting]) => (
          <button type="submit" disabled={!canSubmit || isSubmitting || login.isPending}>
            {isSubmitting || login.isPending ? 'Signing in…' : 'Sign in'}
          </button>
        )}
      </form.Subscribe>
    </form>
  );
}
