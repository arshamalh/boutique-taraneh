<script lang="ts">
	import '../app.css';
	import { onMount } from 'svelte';
	import Header from '$lib/components/Header.svelte';
	import Footer from '$lib/components/Footer.svelte';
	import CartDrawer from '$lib/components/CartDrawer.svelte';
	import { cart, catalog, session } from '$lib/state.svelte';

	let { children } = $props();

	onMount(() => {
		cart.init();
		session.load();
		catalog.load();
	});
</script>

<Header />
<main>
	{@render children()}
</main>
<Footer />
<CartDrawer />

<style>
	main {
		min-height: 60vh;
	}
</style>
