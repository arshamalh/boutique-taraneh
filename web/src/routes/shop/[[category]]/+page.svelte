<script lang="ts">
	import { page } from '$app/state';
	import { api, type Product } from '$lib/api';
	import { catalog } from '$lib/state.svelte';
	import { faNum } from '$lib/format';
	import ProductCard from '$lib/components/ProductCard.svelte';

	const PAGE = 24;
	let items = $state<Product[]>([]);
	let total = $state(0);
	let loading = $state(true);
	let error = $state('');
	let sort = $state('new');
	let q = $state('');

	const slug = $derived(page.params.category ?? '');
	const category = $derived(catalog.categories.find((c) => c.slug === slug));

	async function load(reset: boolean) {
		loading = true;
		error = '';
		try {
			const res = await api.products({ category: slug, q, sort, limit: PAGE, offset: reset ? 0 : items.length });
			items = reset ? res.items : [...items, ...res.items];
			total = res.total;
		} catch (e) {
			error = (e as Error).message;
		} finally {
			loading = false;
		}
	}

	// reload when the category or sort changes
	$effect(() => {
		slug;
		sort;
		load(true);
	});

	let timer: ReturnType<typeof setTimeout>;
	function onSearch() {
		clearTimeout(timer);
		timer = setTimeout(() => load(true), 300);
	}
</script>

<svelte:head><title>{category?.name ?? 'همه محصولات'} — بوتیک ترانه</title></svelte:head>

<div class="container">
	<header class="head">
		<h1>{category?.name ?? 'همه محصولات'}</h1>
		{#if !loading || items.length}<p class="muted">{faNum(total)} محصول</p>{/if}
	</header>

	<div class="tools">
		<nav class="chips" aria-label="دسته‌بندی‌ها">
			<a href="/shop" class:active={!slug}>همه</a>
			{#each catalog.categories as c (c.id)}
				<a href="/shop/{c.slug}" class:active={c.slug === slug}>{c.name}</a>
			{/each}
		</nav>
		<div class="filters">
			<input class="input" type="search" placeholder="جستجو…" bind:value={q} oninput={onSearch} aria-label="جستجو" />
			<select class="input" bind:value={sort} aria-label="مرتب‌سازی">
				<option value="new">جدیدترین</option>
				<option value="price_asc">ارزان‌ترین</option>
				<option value="price_desc">گران‌ترین</option>
			</select>
		</div>
	</div>

	{#if error}
		<p class="error">{error}</p>
	{/if}

	<div class="grid">
		{#each items as p, i (p.id)}
			<ProductCard product={p} eager={i < 4} />
		{/each}
	</div>

	{#if !loading && items.length === 0 && !error}
		<p class="muted empty">محصولی پیدا نشد.</p>
	{/if}

	{#if items.length < total}
		<div class="more">
			<button class="btn ghost" disabled={loading} onclick={() => load(false)}>
				{loading ? 'در حال بارگذاری…' : 'محصولات بیشتر'}
			</button>
		</div>
	{/if}
</div>

<style>
	.head {
		padding: 56px 0 8px;
		text-align: center;
	}
	h1 {
		font-size: clamp(30px, 4vw, 44px);
	}
	.head p {
		margin: 4px 0 0;
		font-size: 13px;
	}
	.tools {
		display: flex;
		justify-content: space-between;
		align-items: center;
		gap: 16px;
		flex-wrap: wrap;
		padding: 28px 0;
		border-bottom: 1px solid var(--line);
		margin-bottom: 36px;
	}
	.chips {
		display: flex;
		flex-wrap: wrap;
		gap: 6px 22px;
		font-size: 14px;
	}
	.chips a {
		color: var(--ink-2);
		border-bottom: 1px solid transparent;
	}
	.chips a.active,
	.chips a:hover {
		color: var(--ink);
		border-bottom-color: var(--ink);
	}
	.filters {
		display: flex;
		gap: 10px;
	}
	.filters .input {
		min-height: 40px;
		padding: 6px 12px;
		width: auto;
	}
	.grid {
		display: grid;
		grid-template-columns: repeat(4, 1fr);
		gap: 44px 20px;
	}
	.empty {
		text-align: center;
		padding: 60px 0;
	}
	.more {
		display: flex;
		justify-content: center;
		padding-top: 56px;
	}
	@media (max-width: 1000px) {
		.grid {
			grid-template-columns: repeat(2, 1fr);
			gap: 32px 12px;
		}
	}
	@media (max-width: 600px) {
		.filters {
			width: 100%;
		}
		.filters input {
			flex: 1;
		}
	}
</style>
