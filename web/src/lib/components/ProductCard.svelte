<script lang="ts">
	import type { Product } from '$lib/api';
	import { faNum, toman } from '$lib/format';
	import MediaView from './MediaView.svelte';

	let { product, eager = false }: { product: Product; eager?: boolean } = $props();

	const first = $derived(product.media[0]);
	const second = $derived(product.media[1]);
	const poster = $derived(product.media.find((m) => m.kind === 'image')?.url ?? '');
	const onSale = $derived(!!product.compare_at_price && product.compare_at_price > product.price);
	const colors = $derived(new Set(product.variants.map((v) => v.color).filter(Boolean)).size);
	let hovering = $state(false);
	let frame: HTMLDivElement | undefined = $state();

	// Reels: play on hover (desktop) — on phones the first frame shows.
	$effect(() => {
		const v = frame?.querySelector('video');
		if (!v) return;
		if (hovering) v.play().catch(() => {});
		else v.pause();
	});
</script>

<a
	href="/product/{product.slug}"
	class="card"
	onmouseenter={() => (hovering = true)}
	onmouseleave={() => (hovering = false)}
>
	<div class="frame" bind:this={frame}>
		<div class="layer zoom"><MediaView media={first} alt={product.name} {eager} {poster} /></div>
		{#if second && first?.kind !== 'video'}
			<div class="layer swap"><MediaView media={second} alt="" /></div>
		{/if}
		{#if product.price > 0 && !product.in_stock}
			<span class="badge glass">ناموجود</span>
		{:else if onSale}
			<span class="badge sale">حراج</span>
		{:else if first?.kind === 'video'}
			<span class="badge glass-dark">
				<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M8 5v14l11-7z" /></svg>ویدیو
			</span>
		{/if}
		<div class="chip glass">
			<h3>{product.name}</h3>
		</div>
	</div>
	<p class="meta">
		{#if onSale}<s>{toman(product.compare_at_price!)}</s>{/if}
		<span class="price">{product.price ? toman(product.price) : 'قیمت به‌زودی'}</span>
		{#if colors > 1}<span class="muted"> · {faNum(colors)} رنگ</span>{/if}
	</p>
</a>

<style>
	.card {
		display: block;
		transition: transform 0.6s var(--ease);
	}
	.card:hover {
		transform: perspective(1000px) translateY(-10px) rotateX(4deg) rotateY(-5deg);
	}
	.frame {
		position: relative;
		aspect-ratio: 4 / 5;
		border-radius: var(--r-md);
		overflow: hidden;
		background: var(--paper-2);
		box-shadow: 0 24px 50px -34px rgba(70, 45, 20, 0.5);
	}
	.layer {
		position: absolute;
		inset: 0;
	}
	.zoom {
		transition: transform 1.4s var(--ease);
	}
	.card:hover .zoom {
		transform: scale(1.07);
	}
	.swap {
		opacity: 0;
		transition: opacity 0.6s ease;
	}
	.card:hover .swap {
		opacity: 1;
	}
	.badge {
		position: absolute;
		top: 14px;
		inset-inline-start: 14px;
		padding: 2px 12px;
		border-radius: 999px;
		font-size: 12px;
		display: flex;
		align-items: center;
		gap: 6px;
	}
	.badge svg {
		width: 10px;
		height: 10px;
		fill: currentColor;
	}
	.badge.sale {
		background: var(--accent);
		font-weight: 500;
	}
	.chip {
		position: absolute;
		inset: auto 12px 12px;
		padding: 10px 16px;
		border-radius: var(--r-sm);
		transition: transform 0.6s var(--ease);
	}
	.card:hover .chip {
		transform: translateY(-6px);
	}
	h3 {
		font-family: var(--font-body);
		font-size: 14px;
		font-weight: 400;
		line-height: 1.6;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.meta {
		margin: 12px 4px 0;
		font-size: 14px;
	}
	.price {
		font-weight: 400;
	}
	s {
		margin-inline-end: 6px;
		color: var(--ink-2);
	}
	@media (hover: none) {
		.card:hover {
			transform: none;
		}
	}
</style>
