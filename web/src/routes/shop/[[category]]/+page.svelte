<script lang="ts">
	import { page } from '$app/state';
	import { api, type Product } from '$lib/api';
	import { catalog } from '$lib/state.svelte';
	import { faNum } from '$lib/format';
	import ProductCard from '$lib/components/ProductCard.svelte';
	import Wheat from '$lib/components/Wheat.svelte';
	import { reveal, cardFrom } from '$lib/reveal';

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
	<header class="head" use:reveal={'blur'}>
		<div class="stalks" aria-hidden="true"><Wheat height={52} tilt={-10} sway={4.2} /><Wheat height={64} sway={5} /><Wheat height={52} tilt={10} sway={6.5} /></div>
		<p class="eyebrow">Boutique Taraneh</p>
		<h1>{category?.name ?? 'همه محصولات'}</h1>
		{#if !loading || items.length}<p class="muted count">{faNum(total)} محصول</p>{/if}
	</header>

	<div class="tools glass">
		<nav class="chips" aria-label="دسته‌بندی‌ها">
			<a href="/shop" class="pill" class:active={!slug}>همه</a>
			{#each catalog.categories as c (c.id)}
				<a href="/shop/{c.slug}" class="pill" class:active={c.slug === slug}>{c.name}</a>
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
			<div use:reveal={{ from: cardFrom(i), delay: (i % 4) * 0.1 }}>
				<ProductCard product={p} eager={i < 4} />
			</div>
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
		display: grid;
		justify-items: center;
	}
	.stalks {
		display: flex;
		align-items: flex-end;
		margin-bottom: 8px;
	}
	h1 {
		font-size: clamp(38px, 5vw, 60px);
	}
	.count {
		margin: 0;
		font-size: 14px;
	}
	.tools {
		display: flex;
		justify-content: space-between;
		align-items: center;
		gap: 12px;
		flex-wrap: wrap;
		padding: 10px;
		border-radius: var(--r-md);
		margin: 32px 0 40px;
	}
	.chips {
		display: flex;
		flex-wrap: wrap;
		gap: 4px;
	}
	.chips .pill:not(.active):hover {
		background: rgba(255, 255, 255, 0.6);
	}
	.filters {
		display: flex;
		gap: 8px;
	}
	.filters .input {
		min-height: 44px;
		padding: 6px 16px;
		width: auto;
		border-radius: 999px;
	}
	.grid {
		display: grid;
		grid-template-columns: repeat(4, minmax(0, 1fr));
		gap: 44px 24px;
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
			grid-template-columns: repeat(2, minmax(0, 1fr));
			gap: 28px 12px;
		}
	}
	@media (max-width: 600px) {
		.chips {
			flex-wrap: nowrap;
			overflow-x: auto;
			scrollbar-width: none;
			width: 100%;
		}
		.filters {
			width: 100%;
		}
		.filters input {
			flex: 1;
			min-width: 0;
		}
	}
</style>
