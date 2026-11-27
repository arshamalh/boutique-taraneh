<script lang="ts">
	import { page } from '$app/state';
	import { cart, catalog, session } from '$lib/state.svelte';
	import { faNum } from '$lib/format';
	import WolfMark from './WolfMark.svelte';
	import Marquee from './Marquee.svelte';

	let menuOpen = $state(false);
	let scrolled = $state(false);

	$effect(() => {
		const onScroll = () => (scrolled = window.scrollY > 8);
		onScroll();
		window.addEventListener('scroll', onScroll, { passive: true });
		return () => window.removeEventListener('scroll', onScroll);
	});

	// close the mobile menu on navigation
	$effect(() => {
		page.url.pathname;
		menuOpen = false;
	});

	const path = $derived(page.url.pathname);
	const announcements = ['ارسال از دیار اراک به سراسر ایران', 'جنس بی‌کیفیت نداریم', 'هر تکه را خودمان انتخاب می‌کنیم', '@boutique_taranehh'];
</script>

<div class="announce leather">
	<span class="stitch"></span>
	<Marquee gap={48} duration={45} label="اطلاعیه‌ها">
		{#each announcements as a}
			<span>{a}</span><span class="star" aria-hidden="true">✦</span>
		{/each}
	</Marquee>
</div>

<header class:scrolled>
	<div class="bar glass">
		<a href="/" class="logo" aria-label="بوتیک ترانه، صفحه اصلی">
			<WolfMark size={42} badge />
			<span class="words">
				<span class="fa">بوتیک ترانه</span>
				<span class="en">TARANEH</span>
			</span>
		</a>

		<nav class="nav desktop" aria-label="دسته‌بندی‌ها">
			<a href="/shop" class="pill" class:active={path === '/shop'}>همه</a>
			{#each catalog.categories.slice(0, 5) as c (c.id)}
				<a href="/shop/{c.slug}" class="pill" class:active={page.params.category === c.slug}>{c.name}</a>
			{/each}
		</nav>

		<div class="end">
			{#if session.user?.is_admin}
				<a href="/admin" class="pill desktop">مدیریت</a>
			{/if}
			<a href="/account" class="icon-btn desktop" aria-label="حساب کاربری">
				<svg viewBox="0 0 24 24" aria-hidden="true"><circle cx="12" cy="8" r="4" /><path d="M4 21c1.5-4 4.5-6 8-6s6.5 2 8 6" /></svg>
			</a>
			<button class="cart-btn leather desktop" aria-label="سبد خرید، {faNum(cart.count)} کالا" onclick={() => (cart.open = true)}>
				<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M5 8h14l-1.2 12H6.2z" /><path d="M9 8V6a3 3 0 0 1 6 0v2" /></svg>
				سبد
				{#if cart.count}<span class="count">{faNum(cart.count)}</span>{/if}
			</button>
			<button class="icon-btn menu-btn" aria-label="منو" aria-expanded={menuOpen} onclick={() => (menuOpen = !menuOpen)}>
				<svg viewBox="0 0 24 24" aria-hidden="true">
					{#if menuOpen}<path d="M6 6l12 12M18 6 6 18" />{:else}<path d="M4 9h16M4 15h16" />{/if}
				</svg>
			</button>
		</div>
	</div>

	{#if menuOpen}
		<nav class="mobile-menu glass" aria-label="منوی اصلی">
			<a href="/shop">همه محصولات</a>
			{#each catalog.categories as c (c.id)}
				<a href="/shop/{c.slug}">{c.name}</a>
			{/each}
			{#if session.user?.is_admin}<a href="/admin">مدیریت فروشگاه</a>{/if}
		</nav>
	{/if}
</header>

<nav class="tabbar glass" aria-label="میانبرها">
	<a href="/" class:active={path === '/'}>
		<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M4 11 12 4l8 7v9H4z" /></svg>خانه
	</a>
	<a href="/shop" class:active={path.startsWith('/shop')}>
		<svg viewBox="0 0 24 24" aria-hidden="true"><rect x="4" y="4" width="7" height="7" rx="2" /><rect x="13" y="4" width="7" height="7" rx="2" /><rect x="4" y="13" width="7" height="7" rx="2" /><rect x="13" y="13" width="7" height="7" rx="2" /></svg>فروشگاه
	</a>
	<button class="tab-cart leather" aria-label="سبد خرید، {faNum(cart.count)} کالا" onclick={() => (cart.open = true)}>
		<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M5 8h14l-1.2 12H6.2z" /><path d="M9 8V6a3 3 0 0 1 6 0v2" /></svg>
		{#if cart.count}<span class="count">{faNum(cart.count)}</span>{/if}
	</button>
	<a href="/account" class:active={path.startsWith('/account')}>
		<svg viewBox="0 0 24 24" aria-hidden="true"><circle cx="12" cy="8" r="4" /><path d="M4 21c1.5-4 4.5-6 8-6s6.5 2 8 6" /></svg>حساب
	</a>
</nav>

<style>
	.announce {
		position: relative;
		height: 40px;
		display: flex;
		align-items: center;
		font-size: 13px;
		box-shadow: none;
	}
	.announce .stitch {
		inset: 5px 0;
		border-inline: 0;
		border-radius: 0;
	}
	.announce :global(.marquee) {
		width: 100%;
	}
	.star {
		color: var(--accent);
	}
	header {
		position: sticky;
		top: 12px;
		z-index: 40;
		margin: 12px var(--gutter) 0;
	}
	.bar {
		height: var(--header-h);
		border-radius: 999px;
		padding: 0 22px 0 12px;
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 16px;
		transition: box-shadow 0.4s;
	}
	header.scrolled .bar {
		box-shadow:
			inset 0 1px 0 rgba(255, 255, 255, 0.85),
			0 18px 40px -18px rgba(70, 45, 20, 0.45);
	}
	.logo {
		display: flex;
		align-items: center;
		gap: 12px;
		line-height: 1.1;
	}
	.words {
		display: grid;
	}
	.logo .fa {
		font-size: 20px;
		font-weight: 500;
	}
	.logo .en {
		font-family: var(--font-latin);
		font-style: italic;
		font-size: 13px;
		letter-spacing: 0.28em;
		color: var(--ink-2);
	}
	.nav {
		display: flex;
		gap: 4px;
		min-width: 0;
		overflow: hidden;
	}
	.nav .pill {
		min-height: 40px;
		padding: 0 16px;
	}
	.nav .pill:not(.active):hover {
		background: rgba(255, 255, 255, 0.6);
	}
	.end {
		display: flex;
		align-items: center;
		gap: 6px;
	}
	.end .pill {
		min-height: 40px;
	}
	svg {
		width: 21px;
		height: 21px;
		fill: none;
		stroke: currentColor;
		stroke-width: 1.5;
	}
	.icon-btn {
		width: 44px;
		height: 44px;
		border-radius: 50%;
		border: 0;
		background: transparent;
		display: grid;
		place-items: center;
		cursor: pointer;
		transition: background 0.2s;
	}
	.icon-btn:hover {
		background: rgba(255, 255, 255, 0.6);
	}
	.cart-btn {
		height: 44px;
		padding: 0 18px 0 14px;
		border-radius: 999px;
		border: 0;
		display: flex;
		align-items: center;
		gap: 8px;
		font-size: 14px;
		cursor: pointer;
		transition: transform 0.3s var(--ease);
	}
	.cart-btn:hover {
		transform: translateY(-2px);
	}
	.count {
		min-width: 22px;
		height: 22px;
		padding: 0 5px;
		border-radius: 999px;
		background: var(--accent);
		color: var(--ink);
		font-size: 12px;
		font-weight: 600;
		display: grid;
		place-items: center;
		animation: bump 0.5s cubic-bezier(0.3, 1.8, 0.5, 1);
	}
	@keyframes bump {
		40% {
			transform: scale(1.4);
		}
	}
	.menu-btn {
		display: none;
	}
	.mobile-menu {
		margin-top: 10px;
		border-radius: var(--r-md);
		padding: 10px;
		display: grid;
		animation: drop 0.4s var(--ease);
	}
	.mobile-menu a {
		padding: 12px 16px;
		border-radius: 14px;
		font-size: 15px;
	}
	.mobile-menu a:hover {
		background: rgba(255, 255, 255, 0.6);
	}
	@keyframes drop {
		from {
			opacity: 0;
			transform: translateY(-16px);
		}
	}
	.tabbar {
		display: none;
	}
	@media (max-width: 1080px) {
		.nav .pill:nth-child(n + 5) {
			display: none;
		}
	}
	@media (max-width: 900px) {
		.desktop {
			display: none;
		}
		.menu-btn {
			display: grid;
		}
		.bar {
			height: 60px;
			padding: 0 14px 0 6px;
		}
		.logo .en {
			display: none;
		}
		.logo .fa {
			font-size: 17px;
		}
		.tabbar {
			position: fixed;
			z-index: 45;
			bottom: 14px;
			left: 14px;
			right: 14px;
			height: 68px;
			border-radius: 999px;
			display: flex;
			justify-content: space-around;
			align-items: center;
			padding: 0 8px;
			padding-bottom: env(safe-area-inset-bottom, 0);
		}
		.tabbar a {
			display: grid;
			justify-items: center;
			min-width: 60px;
			padding: 4px 0;
			font-size: 11px;
			line-height: 1.5;
			color: var(--ink-2);
		}
		.tabbar a.active {
			color: var(--ink);
			font-weight: 500;
		}
		.tab-cart {
			position: relative;
			width: 54px;
			height: 54px;
			border-radius: 50%;
			border: 0;
			display: grid;
			place-items: center;
			cursor: pointer;
		}
		.tab-cart .count {
			position: absolute;
			top: -2px;
			left: -2px;
		}
		:global(body) {
			padding-bottom: 96px;
		}
	}
</style>
