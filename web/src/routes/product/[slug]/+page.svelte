<script lang="ts">
	import { page } from '$app/state';
	import { api, ApiError, type Product, type Variant } from '$lib/api';
	import { cart } from '$lib/state.svelte';
	import { colorHex, faNum, toman } from '$lib/format';
	import { reveal, cardFrom } from '$lib/reveal';
	import MediaView from '$lib/components/MediaView.svelte';
	import ProductCard from '$lib/components/ProductCard.svelte';
	import Wheat from '$lib/components/Wheat.svelte';

	let product = $state<Product | null>(null);
	let related = $state<Product[]>([]);
	let notFound = $state(false);
	let error = $state('');
	let size = $state('');
	let color = $state('');
	let shown = $state(0);
	let qty = $state(1);

	$effect(() => {
		const slug = page.params.slug;
		product = null;
		related = [];
		notFound = false;
		error = '';
		shown = 0;
		qty = 1;
		api.product(slug!)
			.then((p) => {
				product = p;
				const first = p.variants.find((v) => v.stock > 0) ?? p.variants[0];
				size = first?.size ?? '';
				color = first?.color ?? '';
				api.products({ category: p.category_slug, limit: 5 })
					.then((r) => (related = r.items.filter((x) => x.id !== p.id).slice(0, 4)))
					.catch(() => {});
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
	const canAdd = $derived(purchasable && !!variant && variant.stock > 0);
	const available = (s: string, c: string) => product?.variants.some((v) => v.size === s && v.color === c && v.stock > 0);
	const poster = $derived(product?.media.find((x) => x.kind === 'image')?.url);
	const current = $derived(product?.media[shown]);

	function pickColor(c: string) {
		color = c;
		// keep the size if it exists in this colour, else jump to one that does
		if (!product?.variants.some((v) => v.color === c && v.size === size)) {
			size = product?.variants.find((v) => v.color === c)?.size ?? '';
		}
		qty = 1;
	}

	function add() {
		if (product && variant && canAdd) cart.add(product, variant, qty);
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
	<div class="container layout">
		<div class="gallery" use:reveal={'r'}>
			<div class="stage">
				{#key shown}
					<div class="shot">
						<MediaView
							media={current}
							alt={product.name}
							autoplay={current?.kind === 'video'}
							controls={current?.kind === 'video'}
							eager
							{poster}
						/>
					</div>
				{/key}
				{#if product.media.length > 1}
					<div class="thumbs glass" role="group" aria-label="تصاویر محصول">
						{#each product.media as m, i (m.id)}
							<button class="thumb" class:on={i === shown} aria-label="نمای {faNum(i + 1)}" aria-pressed={i === shown} onclick={() => (shown = i)}>
								{#if m.kind === 'video'}
									{#if m.poster_url || poster}<img src={m.poster_url || poster} alt="" />{/if}
									<span class="play" aria-hidden="true"><svg viewBox="0 0 24 24"><path d="M8 5v14l11-7z" /></svg></span>
								{:else}
									<img src={m.url} alt="" loading="lazy" />
								{/if}
							</button>
						{/each}
					</div>
					<span class="counter glass">{faNum(shown + 1)} / {faNum(product.media.length)}</span>
				{/if}
			</div>
		</div>

		<aside class="info glass" use:reveal={{ from: 'l', delay: 0.15 }}>
			<nav class="crumbs label" aria-label="مسیر">
				<a href="/shop">فروشگاه</a>
				{#if product.category_slug}
					<span aria-hidden="true">/</span><a href="/shop/{product.category_slug}">{product.category_name}</a>
				{/if}
			</nav>
			<h1>{product.name}</h1>
			<p class="price">
				{#if product.compare_at_price && product.compare_at_price > product.price}
					<s>{toman(product.compare_at_price)}</s>
				{/if}
				{purchasable ? toman(product.price) : 'قیمت به‌زودی اعلام می‌شود'}
			</p>

			{#if product.description}
				<p class="desc">{product.description}</p>
			{/if}

			{#if colors.length}
				<div class="option">
					<p class="label">رنگ: <span class="current">{color}</span></p>
					<div class="choices">
						{#each colors as c}
							{@const hex = colorHex(c)}
							{#if hex}
								<button class="swatch" class:selected={c === color} style="--c: {hex}" aria-label={c} aria-pressed={c === color} title={c} onclick={() => pickColor(c)}></button>
							{:else}
								<button class="choice" class:selected={c === color} aria-pressed={c === color} onclick={() => pickColor(c)}>{c}</button>
							{/if}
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
								aria-pressed={s === size}
								disabled={!exists}
								onclick={() => ((size = s), (qty = 1))}>{s}</button
							>
						{/each}
					</div>
				</div>
			{/if}

			<div class="buy">
				{#if canAdd}
					<div class="qty glass">
						<button aria-label="کم کردن" disabled={qty <= 1} onclick={() => qty--}>−</button>
						<span aria-live="polite">{faNum(qty)}</span>
						<button aria-label="زیاد کردن" disabled={qty >= (variant?.stock ?? 1)} onclick={() => qty++}>+</button>
					</div>
				{/if}
				<button class="btn add" disabled={!canAdd} onclick={add}>
					{#if !purchasable}
						به‌زودی
					{:else if !variant || variant.stock <= 0}
						ناموجود
					{:else}
						<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M5 8h14l-1.2 12H6.2z" /><path d="M9 8V6a3 3 0 0 1 6 0v2" /></svg>
						افزودن به سبد
					{/if}
				</button>
			</div>
			{#if variant && variant.stock > 0 && variant.stock <= 3 && purchasable}
				<p class="muted small">فقط {faNum(variant.stock)} عدد باقی مانده</p>
			{/if}

			<div class="perks leather">
				<span class="stitch"></span>
				<ul>
				<li>
					<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M3 7h11v9H3zM14 10h4l3 3v3h-7" /><circle cx="7" cy="17" r="1.8" /><circle cx="17" cy="17" r="1.8" /></svg>
					ارسال از اراک به سراسر ایران
				</li>
				<li>
					<svg viewBox="0 0 24 24" aria-hidden="true"><path d="m12 3 2.6 5.6 6 .7-4.5 4.1 1.2 6L12 16.4 6.7 19.4l1.2-6L3.4 9.3l6-.7z" /></svg>
					جنس بی‌کیفیت نداریم
				</li>
				<li>
					<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M21 12a8 8 0 0 1-11.6 7.1L4 20l1-4.6A8 8 0 1 1 21 12Z" /></svg>
					<span>پاسخگویی در اینستاگرام <a class="link ltr" href="https://www.instagram.com/boutique_taranehh/" target="_blank" rel="noopener">@boutique_taranehh</a></span>
				</li>
				</ul>
			</div>
		</aside>
	</div>

	{#if related.length}
		<section class="container related">
			<div class="head" use:reveal={'r'}>
				<Wheat height={50} sway={5} />
				<h2>شاید بپسندید</h2>
			</div>
			<div class="grid">
				{#each related as p, i (p.id)}
					<div use:reveal={{ from: cardFrom(i), delay: i * 0.12 }}><ProductCard product={p} /></div>
				{/each}
			</div>
		</section>
	{/if}
{:else}
	<div class="container layout" aria-busy="true">
		<div class="gallery"><div class="stage"><div class="shot"><MediaView /></div></div></div>
	</div>
{/if}

<style>
	svg {
		width: 18px;
		height: 18px;
		fill: none;
		stroke: currentColor;
		stroke-width: 1.5;
		flex: none;
	}
	.layout {
		display: grid;
		grid-template-columns: minmax(0, 7fr) minmax(340px, 5fr);
		gap: clamp(24px, 3vw, 40px);
		align-items: start;
		padding-top: 28px;
	}
	.stage {
		position: relative;
		aspect-ratio: 4 / 5;
		max-height: calc(100svh - 120px);
		margin-inline: auto;
		border-radius: var(--r-lg);
		overflow: hidden;
		background: var(--paper-2);
	}
	.shot {
		position: absolute;
		inset: 0;
		animation: img-in 0.8s var(--ease);
	}
	@keyframes img-in {
		from {
			opacity: 0;
			transform: scale(1.04) translateX(30px);
			filter: blur(8px);
		}
	}
	.thumbs {
		position: absolute;
		top: 18px;
		inset-inline-start: 18px;
		padding: 8px;
		border-radius: 22px;
		display: grid;
		gap: 8px;
		max-height: calc(100% - 36px);
		overflow-y: auto;
		scrollbar-width: none;
	}
	.thumb {
		position: relative;
		width: 64px;
		height: 80px;
		padding: 0;
		border-radius: 14px;
		overflow: hidden;
		background: var(--paper-2);
		border: 2px solid transparent;
		opacity: 0.72;
		cursor: pointer;
		transition:
			transform 0.35s var(--ease),
			opacity 0.2s,
			border-color 0.2s;
	}
	.thumb:hover {
		transform: translateX(-6px);
		opacity: 1;
	}
	.thumb.on {
		border-color: var(--ink);
		opacity: 1;
	}
	.thumb img {
		width: 100%;
		height: 100%;
		object-fit: cover;
	}
	.play {
		position: absolute;
		inset: 0;
		display: grid;
		place-items: center;
		color: #fff;
	}
	.play svg {
		fill: currentColor;
		stroke: none;
		filter: drop-shadow(0 1px 3px rgba(0, 0, 0, 0.5));
	}
	.counter {
		position: absolute;
		bottom: 18px;
		inset-inline-end: 18px;
		padding: 4px 14px;
		border-radius: 999px;
		font-size: 13px;
	}
	.info {
		position: sticky;
		top: calc(var(--header-h) + 32px);
		border-radius: var(--r-lg);
		padding: clamp(24px, 3vw, 40px);
		display: grid;
		gap: 22px;
	}
	.crumbs {
		display: flex;
		gap: 8px;
		margin: 0;
	}
	h1 {
		font-size: clamp(28px, 2.8vw, 40px);
		font-weight: 300;
	}
	.price {
		margin: -12px 0 0;
		font-size: 21px;
		font-weight: 400;
	}
	s {
		color: var(--ink-2);
		margin-inline-end: 8px;
		font-size: 15px;
		font-weight: 300;
	}
	.desc {
		margin: 0;
		white-space: pre-line;
		color: #3e372f;
	}
	.option {
		display: grid;
		gap: 10px;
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
		gap: 10px;
	}
	.swatch {
		width: 44px;
		height: 44px;
		border-radius: 50%;
		background: var(--c);
		border: 3px solid #fbf6ec;
		box-shadow:
			0 0 0 1px rgba(26, 22, 18, 0.2),
			0 6px 14px -6px rgba(0, 0, 0, 0.4);
		cursor: pointer;
		transition:
			transform 0.3s cubic-bezier(0.3, 1.6, 0.5, 1),
			box-shadow 0.2s;
	}
	.swatch:hover {
		transform: scale(1.12);
	}
	.swatch.selected {
		box-shadow:
			0 0 0 2px var(--ink),
			0 6px 14px -6px rgba(0, 0, 0, 0.4);
	}
	.choice {
		min-width: 52px;
		min-height: 44px;
		padding: 0 20px;
		border: 1px solid rgba(26, 22, 18, 0.2);
		border-radius: 999px;
		background: rgba(255, 252, 246, 0.6);
		cursor: pointer;
		font-size: 14px;
		transition:
			background 0.2s,
			color 0.2s,
			border-color 0.2s;
	}
	.choice:hover:not(:disabled) {
		border-color: var(--ink);
	}
	.choice.selected {
		background: var(--ink);
		border-color: var(--ink);
		color: #f7efe1;
	}
	.choice.soldout {
		text-decoration: line-through;
	}
	.choice:disabled {
		opacity: 0.3;
		cursor: not-allowed;
	}
	.buy {
		display: flex;
		gap: 12px;
	}
	.qty {
		display: flex;
		align-items: center;
		border-radius: 999px;
		padding: 4px;
	}
	.qty button {
		width: 44px;
		height: 44px;
		border-radius: 50%;
		border: 0;
		background: transparent;
		font-size: 20px;
		cursor: pointer;
	}
	.qty button:disabled {
		opacity: 0.3;
		cursor: default;
	}
	.qty span {
		min-width: 24px;
		text-align: center;
		font-weight: 400;
	}
	.add {
		flex: 1;
		min-height: 54px;
	}
	.small {
		font-size: 13px;
		margin: -12px 0 0;
	}
	.perks {
		position: relative;
		padding: 20px 24px;
		border-radius: 22px;
	}
	.perks ul {
		position: relative;
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		gap: 10px;
		font-size: 14px;
	}
	.perks li {
		position: relative;
		display: flex;
		align-items: center;
		gap: 12px;
	}
	.perks svg {
		width: 22px;
		height: 22px;
		stroke: var(--accent);
	}
	.related {
		padding-top: 96px;
	}
	.head {
		display: flex;
		align-items: flex-end;
		gap: 12px;
		margin-bottom: 24px;
	}
	h2 {
		font-size: clamp(28px, 3vw, 36px);
	}
	.grid {
		display: grid;
		grid-template-columns: repeat(4, minmax(0, 1fr));
		gap: 24px;
	}
	.empty {
		padding: 120px var(--gutter);
		display: grid;
		gap: 20px;
		justify-items: start;
	}
	@media (max-width: 900px) {
		.layout {
			grid-template-columns: 1fr;
			padding-top: 16px;
		}
		.stage {
			max-height: none;
		}
		.thumbs {
			top: auto;
			bottom: 12px;
			inset-inline-start: 12px;
			display: flex;
			max-width: calc(100% - 100px);
			overflow-x: auto;
		}
		.thumb {
			width: 48px;
			height: 60px;
			flex: none;
		}
		.thumb:hover {
			transform: none;
		}
		.counter {
			top: 12px;
			bottom: auto;
			inset-inline-end: 12px;
		}
		.info {
			position: static;
		}
		.grid {
			grid-template-columns: repeat(2, minmax(0, 1fr));
			gap: 24px 12px;
		}
	}
</style>
