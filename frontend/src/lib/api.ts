import axios, { AxiosError } from 'axios';

import { getToken } from '@/stores/auth-store';

/** Shape every backend response follows (constitution §4.2). */
export interface ApiResponse<T> {
  success: boolean;
  data?: T;
  message?: string;
  error?: {
    code: string;
    message: string;
    details?: unknown;
  };
}

export interface HealthData {
  status: string;
  service: string;
}

/**
 * Requests go to a relative path so the Vite dev proxy forwards them to the
 * gateway on the same origin. Set VITE_API_BASE_URL for a deployed build.
 */
export const api = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL ?? '',
  timeout: 5000,
});

// The gateway rejects anything without a Bearer token except the public routes.
api.interceptors.request.use((config) => {
  const token = getToken();
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});

/**
 * Turns an axios failure into the backend's message when there is one, so the
 * UI shows "Token verification failed" rather than "Request failed with 401".
 */
export function apiErrorMessage(error: unknown, fallback: string): string {
  if (error instanceof AxiosError) {
    const payload = error.response?.data as ApiResponse<unknown> | undefined;
    if (payload?.error?.message) return payload.error.message;
    if (error.code === 'ECONNABORTED') return 'Request timed out';
    if (!error.response) return 'Cannot reach the API gateway';
  }
  if (error instanceof Error && error.message) return error.message;
  return fallback;
}

/** Unwraps the standard envelope, raising the backend message on failure. */
export function unwrap<T>(payload: ApiResponse<T>, fallback: string): T {
  if (!payload.success || payload.data === undefined) {
    throw new Error(payload.error?.message ?? fallback);
  }
  return payload.data;
}

/** Fetches gateway liveness. Public route — no token required. */
export async function fetchHealth(): Promise<HealthData> {
  const { data } = await api.get<ApiResponse<HealthData>>('/health');
  return unwrap(data, 'Gateway reported an unhealthy state');
}
