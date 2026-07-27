/** Authenticated principal as returned by the auth service. */
export interface User {
  email: string;
  roles: string[];
}

/** Payload of a successful POST /api/v1/auth/login. */
export interface LoginResponse {
  token: string;
  user: User;
}

/** Payload of GET /api/v1/auth/me — the identity the gateway resolved. */
export interface SessionResponse {
  user_id: string;
  email: string;
  roles: string[];
}
