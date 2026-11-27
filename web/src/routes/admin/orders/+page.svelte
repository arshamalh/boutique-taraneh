<script lang="ts">
	import { api, type Order, type OrderStatus } from '$lib/api';
	import { faDate, faNum, orderStatusLabel, toman, variantLabel } from '$lib/format';

	let orders = $state<Order[]>([]);
	let filter = $state('');
	let error = $state('');

	const next: Record<string, { to: OrderStatus; label: string }[]> = {
		pending_payment: [
			{ to: 'paid', label: 'پرداخت شد' },
			{ to: 'cancelled', label: 'لغو' }
		],
		paid: [
			{ to: 'shipped', label: 'ارسال شد' },
			{ to: 'cancelled', label: 'لغو' }
		],
		shipped: [{ to: 'delivered', label: 'تحویل شد' }]
	};

	async function load() {
		try {
			orders = await api.admin.orders(filter);
		} catch (e) {
			error = (e as Error).message;
		}
	}

	$effect(() => {
		filter;
		load();
	});

	async function move(o: Order, to: OrderStatus) {
		if (to === 'cancelled' && !confirm('سفارش لغو شود؟ موجودی کالاها برمی‌گردد.')) return;
		try {
			await api.admin.setOrderStatus(o.id, to);
			await load();
		} catch (e) {
			error = (e as Error).message;
		}
	}
</script>

<div class="bar">
	<select class="input" bind:value={filter}>
		<option value="">همه سفارش‌ها</option>
		{#each Object.entries(orderStatusLabel) as [k, v]}<option value={k}>{v}</option>{/each}
	</select>
</div>

{#if error}<p class="error">{error}</p>{/if}
{#if orders.length === 0}<p class="muted">سفارشی نیست.</p>{/if}

<ul class="orders">
	{#each orders as o (o.id)}
		<li>
			<div class="row">
				<strong>#{faNum(o.id)} · {toman(o.total)}</strong>
				<span class="status {o.status}">{orderStatusLabel[o.status]}</span>
			</div>
			<p class="muted small">{faDate(o.created_at)} · حساب: <span class="ltr">{o.user_phone}</span></p>
			<ul class="items">
				{#each o.items as it}
					<li>{it.name}{variantLabel(it) ? ` (${variantLabel(it)})` : ''} × {faNum(it.quantity)} — {toman(it.unit_price)}</li>
				{/each}
			</ul>
			<p class="addr small">
				{o.shipping.recipient} · <span class="ltr">{o.shipping.phone}</span><br />
				{o.shipping.province}، {o.shipping.city}، {o.shipping.address}
				{#if o.shipping.postal_code}· کد پستی <span class="ltr">{o.shipping.postal_code}</span>{/if}
				{#if o.note}<br />توضیحات: {o.note}{/if}
			</p>
			{#if next[o.status]}
				<div class="actions">
					{#each next[o.status] as n}
						<button class="btn ghost" class:danger={n.to === 'cancelled'} onclick={() => move(o, n.to)}>{n.label}</button>
					{/each}
				</div>
			{/if}
		</li>
	{/each}
</ul>

<style>
	.bar {
		margin-bottom: 16px;
	}
	.bar .input {
		width: auto;
		min-height: 40px;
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
		margin: 10px 0;
		padding-inline-start: 18px;
		font-size: 14px;
	}
	.addr {
		background: var(--paper-2);
		padding: 10px 12px;
	}
	.actions {
		display: flex;
		gap: 8px;
		margin-top: 12px;
	}
	.actions .btn {
		min-height: 38px;
	}
	.danger {
		color: var(--danger);
		border-color: var(--danger);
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
</style>
