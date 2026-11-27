<script lang="ts">
	import { api, type Product } from '$lib/api';
	import { faNum, toman } from '$lib/format';
	import MediaView from '$lib/components/MediaView.svelte';

	let items = $state<Product[]>([]);
	let total = $state(0);
	let status = $state('');
	let q = $state('');
	let error = $state('');

	const statusLabel: Record<string, string> = { draft: 'پیش‌نویس', active: 'فعال', archived: 'بایگانی' };

	async function load() {
		try {
			const res = await api.admin.products({ status, q, limit: 100 });
			items = res.items;
			total = res.total;
		} catch (e) {
			error = (e as Error).message;
		}
	}

	$effect(() => {
		status;
		load();
	});

	const stock = (p: Product) => p.variants.reduce((n, v) => n + v.stock, 0);
</script>

<div class="bar">
	<div class="filters">
		<input class="input" placeholder="جستجو…" bind:value={q} onkeydown={(e) => e.key === 'Enter' && load()} />
		<select class="input" bind:value={status}>
			<option value="">همه</option>
			<option value="active">فعال</option>
			<option value="draft">پیش‌نویس</option>
			<option value="archived">بایگانی</option>
		</select>
		<span class="muted small">{faNum(total)} محصول</span>
	</div>
	<a href="/admin/products/new" class="btn">محصول جدید</a>
</div>

{#if error}<p class="error">{error}</p>{/if}

<table>
	<thead>
		<tr><th></th><th>نام</th><th>دسته</th><th>قیمت</th><th>موجودی</th><th>وضعیت</th></tr>
	</thead>
	<tbody>
		{#each items as p (p.id)}
			<tr>
				<td class="thumb"><a href="/admin/products/{p.id}"><MediaView media={p.media[0]} /></a></td>
				<td><a href="/admin/products/{p.id}" class="name">{p.name}</a>{#if p.featured}<span class="tag">ویژه</span>{/if}</td>
				<td class="muted">{p.category_name || '—'}</td>
				<td>{p.price ? toman(p.price) : '—'}</td>
				<td class:zero={stock(p) === 0}>{faNum(stock(p))}</td>
				<td><span class="status {p.status}">{statusLabel[p.status]}</span></td>
			</tr>
		{/each}
	</tbody>
</table>

<style>
	.bar {
		display: flex;
		justify-content: space-between;
		align-items: center;
		gap: 12px;
		flex-wrap: wrap;
		margin-bottom: 20px;
	}
	.filters {
		display: flex;
		gap: 10px;
		align-items: center;
	}
	.filters .input {
		min-height: 40px;
		width: auto;
	}
	.small {
		font-size: 12px;
	}
	table {
		width: 100%;
		border-collapse: collapse;
		font-size: 14px;
	}
	th {
		text-align: start;
		font-weight: 400;
		font-size: 12px;
		color: var(--ink-2);
		padding: 8px;
		border-bottom: 1px solid var(--line);
	}
	td {
		padding: 8px;
		border-bottom: 1px solid var(--line);
		vertical-align: middle;
	}
	.thumb {
		width: 56px;
	}
	.thumb a {
		display: block;
		width: 48px;
		aspect-ratio: 4/5;
		overflow: hidden;
	}
	.name:hover {
		text-decoration: underline;
	}
	.tag {
		font-size: 11px;
		background: var(--wheat-soft);
		padding: 1px 8px;
		margin-inline-start: 8px;
	}
	.zero {
		color: var(--danger);
	}
	.status {
		font-size: 12px;
		padding: 2px 10px;
		background: var(--paper-2);
	}
	.status.active {
		background: #dfe8d8;
	}
	@media (max-width: 700px) {
		th:nth-child(3),
		td:nth-child(3) {
			display: none;
		}
	}
</style>
