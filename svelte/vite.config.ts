import { sveltekit } from '@sveltejs/kit/vite'
import tailwindcss from '@tailwindcss/vite'
import { defineConfig } from 'vite'

import kitConfig from './kit.config.js'
import { markdown } from './markdown-plugin.js'

// https://vite.dev/config/
export default defineConfig({
  plugins: [markdown(), sveltekit(kitConfig), tailwindcss()],
  server: {
    allowedHosts: true,
    host: true,
    port: 5173,
    strictPort: true,
    hmr: {
      clientPort: Number(process.env.VITE_HMR_CLIENT_PORT) || 443,
    },
  },
})
