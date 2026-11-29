import { configDefaults, defineConfig } from 'vitest/config'

export default defineConfig({
  test: {
    environment: 'jsdom',
    // svelte/ runs the tests under src/shared.
    exclude: [...configDefaults.exclude, 'src/shared/**'],
  },
})
