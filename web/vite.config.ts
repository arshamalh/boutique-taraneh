import { sveltekit } from '@sveltejs/kit/vite';
import { defineConfig } from 'vite';

export default defineConfig({
	plugins: [sveltekit()],
	// `make run` serves the API on :8080.
	server: {
		proxy: {
			'/api': 'http://localhost:8080',
			'/media': 'http://localhost:8080'
		}
	}
});
