import { defineConfig, devices } from '@playwright/test'

// Run the built application against an isolated database on every test run.
const baseURL = 'http://127.0.0.1:34894'
export default defineConfig({
  testDir: './e2e',
  timeout: 30000,
  use: { ...devices['Desktop Chrome'], baseURL, screenshot: 'only-on-failure' },
  webServer: {
    command: 'sh e2e/server.sh',
    url: baseURL + '/api/health',
    reuseExistingServer: false,
    timeout: 120000,
  },
})
