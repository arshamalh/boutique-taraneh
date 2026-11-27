<script lang="ts">
	import { page } from '$app/state';
	import { api, ApiError, type Product, type Variant } from '$lib/api';
	import { cart } from '$lib/state.svelte';
	import { toman } from '$lib/format';
	import MediaView from '$lib/components/MediaView.svelte';
	import Wheat from '$lib/components/Wheat.svelte';

	let product = $state<Product | null>(null);
	let notFound = $state(false);
	let error = $state('');
	let size = $state('');
	let color = $state('');

	$effect(() => {
		const slug = page.params.slug;
		product = null;
		notFound = false;
		error = '';
		api.product(slug!)
			.then((p) => {
				product = p;
				const first = p.variants.find((v) => v.stock > 0) ?? p.variants[0];
				size = first?.size ?? '';
				color = first?.color ?? '';
			})
			.catch((e) => {
				if (e instanceof ApiError && e.status === 404) notFound = true;
				else error = e.message;
			});
	});

	const sizes = $derived([...new Set(product?.variants.map((v) => v.size).filter(Boolean) ?? [])]);
	const colors = $derived([...new Set(product?.variants.map((v) => v.color).filter(Boolean) ?? [])]);
	const variant = $derived<Variant | undefined>(product?.variants.find((v) => v.size === size && v.color === color));
	const purchasable = $derived(!!product && product.price > 0);
	const available = (s: string, c: string) => product?.variants.some((v) => v.size === s && v.color === c && v.stock > 0);

	function pickColor(c: string) {
		color = c;
		// keep the size if it exists in this colour, else jump to one that does
		if (!product?.variants.some((v) => v.color === c && v.size === size)) {
			size = product?.variants.find((v) => v.color === c)?.size ?? '';
		}
	}

	function add() {
		if (product && variant && variant.stock > 0) cart.add(product, variant);
	}
</script>

<svelte:head><title>{product ? `${product.name} — بوتیک ترانه` : 'بوتیک ترانه'}</title></svelte:head>

{#if notFound}
	<section class="container empty">
		<h1>این محصول پیدا نشد</h1>
		<a href="/shop" class="btn ghost">بازگشت به فروشگاه</a>
	</section>
{:else if error}
	<section class="container empty"><p class="error">{error}</p></section>
{:else if product}
	<div class="layout">
		<div class="gallery">
			{#if product.media.length === 0}
				<div class="shot"><MediaView alt={product.name} /></div>
			{/if}
			{#each product.media as m, i (m.id)}
				<div class="shot"><MediaView
						media={m}
						alt={product.name}
						autoplay={m.kind === 'video'}
						eager={i === 0}
						poster={product.media.find((x) => x.kind === 'image')?.url}
					/></div>
			{/each}
		</div>

		<aside class="info">
			<div class="sticky">
				<nav class="crumbs label">
					<a href="/shop">فروشگاه</a>
					{#if product.category_slug}
						<span>/</span><a href="/shop/{product.category_slug}">{product.category_name}</a>
					{/if}
				</nav>
				<h1>{product.name}</h1>
				<p class="price">
					{#if product.compare_at_price && product.compare_at_price > product.price}
						<s>{toman(product.compare_at_price)}</s>
					{/if}
					{purchasable ? toman(product.price) : 'قیمت به‌زودی اعلام می‌شود'}
				</p>

				{#if colors.length}
					<div class="option">
						<p class="label">رنگ: <span class="current">{color}</span></p>
						<div class="choices">
							{#each colors as c}
								<button class="choice" class:selected={c === color} onclick={() => pickColor(c)}>{c}</button>
							{/each}
						</div>
					</div>
				{/if}

				{#if sizes.length}
					<div class="option">
						<p class="label">سایز</p>
						<div class="choices">
							{#each sizes as s}
								{@const exists = product.variants.some((v) => v.size === s && v.color === color)}
								<button
									class="choice"
									class:selected={s === size}
									class:soldout={!available(s, color)}
									disabled={!exists}
									onclick={() => (size = s)}>{s}</button
								>
							{/each}
						</div>
					</div>
				{/if}

				<button class="btn block add" disabled={!purchasable || !variant || variant.stock <= 0} onclick={add}>
					{#if !purchasable}
						به‌زودی
					{:else if !variant || variant.stock <= 0}
						ناموجود
					{:else}
						افزودن به سبد خرید
					{/if}
				</button>
				{#if variant && variant.stock > 0 && variant.stock <= 3 && purchasable}
					<p class="muted small">فقط {variant.stock} عدد باقی مانده</p>
				{/if}

				{#if product.description}
					<div class="desc">{product.description}</div>
				{/if}

				<ul class="perks">
					<li><Wheat height={22} /> ارسال از اراک به سراسر ایران</li>
					<li><Wheat height={22} /> جنس بی‌کیفیت نداریم</li>
					<li><Wheat height={22} /> پاسخگویی در اینستاگرام <a class="link" href="https://www.instagram.com/boutique_taranehh/" target="_blank" rel="noopener">‎@boutique_taranehh</a></li>
				</ul>
			</div>
		</aside>
	</div>
{:else}
	<div class="layout loading" aria-busy="true">
		<div class="gallery"><div class="shot"><MediaView /></div></div>
	</div>
{/if}

<style>
	.layout {
		display: grid;
		grid-template-columns: minmax(0, 1.35fr) minmax(320px, 1fr);
		gap: clamp(24px, 4vw, 72px);
		max-width: var(--max);
		margin: 0 auto;
		padding: 0 var(--gutter) 0 0;
	}
	.gallery {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 4px;
	}
	.shot {
		aspect-ratio: 4 / 5;
		background: var(--paper-2);
		overflow: hidden;
	}
	.shot:first-child {
		grid-column: 1 / -1;
	}
	.sticky {
		position: sticky;
		top: calc(var(--header-h) + 32px);
		padding: 48px 0 32px;
		display: grid;
		gap: 18px;
		max-width: 440px;
	}
	.crumbs {
		display: flex;
		gap: 8px;
	}
	h1 {
		font-size: clamp(26px, 2.6vw, 34px);
	}
	.price {
		margin: -10px 0 0;
		font-size: 16px;
	}
	s {
		color: var(--ink-2);
		margin-inline-end: 8px;
		font-size: 14px;
	}
	.option {
		display: grid;
		gap: 8px;
	}
	.option .label {
		margin: 0;
	}
	.current {
		color: var(--ink);
	}
	.choices {
		display: flex;
		flex-wrap: wrap;
		gap: 8px;
	}
	.choice {
		min-width: 48px;
		min-height: 40px;
		padding: 0 14px;
		border: 1px solid var(--line);
		background: transparent;
		cursor: pointer;
		font-size: 13px;
		transition: border-color 0.2s;
	}
	.choice:hover:not(:disabled),
	.choice.selected {
		border-color: var(--ink);
	}
	.choice.soldout {
		color: var(--ink-2);
		text-decoration: line-through;
	}
	.choice:disabled {
		opacity: 0.3;
		cursor: not-allowed;
	}
	.add {
		margin-top: 6px;
	}
	.small {
		font-size: 12px;
		margin: -10px 0 0;
	}
	.desc {
		white-space: pre-line;
		border-top: 1px solid var(--line);
		padding-top: 18px;
		font-size: 14px;
	}
	.perks {
		list-style: none;
		padding: 18px 0 0;
		margin: 0;
		border-top: 1px solid var(--line);
		display: grid;
		gap: 8px;
		font-size: 13px;
		color: var(--ink-2);
	}
	.perks li {
		display: flex;
		align-items: center;
		gap: 8px;
	}
	.empty {
		padding: 120px var(--gutter);
		display: grid;
		gap: 20px;
		justify-items: start;
	}
	@media (max-width: 860px) {
		.layout {
			grid-template-columns: 1fr;
			padding: 0;
		}
		.gallery {
			grid-template-columns: 1fr;
		}
		.sticky {
			position: static;
			padding: 28px var(--gutter);
			max-width: none;
		}
	}
</style>
