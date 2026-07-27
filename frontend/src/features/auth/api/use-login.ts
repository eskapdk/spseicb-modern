import { useMutation, type UseMutationResult } from '@tanstack/react-query';

import { api, unwrap, type ApiResponse } from '@/lib/api';
import type { LoginRequest } from '@/lib/schemas/auth.schema';
import { useAuthStore } from '@/stores/auth-store';
import type { LoginResponse } from '@/types/auth';

/**
 * Signs in against the gateway and stores the resulting session.
 * /api/v1/auth/login is a public route, so no token is needed to call it.
 */
export function useLogin(): UseMutationResult<LoginResponse, Error, LoginRequest> {
  const setSession = useAuthStore((s) => s.setSession);

  return useMutation({
    mutationFn: async (credentials: LoginRequest): Promise<LoginResponse> => {
      const { data } = await api.post<ApiResponse<LoginResponse>>(
        '/api/v1/auth/login',
        credentials,
      );
      return unwrap(data, 'Login failed');
    },
    onSuccess: (result) => {
      setSession(result.token, result.user);
    },
  });
}
