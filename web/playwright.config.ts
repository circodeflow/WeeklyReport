import {defineConfig,devices} from '@playwright/test'
export default defineConfig({testDir:'./e2e',timeout:30000,use:{...devices['Desktop Chrome'],baseURL:'http://127.0.0.1:4173',screenshot:'only-on-failure'},webServer:{command:'',url:'http://127.0.0.1:4173',reuseExistingServer:true}})
