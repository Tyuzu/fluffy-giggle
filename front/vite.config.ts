import { defineConfig } from 'vite'
import fs from 'node:fs'

// https://vite.dev/config/
export default defineConfig({
  devtools: {
    // Remove this `apply` property to enable devtools for build as well
    apply: 'serve',
    // embeddedVisibility: 'hidden', // or 'passive'
  },
  build: {
    rollupOptions: {
      output: {
        manualChunks(id) {
          if (id.includes('/src/core/')) return 'core';
          if (id.includes('/src/pages/')) return 'pages';
        },
      },
    },
  },
  server: {
    https: {
      key: fs.readFileSync('./.certs/localhost-key.pem'),
      cert: fs.readFileSync('./.certs/localhost.pem'),
    },
    host: 'localhost',
    proxy: {
      '/api': {
        target: 'http://localhost:3000',
        changeOrigin: true,
        ws: true,
      },
    },
  },
})
