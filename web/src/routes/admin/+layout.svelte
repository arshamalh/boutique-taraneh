<script lang="ts">
	import { page } from '$app/state';
	import { session } from '$lib/state.svelte';
	import AuthForm from '$lib/components/AuthForm.svelte';

	let { children } = $props();
	const tab = $derived(page.url.pathname.startsWith('/admin/orders') ? 'orders' : 'products');
</script>

<svelte:head><title>مدیریت — بوتیک ترانه</title></svelte:head>

<div class="container admin">
	{#if !session.ready}
		<p class="muted">…</p>
	{:else if !session.user}
		<div class="narrow"><h1>ورود مدیر</h1><AuthForm /></div>
	{:else if !session.user.is_admin}
		<p class="muted">این بخش فقط برای مدیر فروشگاه است.</p>
	{:else}
		<nav class="tabs">
			<a href="/admin" class:active={tab === 'products'}>محصولات</a>
			<a href="/admin/orders" class:active={tab === 'orders'}>سفارش‌ها</a>
		</nav>
		{@render children()}
	{/if}
</div>

<style>
	.admin {
		padding-top: 40px;
	}
	.narrow {
		max-width: 420px;
		margin: 0 auto;
		display: grid;
		gap: 24px;
	}
	h1 {
		font-size: 30px;
	}
	.tabs {
		display: flex;
		gap: 28px;
		border-bottom: 1px solid var(--line);
		margin-bottom: 28px;
	}
	.tabs a {
		padding: 8px 0;
		margin-bottom: -1px;
		border-bottom: 1px solid transparent;
		font-family: var(--font-display);
		font-size: 20px;
		color: var(--ink-2);
	}
	.tabs a.active {
		color: var(--ink);
		border-bottom-color: var(--ink);
	}
</style>
