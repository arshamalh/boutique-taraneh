<script lang="ts">
	import { page } from '$app/state';
	import { cart, catalog, session } from '$lib/state.svelte';
	import { faNum } from '$lib/format';
	import WolfMark from './WolfMark.svelte';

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
</script>

<div class="announce">ارسال از دیار اراک به سراسر ایران · جنس بی‌کیفیت نداریم</div>

<header class:scrolled>
	<div class="bar container">
		<nav class="start" aria-label="دسته‌بندی‌ها">
			<button class="menu-btn" aria-label="منو" aria-expanded={menuOpen} onclick={() => (menuOpen = !menuOpen)}>
				<span></span><span></span>
			</button>
			<a href="/shop" class="nav-link desktop" class:active={page.url.pathname === '/shop'}>همه محصولات</a>
			{#each catalog.categories.slice(0, 4) as c (c.id)}
				<a href="/shop/{c.slug}" class="nav-link desktop" class:active={page.params.category === c.slug}>{c.name}</a>
			{/each}
		</nav>

		<a href="/" class="logo" aria-label="بوتیک ترانه — صفحه اصلی">
			<WolfMark size={38} badge />
			<span class="words">
				<span class="fa">بوتیک ترانه</span>
				<span class="en">BOUTIQUE TARANEH</span>
			</span>
		</a>

		<div class="end">
			{#if session.user?.is_admin}
				<a href="/admin" class="nav-link desktop">مدیریت</a>
			{/if}
			<a href="/account" class="nav-link" aria-label="حساب کاربری">
				<svg viewBox="0 0 24 24" aria-hidden="true"><circle cx="12" cy="8" r="4" /><path d="M4 21c1.5-4 4.5-6 8-6s6.5 2 8 6" /></svg>
			</a>
			<button class="nav-link cart-btn" aria-label="سبد خرید" onclick={() => (cart.open = true)}>
				<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M5 8h14l-1.2 12H6.2z" /><path d="M9 8V6a3 3 0 0 1 6 0v2" /></svg>
				{#if cart.count}<span class="count">{faNum(cart.count)}</span>{/if}
			</button>
		</div>
	</div>

	{#if menuOpen}
		<nav class="mobile-menu" aria-label="منوی اصلی">
			<a href="/shop">همه محصولات</a>
			{#each catalog.categories as c (c.id)}
				<a href="/shop/{c.slug}">{c.name}</a>
			{/each}
			<a href="/account">حساب کاربری</a>
			{#if session.user?.is_admin}<a href="/admin">مدیریت فروشگاه</a>{/if}
		</nav>
	{/if}
</header>

<style>
	.announce {
		background: var(--ink);
		border-bottom: 2px solid var(--wheat);
		color: var(--paper);
		text-align: center;
		font-size: 12px;
		padding: 7px 12px;
		letter-spacing: 0.02em;
	}
	header {
		position: sticky;
		top: 0;
		z-index: 40;
		background: var(--paper);
		border-bottom: 1px solid transparent;
		transition: border-color 0.3s;
	}
	header.scrolled {
		border-bottom-color: var(--line);
	}
	.bar {
		height: var(--header-h);
		display: grid;
		grid-template-columns: 1fr auto 1fr;
		align-items: center;
		gap: 16px;
	}
	.start,
	.end {
		display: flex;
		align-items: center;
		gap: 22px;
	}
	.end {
		justify-content: flex-end;
	}
	.nav-link {
		font-size: 13px;
		color: var(--ink);
		background: none;
		border: 0;
		padding: 4px 0;
		cursor: pointer;
		position: relative;
		display: inline-flex;
		align-items: center;
	}
	.nav-link::after {
		content: '';
		position: absolute;
		inset-inline: 0;
		bottom: -2px;
		height: 1px;
		background: currentColor;
		transform: scaleX(0);
		transition: transform 0.25s;
	}
	.nav-link:hover::after,
	.nav-link.active::after {
		transform: scaleX(1);
	}
	svg {
		width: 21px;
		height: 21px;
		fill: none;
		stroke: currentColor;
		stroke-width: 1.3;
	}
	.cart-btn .count {
		position: absolute;
		top: -6px;
		left: -10px;
		min-width: 18px;
		height: 18px;
		padding: 0 4px;
		border-radius: 9px;
		background: var(--accent);
		color: var(--ink);
		font-size: 11px;
		line-height: 18px;
		text-align: center;
	}
	.logo {
		display: flex;
		align-items: center;
		gap: 10px;
		line-height: 1.15;
	}
	.words {
		display: grid;
		justify-items: center;
	}
	.logo .fa {
		font-family: var(--font-display);
		font-size: 24px;
	}
	.logo .en {
		font-size: 9px;
		letter-spacing: 0.32em;
		color: var(--ink-2);
		direction: ltr;
	}
	.menu-btn {
		display: none;
		width: 26px;
		height: 20px;
		background: none;
		border: 0;
		padding: 0;
		cursor: pointer;
		flex-direction: column;
		justify-content: center;
		gap: 6px;
	}
	.menu-btn span {
		display: block;
		height: 1px;
		background: var(--ink);
	}
	.mobile-menu {
		display: grid;
		padding: 8px var(--gutter) 20px;
		border-top: 1px solid var(--line);
	}
	.mobile-menu a {
		padding: 12px 0;
		border-bottom: 1px solid var(--line);
		font-size: 15px;
	}
	@media (max-width: 900px) {
		.desktop {
			display: none;
		}
		.menu-btn {
			display: flex;
		}
		.logo .fa {
			font-size: 19px;
		}
		.logo .en {
			display: none;
		}
	}
</style>
