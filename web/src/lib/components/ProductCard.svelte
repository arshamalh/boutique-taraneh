<script lang="ts">
	import type { Product } from '$lib/api';
	import { toman } from '$lib/format';
	import MediaView from './MediaView.svelte';

	let { product, eager = false }: { product: Product; eager?: boolean } = $props();

	const first = $derived(product.media[0]);
	const second = $derived(product.media[1]);
	const poster = $derived(product.media.find((m) => m.kind === 'image')?.url ?? '');
	let hovering = $state(false);
	let videoEl: HTMLDivElement | undefined = $state();

	// Reels: play on hover (desktop) — on phones the first frame shows.
	$effect(() => {
		const v = videoEl?.querySelector('video');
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
	<div class="frame" bind:this={videoEl}>
		<div class="layer"><MediaView media={first} alt={product.name} {eager} {poster} /></div>
		{#if second && first?.kind !== 'video'}
			<div class="layer hover"><MediaView media={second} alt={product.name} /></div>
		{/if}
		{#if product.price > 0 && !product.in_stock}
			<span class="badge">ناموجود</span>
		{:else if product.compare_at_price && product.compare_at_price > product.price}
			<span class="badge sale">حراج</span>
		{/if}
	</div>
	<div class="meta">
		<h3>{product.name}</h3>
		<p class="price">
			{#if product.compare_at_price && product.compare_at_price > product.price}
				<s>{toman(product.compare_at_price)}</s>
			{/if}
			{product.price ? toman(product.price) : 'به‌زودی'}
		</p>
	</div>
</a>

<style>
	.card {
		display: block;
	}
	.frame {
		position: relative;
		aspect-ratio: 4 / 5;
		overflow: hidden;
		background: var(--paper-2);
	}
	.layer {
		position: absolute;
		inset: 0;
		transition:
			opacity 0.5s ease,
			transform 1.2s ease;
	}
	.layer.hover {
		opacity: 0;
	}
	.card:hover .layer.hover {
		opacity: 1;
	}
	.card:hover .layer:first-child {
		transform: scale(1.02);
	}
	.badge {
		position: absolute;
		top: 12px;
		inset-inline-start: 12px;
		background: var(--paper);
		font-size: 11px;
		padding: 2px 10px;
	}
	.badge.sale {
		background: var(--accent);
	}
	.meta {
		padding: 14px 2px 0;
		text-align: center;
	}
	h3 {
		font-family: var(--font-body);
		font-size: 14px;
		font-weight: 400;
	}
	.price {
		margin: 2px 0 0;
		font-size: 13px;
		color: var(--ink-2);
	}
	s {
		margin-inline-end: 6px;
		opacity: 0.6;
	}
</style>
