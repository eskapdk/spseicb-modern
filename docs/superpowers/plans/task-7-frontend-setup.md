# Task 7: Frontend Setup (React 19 + TypeScript)

This task guides you through scaffolding a clean React 19 client project equipped with TypeScript, TailwindCSS, and TanStack libraries.

## Prerequisites
- Completed Task 6.
- Installed Node.js 20+ and NPM.
- Current Directory: `D:\spseicb-modern\frontend`

## Step-by-Step Instructions

### 1. Write the package configuration file
Create package configurations resolving dependency versions:
* **File:** `D:\spseicb-modern\frontend\package.json`
* **Content:**
  ```json
  {
    "name": "spseicb-frontend",
    "private": true,
    "version": "1.0.0",
    "type": "module",
    "scripts": {
      "dev": "vite",
      "build": "tsc && vite build",
      "lint": "eslint . --ext ts,tsx --report-unused-disable-directives --max-warnings 0",
      "preview": "vite preview"
    },
    "dependencies": {
      "@tanstack/react-form": "^0.38.0",
      "@tanstack/react-query": "^5.62.0",
      "@tanstack/react-router": "^1.92.0",
      "@tanstack/react-table": "^8.20.0",
      "axios": "^1.7.9",
      "react": "^19.0.0",
      "react-dom": "^19.0.0",
      "zod": "^3.24.1",
      "zustand": "^5.0.2"
    },
    "devDependencies": {
      "@types/react": "^19.0.0",
      "@types/react-dom": "^19.0.0",
      "@vitejs/plugin-react": "^4.3.4",
      "typescript": "^5.6.3",
      "vite": "^6.0.3"
    }
  }
  ```

### 2. Configure Vite bundler alias structures
Write Vite config:
* **File:** `D:\spseicb-modern\frontend\vite.config.ts`
* **Content:**
  ```typescript
  import { defineConfig } from 'vite';
  import react from '@vitejs/plugin-react';
  import path from 'path';

  export default defineConfig({
    plugins: [react()],
    resolve: {
      alias: {
        '@': path.resolve(__dirname, './src'),
      },
    },
    server: {
      port: 5173,
      host: true,
    },
  });
  ```

### 3. Enforce strict TypeScript compilation boundaries
Write TypeScript rules:
* **File:** `D:\spseicb-modern\frontend\tsconfig.json`
* **Content:**
  ```json
  {
    "compilerOptions": {
      "target": "ES2022",
      "useDefineForClassFields": true,
      "lib": ["DOM", "DOM.Iterable", "ScriptHost", "ES2022"],
      "module": "ESNext",
      "skipLibCheck": true,

      /* Bundler mode */
      "moduleResolution": "bundler",
      "allowImportingTsExtensions": true,
      "resolveJsonModule": true,
      "isolatedModules": true,
      "noEmit": true,
      "jsx": "react-jsx",

      /* Linting */
      "strict": true,
      "noUnusedLocals": true,
      "noUnusedParameters": true,
      "noImplicitReturns": true,
      "noFallthroughCasesInSwitch": true,
      
      "paths": {
        "@/*": ["./src/*"]
      }
    },
    "include": ["src"]
  }
  ```

### 4. Setup index base entrypoint files
Create source index directory and entrypoints:
* **Command:**
  ```bash
  mkdir src
  ```
* **File:** `D:\spseicb-modern\frontend\src\main.tsx`
* **Content:**
  ```typescript
  import React from 'react';
  import ReactDOM from 'react-dom/client';

  ReactDOM.createRoot(document.getElementById('root')!).render(
    <React.StrictMode>
      <h1>SPSE ICB Modern Boilerplate</h1>
    </React.StrictMode>
  );
  ```

### 5. Install dependencies and compile project
Compile the package:
* **Commands:**
  ```bash
  npm install
  npm run build
  ```
* **Expected Output:** Packages resolve and typescript compiler outputs files in `dist/` without compilation warnings.

### 6. Commit Changes
Save your progress:
* **Commands:**
  ```bash
  git add package.json vite.config.ts tsconfig.json src/main.tsx
  git commit -m "feat(frontend): configure package config, Vite build tools, TypeScript rules, and index entrypoint"
  ```
