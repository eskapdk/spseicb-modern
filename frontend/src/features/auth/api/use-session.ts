import { useQuery, type UseQueryResult } from '@tanstack/react-query';

import { api, unwrap, type ApiResponse } from '@/lib/api';
import { useAuthStore } from '@/stores/auth-store';
import type { SessionResponse } from '@/types/auth';

/**
 * Reads back the identity the gateway resolved from the token. Proves the
 * whole chain end to end: SPA → gateway → gRPC validation → auth-service.
 */
export function useSession(): UseQueryResult<SessionResponse, Error> {
  const token = useAuthStore((s) => s.token);

  return useQuery({
    queryKey: ['session', token],
    queryFn: async (): Promise<SessionResponse> => {
      const { data } = await api.get<ApiResponse<SessionResponse>>('/api/v1/auth/me');
      return unwrap(data, 'Could not read the session');
    },
    enabled: token !== null,
    retry: false,
  });
}
