import { defineConfig } from '@playwright/test'
const baseURL = process.env.EMT_E2E_BASE_URL || 'http://127.0.0.1:3118'
const url = new URL(baseURL)
if (!['localhost', '127.0.0.1'].includes(url.hostname))
  throw new Error('Only run against a local test environment')
export default defineConfig({
  testDir: 'tests/e2e',
  timeout: 45000,
  expect: { timeout: 10000 },
  workers: 1,
  use: {
    baseURL,
    browserName: 'chromium',
    locale: 'zh-CN',
    trace: 'retain-on-failure',
    screenshot: 'only-on-failure',
    viewport: { width: 1536, height: 1060 },
  },
  reporter: 'list',
})
