import { defineConfig } from 'vitest/config'
import { svelte } from '@sveltejs/vite-plugin-svelte'

export default defineConfig({
  base: '/static/sqliteadmin/',
  plugins: [svelte()],
  resolve: { alias: { $lib: new URL('./src/lib', import.meta.url).pathname } },
  build: { sourcemap: false },
  test: { include: ['src/**/*.{test,spec}.{js,ts}'] },
})
