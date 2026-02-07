/// <reference types="vitest" />
import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// https://vitejs.dev/config/
export default defineConfig({
    plugins: [react()],
    test: {
        environment: 'jsdom',
        globals: true,
        setupFiles: './src/test/setup.ts',
        coverage: {
            provider: 'v8',
            reporter: ['text', 'json', 'html'],
            include: ['src/**/*.{js,jsx,ts,tsx}'],
            exclude: [
                'node_modules/',
                'src/test/',
                'src/**/*.test.{js,jsx,ts,tsx}',
                'src/**/*.spec.{js,jsx,ts,tsx}',
                'src/gen/',
            ],
        },
    },
    server: {
        port: 5173,
        proxy: {
            // Proxy API requests to backend during development
            '/TravelService': {
                target: 'http://localhost:8000',
                changeOrigin: true,
            },
        },
    },
    // In production, the base path will be served by the Go server
    // so we keep it as '/'
    base: '/',
})
