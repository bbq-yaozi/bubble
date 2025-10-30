import {defineConfig} from 'vite'

// https://vitejs.dev/config/
export default defineConfig({
    build: {
        outDir: '../assets/web',
        emptyOutDir: true
    },
    resolve: {},
    define: {
        __VUE_PROD_HYDRATION_MISMATCH_DETAILS__: 'false'
    }
})
