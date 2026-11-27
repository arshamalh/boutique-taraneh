<script lang="ts">
	import { onMount } from 'svelte';
	import { api, type Product } from '$lib/api';
	import { catalog } from '$lib/state.svelte';
	import ProductCard from '$lib/components/ProductCard.svelte';
	import MediaView from '$lib/components/MediaView.svelte';
	import Wheat from '$lib/components/Wheat.svelte';
	import WolfMark from '$lib/components/WolfMark.svelte';

	let latest = $state<Product[]>([]);
	let featured = $state<Product[]>([]);
	let loaded = $state(false);

	onMount(async () => {
		try {
			const [l, f] = await Promise.all([api.products({ limit: 8 }), api.products({ featured: true, limit: 4 })]);
			latest = l.items;
			featured = f.items;
		} catch {
			/* sections stay empty */
		} finally {
			loaded = true;
		}
	});

	// Hero: two portrait panels side by side (the shop's photos and reels are
	// all portrait) — a reel first if there is one, then a photo.
	const pool = $derived([...featured, ...latest.filter((p) => !featured.some((f) => f.id === p.id))].filter((p) => p.media.length));
	const heroA = $derived(pool.find((p) => p.media.some((m) => m.kind === 'video')) ?? pool[0]);
	const heroB = $derived(pool.find((p) => p !== heroA));
	const pick = (p?: Product, kind?: 'video' | 'image') => (kind && p?.media.find((m) => m.kind === kind)) || p?.media[0];
	const storyProduct = $derived(pool.find((p) => p !== heroA && p !== heroB) ?? heroB);
</script>

<svelte:head><title>بوتیک ترانه — پوشاک زنانه، مردانه و بچگانه</title></svelte:head>

<section class="hero" class:has-media={!!heroA}>
	{#if heroA}
		<a class="panel" href="/product/{heroA.slug}">
			<MediaView media={pick(heroA, 'video')} alt={heroA.name} autoplay eager poster={pick(heroA, 'image')?.url} />
		</a>
		{#if heroB}
			<a class="panel second" href="/product/{heroB.slug}">
				<MediaView media={pick(heroB, 'image')} alt={heroB.name} eager />
			</a>
		{/if}
	{/if}
	<div class="hero-text">
		<p class="kicker">بوتیک ترانه</p>
		<h1>مجموعه تازه</h1>
		<a href="/shop" class="link">مشاهده مجموعه</a>
	</div>
</section>

{#if catalog.categories.length}
	<nav class="cats container" aria-label="دسته‌بندی‌ها">
		{#each catalog.categories as c (c.id)}
			<a href="/shop/{c.slug}">{c.name}</a>
		{/each}
	</nav>
{/if}

<section class="container section">
	<div class="section-head">
		<h2><Wheat height={34} tilt={-12} /> تازه‌ها</h2>
		<a href="/shop" class="link small">همه محصولات</a>
	</div>
	{#if latest.length}
		<div class="grid">
			{#each latest as p, i (p.id)}
				<ProductCard product={p} eager={i < 4} />
			{/each}
		</div>
	{:else if loaded}
		<p class="muted">محصولات به‌زودی اینجا قرار می‌گیرند.</p>
	{/if}
</section>

<section class="story container">
	<div class="story-media">
		<MediaView media={storyProduct?.media.find((m) => m.kind === 'image') ?? storyProduct?.media[0]} alt={storyProduct?.name} />
	</div>
	<div class="story-text">
		<WolfMark size={56} badge />
		<p class="label">درباره ما</p>
		<h2>از دیار اراک،<br />برای تمام ایران</h2>
		<p class="muted">
			بوتیک ترانه انواع پوشاک زنانه، مردانه و بچگانه را با تنوع بالا گرد هم آورده است. هر تکه را خودمان انتخاب
			می‌کنیم و جنس بی‌کیفیت نداریم. سفارش شما با دقت بسته‌بندی و به هر شهری که باشید ارسال می‌شود.
		</p>
		<a href="/shop" class="btn ghost">خرید کنید</a>
	</div>
</section>

<section class="insta container">
	<div class="sheaf" aria-hidden="true"><Wheat height={70} tilt={-18} /><Wheat height={84} /><Wheat height={70} tilt={18} /></div>
	<p class="label">اینستاگرام</p>
	<a href="https://www.instagram.com/boutique_taranehh/" target="_blank" rel="noopener" class="handle">@boutique_taranehh</a>
</section>

<style>
	.hero {
		position: relative;
		height: calc(100svh - var(--header-h) - 36px);
		min-height: 480px;
		max-height: 920px;
		display: grid;
		grid-template-columns: 1fr 1fr;
		background: linear-gradient(170deg, var(--paper-2), var(--wheat-soft));
		overflow: hidden;
	}
	.panel {
		position: relative;
		overflow: hidden;
	}
	.panel:only-of-type {
		grid-column: 1 / -1;
	}
	.hero.has-media::after {
		content: '';
		position: absolute;
		inset: 0;
		pointer-events: none;
		background: linear-gradient(to top, rgba(0, 0, 0, 0.38), transparent 40%);
	}
	.hero-text {
		position: absolute;
		inset-inline: 0;
		bottom: 0;
		z-index: 1;
		text-align: center;
		padding-bottom: 64px;
		display: grid;
		justify-items: center;
		gap: 6px;
	}
	.hero:not(.has-media) .hero-text {
		top: 0;
		align-content: center;
	}
	.hero.has-media .hero-text {
		color: #fff;
	}
	.hero.has-media .hero-text a {
		pointer-events: auto;
	}
	.kicker {
		margin: 0;
		font-size: 13px;
		letter-spacing: 0.06em;
	}
	h1 {
		font-size: clamp(36px, 6vw, 64px);
	}
	.cats {
		display: flex;
		justify-content: center;
		flex-wrap: wrap;
		gap: 8px 36px;
		padding-top: 40px;
		padding-bottom: 8px;
	}
	.cats a {
		font-family: var(--font-display);
		font-size: 19px;
		padding: 4px 0;
		border-bottom: 1px solid transparent;
		transition: border-color 0.2s;
	}
	.cats a:hover {
		border-bottom-color: var(--ink);
	}
	.section {
		padding-top: 72px;
	}
	.section-head {
		display: flex;
		justify-content: space-between;
		align-items: baseline;
		margin-bottom: 28px;
	}
	h2 {
		font-size: clamp(24px, 3vw, 32px);
	}
	.section-head h2 {
		display: flex;
		align-items: center;
		gap: 10px;
	}
	.sheaf {
		display: flex;
		justify-content: center;
		align-items: flex-end;
		gap: 0;
		margin-bottom: 14px;
	}
	.small {
		font-size: 13px;
	}
	.grid {
		display: grid;
		grid-template-columns: repeat(4, 1fr);
		gap: 40px 20px;
	}
	.story {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: clamp(24px, 6vw, 96px);
		align-items: center;
		padding-top: 120px;
	}
	.story-media {
		aspect-ratio: 4 / 5;
		overflow: hidden;
	}
	.story-text {
		display: grid;
		gap: 18px;
		justify-items: start;
		max-width: 460px;
	}
	.story-text p {
		margin: 0;
	}
	.insta {
		text-align: center;
		padding-top: 120px;
		display: grid;
		gap: 6px;
	}
	.insta .label {
		margin: 0;
	}
	.handle {
		font-family: var(--font-display);
		font-size: clamp(22px, 3.4vw, 36px);
		direction: ltr;
	}
	@media (max-width: 1000px) {
		.grid {
			grid-template-columns: repeat(2, 1fr);
			gap: 32px 12px;
		}
	}
	@media (max-width: 760px) {
		.hero {
			grid-template-columns: 1fr;
		}
		.panel.second {
			display: none;
		}
		.story {
			grid-template-columns: 1fr;
			padding-top: 72px;
		}
	}
</style>
