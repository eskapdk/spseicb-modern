import { createRouter } from '@tanstack/react-router';

import { rootRoute } from '@/routes/__root';
import { indexRoute } from '@/routes/index';
import { loginRoute } from '@/routes/login';

// Routes live one-per-file under src/routes/ and are assembled here.
// The file-based codegen plugin is deliberately not used: it publishes no
// release matching the pinned @tanstack/react-router version.
const routeTree = rootRoute.addChildren([indexRoute, loginRoute]);

export const router = createRouter({ routeTree });

declare module '@tanstack/react-router' {
  interface Register {
    router: typeof router;
  }
}
