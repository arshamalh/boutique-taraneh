<script lang="ts">
	import { onMount } from 'svelte';
	import { api, type Media, type Product } from '$lib/api';
	import { catalog } from '$lib/state.svelte';
	import { reveal, cardFrom } from '$lib/reveal';
	import ProductCard from '$lib/components/ProductCard.svelte';
	import MediaView from '$lib/components/MediaView.svelte';
	import Marquee from '$lib/components/Marquee.svelte';
	import Wheat from '$lib/components/Wheat.svelte';

	const IG = 'https://www.instagram.com/boutique_taranehh/';

	let latest = $state<Product[]>([]);
	let featured = $state<Product[]>([]);
	let loaded = $state(false);

	onMount(async () => {
		try {
			const [l, f] = await Promise.all([api.products({ limit: 12 }), api.products({ featured: true, limit: 4 })]);
			latest = l.items;
			featured = f.items;
		} catch {
			/* sections stay empty */
		} finally {
			loaded = true;
		}
	});

	const pool = $derived([...featured, ...latest.filter((p) => !featured.some((f) => f.id === p.id))].filter((p) => p.media.length));
	const image = (p?: Product) => p?.media.find((m) => m.kind === 'image');
	const pick = (p?: Product, kind?: 'video' | 'image'): Media | undefined => (kind && p?.media.find((m) => m.kind === kind)) || p?.media[0];

	// Hero: a reel (if any) in the big panel, two photos stacked beside it.
	const heroA = $derived(pool.find((p) => p.media.some((m) => m.kind === 'video')) ?? pool[0]);
	const side = $derived(pool.filter((p) => p !== heroA && image(p)).slice(0, 2));

	// One tile per category that has a photo among the loaded products.
	const tiles = $derived(
		catalog.categories
			.map((c) => ({ c, p: pool.find((p) => p.category_slug === c.slug && image(p)) }))
			.filter((t) => t.p)
			.slice(0, 3)
	);
	const story = $derived(pool.find((p) => image(p) && !side.includes(p) && p !== heroA) ?? side[0]);
	const insta = $derived(pool.filter((p) => image(p)).slice(-4));
</script>

<svelte:head><title>بوتیک ترانه — پوشاک زنانه، مردانه و بچگانه</title></svelte:head>

<section class="hero container" class:solo={side.length === 0}>
	<div class="panel main" use:reveal={'r'}>
		{#if heroA}
			<a href="/product/{heroA.slug}" class="fill" aria-label={heroA.name}>
				<MediaView media={pick(heroA, 'video')} alt={heroA.name} autoplay eager poster={image(heroA)?.url} />
			</a>
			{#if heroA.media.some((m) => m.kind === 'video')}
				<span class="live glass-dark"><span class="dot"></span>ریلز تازه</span>
			{/if}
		{/if}
	</div>
	{#each side as p, i (p.id)}
		<a href="/product/{p.slug}" class="panel side tile" class:tall={side.length === 1} use:reveal={{ from: i ? 'b' : 't', delay: 0.2 + i * 0.15 }}>
			<div class="fill zoom"><MediaView media={image(p)} alt={p.name} eager /></div>
			<span class="cap glass" class:float={i === 0}>
				{p.name}
				<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M19 12H5m6-6-6 6 6 6" /></svg>
			</span>
		</a>
	{/each}

	<div class="hero-card glass" use:reveal={{ from: 'blur', delay: 0.5 }}>
		<div class="stalks" aria-hidden="true">
			<Wheat height={76} sway={5} tilt={-4} /><Wheat height={92} sway={6.5} /><Wheat height={66} sway={4.2} tilt={6} />
		</div>
		<p class="label">بوتیک ترانه · از دیار اراک</p>
		<h1>مجموعه تازه</h1>
		<p class="lead">پوشاک زنانه، مردانه و بچگانه، تک‌تک انتخاب‌شده و با دقت بسته‌بندی‌شده برای هر شهری که باشید.</p>
		<div class="actions">
			<a href="/shop" class="btn">
				مشاهده مجموعه
				<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M19 12H5m6-6-6 6 6 6" /></svg>
			</a>
			<a href={IG} target="_blank" rel="noopener" class="btn ghost">اینستاگرام</a>
		</div>
	</div>
</section>

{#if catalog.categories.length}
	<section class="rails" aria-label="دسته‌بندی‌ها">
		<Marquee duration={40} label="دسته‌بندی‌ها">
			{#each catalog.categories as c, i (c.id)}
				<a href="/shop/{c.slug}" class="rail-pill {i === 3 ? 'leather' : 'glass'}">{c.name}</a>
			{/each}
		</Marquee>
		<div aria-hidden="true">
			<Marquee reverse duration={48} gap={48}>
				<span class="outline">Taraneh Boutique</span><span class="outline">✦</span><span class="outline">Arak</span><span class="outline">✦</span>
			</Marquee>
		</div>
	</section>
{/if}

<section class="container section">
	<div class="section-head">
		<div class="title" use:reveal={'r'}>
			<Wheat height={58} sway={5} />
			<div>
				<p class="eyebrow">New in</p>
				<h2>تازه‌ها</h2>
			</div>
		</div>
		<nav class="chips" use:reveal={'l'} aria-label="دسته‌ها">
			<a href="/shop" class="pill active">همه</a>
			{#each catalog.categories.slice(0, 3) as c (c.id)}
				<a href="/shop/{c.slug}" class="pill glass">{c.name}</a>
			{/each}
		</nav>
	</div>
	{#if latest.length}
		<div class="grid">
			{#each latest.slice(0, 8) as p, i (p.id)}
				<div use:reveal={{ from: cardFrom(i), delay: (i % 4) * 0.12 }}>
					<ProductCard product={p} eager={i < 4} />
				</div>
			{/each}
		</div>
	{:else if loaded}
		<p class="muted">محصولات به‌زودی اینجا قرار می‌گیرند.</p>
	{/if}
</section>

{#if tiles.length}
	<section class="container bento" class:three={tiles.length === 3}>
		{#each tiles as t, i (t.c.id)}
			<a href="/shop/{t.c.slug}" class="tile" use:reveal={{ from: (['r', 't', 'l'] as const)[i], delay: i * 0.15 }}>
				<div class="fill zoom"><MediaView media={image(t.p)} alt={t.c.name} /></div>
				<span class="cap glass">{t.c.name}</span>
			</a>
		{/each}
	</section>
{/if}

<section class="container section">
	<div class="story leather" use:reveal={'l'}>
		<span class="stitch"></span>
		<div class="story-text">
			<svg class="emboss" width="72" height="72" viewBox="0 0 100 100" aria-hidden="true">
				<circle cx="50" cy="50" r="48" fill="none" stroke="#d9b27a" stroke-width="2" />
				<g transform="translate(18 14) scale(0.64)">
					<polygon fill="#5a2e18" stroke="#d9b27a" stroke-width="1.6" points="24,6 38,30 50,27 62,30 76,6 81,36 87,53 72,70 60,86 50,95 40,86 28,70 13,53 19,36" />
					<g fill="none" stroke="#b98d4f" stroke-width="1" stroke-linejoin="round">
						<polyline points="19,36 31,33 50,27 69,33 81,36" />
						<polyline points="13,53 31,33 41,50 50,27 59,50 69,33 87,53" />
						<polyline points="28,70 50,62 72,70" />
						<polyline points="40,86 50,62 60,86" />
					</g>
				</g>
			</svg>
			<p class="story-label">درباره ما</p>
			<h2>از دیار اراک،<br />برای تمام ایران</h2>
			<p class="story-body">
				بوتیک ترانه انواع پوشاک زنانه، مردانه و بچگانه را با تنوع بالا گرد هم آورده است. هر تکه را خودمان انتخاب
				می‌کنیم و جنس بی‌کیفیت نداریم. سفارش شما با دقت بسته‌بندی و به هر شهری که باشید ارسال می‌شود.
			</p>
			<ul class="perks">
				<li class="glass-dark">
					<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M3 7h11v9H3zM14 10h4l3 3v3h-7" /><circle cx="7" cy="17" r="1.8" /><circle cx="17" cy="17" r="1.8" /></svg>
					ارسال به سراسر ایران
				</li>
				<li class="glass-dark">
					<svg viewBox="0 0 24 24" aria-hidden="true"><path d="m12 3 2.6 5.6 6 .7-4.5 4.1 1.2 6L12 16.4 6.7 19.4l1.2-6L3.4 9.3l6-.7z" /></svg>
					تک‌تک انتخاب‌شده
				</li>
				<li class="glass-dark">
					<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M4 8 12 4l8 4v8l-8 4-8-4z" /><path d="m4 8 8 4 8-4M12 12v8" /></svg>
					بسته‌بندی با دقت
				</li>
			</ul>
		</div>
		{#if story}
			<div class="story-media" use:reveal={{ from: 'r', delay: 0.25 }}>
				<div class="photo"><MediaView media={image(story)} alt={story.name} /></div>
				<span class="wheat-note glass float"><Wheat height={30} />گندم، امضای<br />هر عکس ما</span>
			</div>
		{/if}
	</div>
</section>

<section class="container section insta">
	<div class="sheaf" aria-hidden="true">
		<Wheat height={64} tilt={-14} sway={4.2} /><Wheat height={80} sway={5} /><Wheat height={64} tilt={14} sway={6.5} />
	</div>
	<p class="label">اینستاگرام</p>
	<a href={IG} target="_blank" rel="noopener" class="handle">@boutique_taranehh</a>
	{#if insta.length === 4}
		<div class="ig-grid">
			{#each insta as p, i (p.id)}
				<a href={IG} target="_blank" rel="noopener" class="ig" use:reveal={{ from: cardFrom(i), delay: i * 0.12 }}>
					<MediaView media={image(p)} alt={p.name} />
					<span class="ov glass-dark">مشاهده در اینستاگرام</span>
				</a>
			{/each}
		</div>
	{/if}
</section>

<style>
	svg {
		width: 16px;
		height: 16px;
		fill: none;
		stroke: currentColor;
		stroke-width: 1.6;
		flex: none;
	}
	.fill {
		position: absolute;
		inset: 0;
		display: block;
	}

	/* ---------- hero ---------- */
	.hero {
		position: relative;
		margin-top: 20px;
		display: grid;
		grid-template-columns: 7fr 5fr;
		grid-template-rows: minmax(0, 1.15fr) minmax(0, 1fr);
		gap: 16px;
		height: clamp(560px, calc(100svh - 150px), 860px);
	}
	.hero.solo {
		grid-template-columns: 1fr;
	}
	.panel {
		position: relative;
		border-radius: var(--r-lg);
		overflow: hidden;
		background: linear-gradient(160deg, var(--paper-2), var(--wheat-soft));
	}
	.panel.main,
	.panel.tall {
		grid-row: 1 / -1;
	}
	.panel.main::after {
		content: '';
		position: absolute;
		inset: 0;
		background: linear-gradient(to top, rgba(26, 16, 8, 0.4), transparent 45%);
		pointer-events: none;
	}
	.live {
		position: absolute;
		top: 22px;
		inset-inline-start: 22px;
		padding: 4px 14px;
		border-radius: 999px;
		font-size: 13px;
		display: flex;
		gap: 8px;
		align-items: center;
		z-index: 1;
	}
	.dot {
		width: 8px;
		height: 8px;
		border-radius: 50%;
		background: var(--accent);
		animation: pulse 2s ease-in-out infinite;
	}
	@keyframes pulse {
		50% {
			opacity: 0.35;
		}
	}
	.cap {
		position: absolute;
		bottom: 18px;
		inset-inline-end: 18px;
		padding: 10px 16px;
		border-radius: var(--r-sm);
		display: flex;
		gap: 12px;
		align-items: center;
		font-size: 14px;
		max-width: calc(100% - 36px);
	}
	.tile .zoom {
		transition: transform 1.6s var(--ease);
	}
	.tile:hover .zoom {
		transform: scale(1.06) translateX(14px);
	}
	.tile .cap:not(.float) {
		transition: transform 0.7s var(--ease);
	}
	.tile:hover .cap:not(.float) {
		transform: translate(-10px, -10px);
	}
	.hero-card {
		position: absolute;
		z-index: 2;
		right: calc(var(--gutter) + 40px);
		bottom: 40px;
		width: min(520px, calc(100% - 2 * var(--gutter) - 80px));
		padding: 36px 40px 34px;
		border-radius: 28px;
	}
	.stalks {
		position: absolute;
		top: -64px;
		left: 34px;
		display: flex;
		align-items: flex-end;
	}
	.hero-card .label {
		margin: 0;
	}
	h1 {
		margin: 4px 0 10px;
		font-size: clamp(44px, 5.4vw, 76px);
		line-height: 1.15;
		letter-spacing: -0.01em;
	}
	.lead {
		margin: 0 0 26px;
		color: #3e372f;
	}
	.actions {
		display: flex;
		gap: 10px;
		flex-wrap: wrap;
	}

	/* ---------- marquees ---------- */
	.rails {
		padding: 64px 0 8px;
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: 14px;
	}
	.rail-pill {
		padding: 12px 30px;
		border-radius: 999px;
		font-size: 19px;
		margin-block: 4px;
		transition: transform 0.3s var(--ease);
	}
	.rail-pill:hover {
		transform: translateY(-3px);
	}
	.outline {
		font-family: var(--font-latin);
		font-style: italic;
		font-size: clamp(56px, 7vw, 96px);
		line-height: 1.15;
		color: transparent;
		-webkit-text-stroke: 1px var(--wheat);
	}

	/* ---------- sections ---------- */
	.section {
		padding-top: 88px;
	}
	.section-head {
		display: flex;
		justify-content: space-between;
		align-items: flex-end;
		gap: 20px;
		flex-wrap: wrap;
		margin-bottom: 32px;
	}
	.title {
		display: flex;
		align-items: flex-end;
		gap: 14px;
	}
	h2 {
		font-size: clamp(34px, 4vw, 48px);
	}
	.chips {
		display: flex;
		gap: 8px;
		flex-wrap: wrap;
	}
	.grid {
		display: grid;
		grid-template-columns: repeat(4, minmax(0, 1fr));
		gap: 40px 24px;
	}

	.bento {
		padding-top: 88px;
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: 24px;
		height: 520px;
		box-sizing: content-box;
	}
	.bento.three {
		grid-template-columns: 2fr 1fr 1fr;
	}
	.bento .tile {
		position: relative;
		border-radius: var(--r-lg);
		overflow: hidden;
		background: var(--paper-2);
	}
	.bento .cap {
		font-size: 22px;
		padding: 14px 22px;
		bottom: 22px;
		inset-inline-end: auto;
		inset-inline-start: 22px;
	}

	/* ---------- story (leather) ---------- */
	.story {
		position: relative;
		border-radius: 36px;
		padding: clamp(32px, 5vw, 64px);
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: clamp(32px, 5vw, 64px);
		align-items: center;
	}
	.story .stitch {
		inset: 12px;
	}
	.story-text {
		position: relative;
		display: grid;
		gap: 18px;
		justify-items: start;
	}
	.emboss {
		width: 72px;
		height: 72px;
		filter: drop-shadow(0 1px 0 rgba(255, 225, 190, 0.25)) drop-shadow(0 -1px 0 rgba(0, 0, 0, 0.35));
	}
	.story-label {
		margin: 0;
		font-size: 13px;
		letter-spacing: 0.06em;
		color: #d9b27a;
	}
	.story h2 {
		color: #fbf1e0;
		font-size: clamp(34px, 4vw, 52px);
	}
	.story-body {
		margin: 0;
		max-width: 480px;
		color: #e9d7bc;
	}
	.perks {
		list-style: none;
		padding: 0;
		margin: 8px 0 0;
		width: 100%;
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: 12px;
	}
	.perks li {
		padding: 16px;
		border-radius: var(--r-sm);
		display: grid;
		gap: 6px;
		font-size: 14px;
		color: var(--leather-ink);
	}
	.perks svg {
		width: 22px;
		height: 22px;
		stroke: var(--accent);
		stroke-width: 1.5;
	}
	.story-media {
		position: relative;
	}
	.photo {
		aspect-ratio: 4 / 5;
		max-height: 560px;
		margin-inline-start: auto;
		border-radius: 26px;
		overflow: hidden;
		box-shadow: 0 30px 60px -20px rgba(0, 0, 0, 0.55);
	}
	.wheat-note {
		position: absolute;
		bottom: 36px;
		left: -28px;
		padding: 12px 18px;
		border-radius: 20px;
		display: flex;
		gap: 10px;
		align-items: center;
		color: var(--ink);
		font-size: 14px;
		line-height: 1.5;
	}

	/* ---------- instagram ---------- */
	.insta {
		text-align: center;
		display: grid;
		justify-items: center;
		gap: 4px;
	}
	.insta .label {
		margin: 0;
	}
	.sheaf {
		display: flex;
		align-items: flex-end;
		margin-bottom: 10px;
	}
	.handle {
		font-family: var(--font-latin);
		font-style: italic;
		font-size: clamp(30px, 4vw, 44px);
		line-height: 1.3;
		direction: ltr;
	}
	.ig-grid {
		width: 100%;
		margin-top: 32px;
		display: grid;
		grid-template-columns: repeat(4, minmax(0, 1fr));
		gap: 16px;
	}
	.ig {
		position: relative;
		aspect-ratio: 1;
		border-radius: var(--r-md);
		overflow: hidden;
	}
	.ov {
		position: absolute;
		inset: 0;
		display: grid;
		place-items: center;
		border-radius: inherit;
		opacity: 0;
		transition: opacity 0.5s;
	}
	.ig:hover .ov,
	.ig:focus-visible .ov {
		opacity: 1;
	}

	/* ---------- responsive ---------- */
	@media (max-width: 1000px) {
		.grid {
			grid-template-columns: repeat(2, minmax(0, 1fr));
			gap: 28px 12px;
		}
		.story {
			grid-template-columns: 1fr;
		}
		.wheat-note {
			left: 12px;
		}
		.perks {
			grid-template-columns: 1fr;
		}
	}
	@media (max-width: 760px) {
		.hero {
			grid-template-columns: 1fr 1fr;
			grid-template-rows: 50svh auto 200px;
			height: auto;
		}
		.panel.main {
			grid-row: 1;
			grid-column: 1 / -1;
		}
		.hero.solo {
			grid-template-rows: 50svh auto;
		}
		.panel.side.tall {
			grid-row: 3;
			grid-column: 1 / -1;
		}
		.panel.side {
			grid-row: 3;
		}
		.panel.side .cap {
			display: none;
		}
		.hero-card {
			position: relative;
			grid-row: 2;
			grid-column: 1 / -1;
			right: auto;
			bottom: auto;
			width: auto;
			margin: -110px 10px 0;
			padding: 20px 20px 18px;
		}
		.stalks {
			top: -50px;
			left: 22px;
			transform: scale(0.75);
			transform-origin: bottom left;
		}
		.actions .btn {
			flex: 1;
		}
		.rail-pill {
			font-size: 15px;
			padding: 10px 20px;
		}
		.section,
		.bento {
			padding-top: 64px;
		}
		.bento,
		.bento.three {
			grid-template-columns: 1fr 1fr;
			height: auto;
		}
		.bento .tile {
			aspect-ratio: 4 / 5;
		}
		.bento.three .tile:first-child {
			grid-column: 1 / -1;
			aspect-ratio: 16 / 10;
		}
		.bento .cap {
			font-size: 16px;
			padding: 10px 16px;
			bottom: 12px;
			inset-inline-start: 12px;
		}
		.ig-grid {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
	}
</style>
