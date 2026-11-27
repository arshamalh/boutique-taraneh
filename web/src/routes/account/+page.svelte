<script lang="ts">
	import { api, type Order } from '$lib/api';
	import { session } from '$lib/state.svelte';
	import { faDate, faNum, orderStatusLabel, toman, variantLabel } from '$lib/format';
	import AuthForm from '$lib/components/AuthForm.svelte';

	let orders = $state<Order[] | null>(null);

	$effect(() => {
		if (session.user) api.myOrders().then((o) => (orders = o)).catch(() => (orders = []));
		else orders = null;
	});
</script>

<svelte:head><title>حساب کاربری — بوتیک ترانه</title></svelte:head>

<div class="container wrap">
	{#if !session.ready}
		<p class="muted">…</p>
	{:else if !session.user}
		<div class="narrow">
			<h1>حساب کاربری</h1>
			<AuthForm />
		</div>
	{:else}
		<header class="head">
			<div>
				<h1>سلام{session.user.name ? `، ${session.user.name}` : ''}</h1>
				<p class="muted ltr">{session.user.phone}</p>
			</div>
			<button class="btn ghost" onclick={() => session.logout()}>خروج</button>
		</header>

		<h2>سفارش‌های من</h2>
		{#if orders === null}
			<p class="muted">در حال بارگذاری…</p>
		{:else if orders.length === 0}
			<p class="muted">هنوز سفارشی ثبت نکرده‌اید. <a class="link" href="/shop">دیدن محصولات</a></p>
		{:else}
			<ul class="orders">
				{#each orders as o (o.id)}
					<li>
						<div class="row">
							<strong>سفارش #{faNum(o.id)}</strong>
							<span class="status {o.status}">{orderStatusLabel[o.status]}</span>
						</div>
						<p class="muted small">{faDate(o.created_at)} · {toman(o.total)}</p>
						<ul class="items">
							{#each o.items as it}
								<li>{it.name}{variantLabel(it) ? ` (${variantLabel(it)})` : ''} × {faNum(it.quantity)}</li>
							{/each}
						</ul>
						{#if o.status === 'pending_payment'}
							<p class="note small">
								پرداخت آنلاین به‌زودی فعال می‌شود. برای نهایی کردن سفارش در اینستاگرام به
								<a class="link" href="https://www.instagram.com/boutique_taranehh/" target="_blank" rel="noopener">‎@boutique_taranehh</a> پیام دهید.
							</p>
						{/if}
					</li>
				{/each}
			</ul>
		{/if}
	{/if}
</div>

<style>
	.wrap {
		padding-top: 56px;
		max-width: 820px;
	}
	.narrow {
		max-width: 420px;
		margin: 0 auto;
		display: grid;
		gap: 28px;
	}
	h1 {
		font-size: 32px;
	}
	h2 {
		font-size: 22px;
		margin: 40px 0 16px;
	}
	.head {
		display: flex;
		justify-content: space-between;
		align-items: center;
	}
	.head p {
		margin: 0;
		text-align: right;
	}
	.orders {
		list-style: none;
		padding: 0;
		margin: 0;
		display: grid;
		gap: 14px;
	}
	.orders > li {
		border: 1px solid var(--line);
		padding: 18px 20px;
	}
	.row {
		display: flex;
		justify-content: space-between;
	}
	strong {
		font-weight: 500;
	}
	.small {
		font-size: 13px;
		margin: 4px 0 0;
	}
	.items {
		margin: 10px 0 0;
		padding-inline-start: 18px;
		font-size: 14px;
	}
	.status {
		font-size: 12px;
		padding: 2px 10px;
		background: var(--paper-2);
	}
	.status.paid,
	.status.shipped,
	.status.delivered {
		background: #dfe8d8;
	}
	.status.cancelled {
		background: #efd9d4;
	}
	.note {
		background: var(--paper-2);
		padding: 10px 12px;
		margin-top: 12px;
	}
</style>
