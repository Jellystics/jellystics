import { defineConfig } from 'vitest/config'
import react from '@vitejs/plugin-react-swc'
import path from 'path'

export default defineConfig({
  plugins: [react()],
  resolve: { alias: { '@': path.resolve(__dirname, './src') } },
  test: {
    environment: 'jsdom',
    globals: true,
    setupFiles: ['./src/test/setup.ts'],
    include: ['src/**/*.test.{ts,tsx}'],
    css: { modules: { classNameStrategy: 'non-scoped' } },
    // These packages are hundreds of ES modules each, resolved again by every test file: bundling them once nearly
    // halves the CPU time of a run, which is what made page tests miss their deadlines on a busy machine.
    deps: { optimizer: { client: { enabled: true, include: ['date-fns', 'date-fns-tz', 'i18next', 'lucide-react', 'react-router-dom'] } } },
    // Page tests are CPU bound and share the machine with every other worker: the default 5 s is a speed test.
    testTimeout: 20_000,
  },
})
