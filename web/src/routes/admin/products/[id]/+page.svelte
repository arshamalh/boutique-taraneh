<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { api, type Media, type ProductInput } from '$lib/api';
	import { catalog } from '$lib/state.svelte';
	import { toAsciiDigits, toman } from '$lib/format';
	import MediaView from '$lib/components/MediaView.svelte';

	const isNew = $derived(page.params.id === 'new');
	let id = $state(0);
	let form = $state<ProductInput>(blank());
	let media = $state<Media[]>([]);
	let slugShown = $state('');
	let error = $state('');
	let saved = $state(false);
	let busy = $state(false);
	let uploading = $state(false);

	function blank(): ProductInput {
		return {
			slug: '',
			name: '',
			description: '',
			category_id: null,
			price: 0,
			compare_at_price: null,
			status: 'draft',
			featured: false,
			variants: [{ size: 'فری‌سایز', color: '', stock: 1 }]
		};
	}

	$effect(() => {
		catalog.load();
		if (page.params.id === 'new') {
			id = 0;
			form = blank();
			media = [];
			return;
		}
		api.admin
			.product(Number(page.params.id))
			.then((p) => {
				id = p.id;
				slugShown = p.slug;
				media = p.media;
				form = {
					slug: p.slug,
					name: p.name,
					description: p.description,
					category_id: p.category_id,
					price: p.price,
					compare_at_price: p.compare_at_price,
					status: p.status,
					featured: p.featured,
					variants: p.variants.map(({ size, color, stock }) => ({ size, color, stock }))
				};
			})
			.catch((e) => (error = e.message));
	});

	const num = (s: string | number) => Number(toAsciiDigits(String(s)).replace(/[^\d]/g, '')) || 0;

	async function save(e?: SubmitEvent) {
		e?.preventDefault();
		error = '';
		saved = false;
		busy = true;
		const body: ProductInput = {
			...form,
			price: num(form.price),
			compare_at_price: form.compare_at_price ? num(form.compare_at_price) : null,
			variants: form.variants.map((v) => ({ ...v, stock: num(v.stock) }))
		};
		try {
			const p = id ? await api.admin.updateProduct(id, body) : await api.admin.createProduct(body);
			slugShown = p.slug;
			saved = true;
			if (!id) goto(`/admin/products/${p.id}`, { replaceState: true });
		} catch (err) {
			error = (err as Error).message;
		} finally {
			busy = false;
		}
	}

	async function upload(e: Event) {
		const input = e.currentTarget as HTMLInputElement;
		if (!input.files?.length || !id) return;
		uploading = true;
		error = '';
		try {
			media = [...media, ...(await api.admin.uploadMedia(id, input.files))];
		} catch (err) {
			error = (err as Error).message;
		} finally {
			uploading = false;
			input.value = '';
		}
	}

	async function removeMedia(m: Media) {
		if (!confirm('این فایل حذف شود؟')) return;
		await api.admin.deleteMedia(m.id);
		media = media.filter((x) => x.id !== m.id);
	}

	async function makeCover(m: Media) {
		// cover = lowest sort order; push the others after it
		const ordered = [m, ...media.filter((x) => x.id !== m.id)];
		await Promise.all(ordered.map((x, i) => api.admin.updateMedia(x.id, x.alt, i)));
		media = ordered.map((x, i) => ({ ...x, sort_order: i }));
	}

	async function remove() {
		if (!confirm('این محصول و همه عکس‌هایش حذف شود؟ این کار برگشت‌پذیر نیست.')) return;
		await api.admin.deleteProduct(id);
		goto('/admin');
	}
</script>

<a href="/admin" class="back muted">→ همه محصولات</a>

<form class="editor" onsubmit={save}>
	<div class="main">
		<h1>{isNew ? 'محصول جدید' : form.name || 'ویرایش محصول'}</h1>

		<label class="field"><span>نام محصول</span><input bind:value={form.name} required /></label>
		<label class="field"><span>توضیحات</span><textarea bind:value={form.description} rows="6"></textarea></label>

		<div class="three">
			<label class="field"><span>قیمت (تومان)</span><input bind:value={form.price} inputmode="numeric" /></label>
			<label class="field"><span>قیمت قبل از تخفیف (اختیاری)</span><input bind:value={form.compare_at_price} inputmode="numeric" /></label>
			<label class="field">
				<span>دسته‌بندی</span>
				<select bind:value={form.category_id}>
					<option value={null}>—</option>
					{#each catalog.categories as c (c.id)}<option value={c.id}>{c.name}</option>{/each}
				</select>
			</label>
		</div>
		{#if num(form.price) > 0}<p class="muted small">نمایش: {toman(num(form.price))}</p>{/if}

		<fieldset>
			<legend>سایز، رنگ و موجودی</legend>
			{#each form.variants as v, i}
				<div class="variant">
					<input class="input" placeholder="سایز" bind:value={v.size} />
					<input class="input" placeholder="رنگ" bind:value={v.color} />
					<input class="input" placeholder="موجودی" bind:value={v.stock} inputmode="numeric" />
					<button type="button" class="x" aria-label="حذف ردیف" onclick={() => form.variants.splice(i, 1)}>✕</button>
				</div>
			{/each}
			<button type="button" class="btn ghost" onclick={() => form.variants.push({ size: '', color: '', stock: 0 })}>+ ردیف</button>
		</fieldset>

		<fieldset>
			<legend>عکس‌ها و ویدیوها</legend>
			{#if !id}
				<p class="muted small">اول محصول را ذخیره کنید، بعد عکس و ویدیو اضافه کنید.</p>
			{:else}
				<div class="media">
					{#each media as m, i (m.id)}
						<figure>
							<MediaView media={m} />
							<figcaption>
								{#if i === 0}<span class="small">کاور</span>{:else}<button type="button" class="small" onclick={() => makeCover(m)}>کاور شود</button>{/if}
								<button type="button" class="small danger" onclick={() => removeMedia(m)}>حذف</button>
							</figcaption>
						</figure>
					{/each}
					<label class="upload">
						<!-- extensions, not image/* + video/*: with only wildcards Android opens the
						     folderless Photo Picker instead of the full file chooser. Keep in sync with media.kinds. -->
						<input type="file" accept=".jpg,.jpeg,.png,.webp,.heic,.mp4,.mov,.webm,.m4v" multiple onchange={upload} disabled={uploading} />
						<span>{uploading ? 'در حال آپلود…' : '+ افزودن عکس یا ویدیو'}</span>
					</label>
				</div>
			{/if}
		</fieldset>
	</div>

	<aside class="side">
		<label class="field">
			<span>وضعیت</span>
			<select bind:value={form.status}>
				<option value="draft">پیش‌نویس (مخفی)</option>
				<option value="active">فعال (در فروشگاه)</option>
				<option value="archived">بایگانی</option>
			</select>
		</label>
		<label class="check"><input type="checkbox" bind:checked={form.featured} /> نمایش در صفحه اصلی (ویژه)</label>
		<label class="field"><span>نامک (آدرس)</span><input bind:value={form.slug} placeholder="خودکار از روی نام" /></label>
		{#if slugShown && form.status === 'active'}
			<a class="link small" href="/product/{slugShown}" target="_blank">مشاهده در فروشگاه</a>
		{/if}
		{#if error}<p class="error">{error}</p>{/if}
		{#if saved}<p class="ok small">ذخیره شد.</p>{/if}
		<button class="btn block" disabled={busy}>{busy ? 'در حال ذخیره…' : 'ذخیره'}</button>
		{#if id}<button type="button" class="btn ghost block danger" onclick={remove}>حذف محصول</button>{/if}
	</aside>
</form>

<style>
	.back {
		font-size: 13px;
	}
	.editor {
		display: grid;
		grid-template-columns: 1fr 300px;
		gap: 40px;
		align-items: start;
		margin-top: 12px;
	}
	.main {
		display: grid;
		gap: 18px;
	}
	h1 {
		font-size: 28px;
	}
	.three {
		display: grid;
		grid-template-columns: repeat(3, 1fr);
		gap: 14px;
	}
	.small {
		font-size: 12px;
		margin: -8px 0 0;
	}
	fieldset {
		border: 1px solid var(--line);
		padding: 16px;
		margin: 0;
		display: grid;
		gap: 10px;
	}
	legend {
		padding: 0 6px;
		font-size: 13px;
		color: var(--ink-2);
	}
	.variant {
		display: grid;
		grid-template-columns: 1fr 1fr 110px 32px;
		gap: 8px;
	}
	.variant .input {
		min-height: 40px;
	}
	.x {
		background: none;
		border: 0;
		cursor: pointer;
		color: var(--ink-2);
	}
	fieldset > .btn {
		justify-self: start;
		min-height: 38px;
	}
	.media {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(120px, 1fr));
		gap: 10px;
	}
	figure {
		margin: 0;
	}
	figure :global(img),
	figure :global(video),
	figure :global(.placeholder) {
		aspect-ratio: 4 / 5;
	}
	figcaption {
		display: flex;
		justify-content: space-between;
		padding-top: 4px;
	}
	figcaption button {
		background: none;
		border: 0;
		cursor: pointer;
		padding: 0;
		text-decoration: underline;
	}
	.danger {
		color: var(--danger);
	}
	.upload {
		aspect-ratio: 4 / 5;
		border: 1px dashed var(--ink-2);
		display: grid;
		place-items: center;
		text-align: center;
		font-size: 13px;
		cursor: pointer;
		position: relative;
		padding: 8px;
	}
	.upload input {
		position: absolute;
		inset: 0;
		opacity: 0;
		cursor: pointer;
	}
	.side {
		position: sticky;
		top: calc(var(--header-h) + 20px);
		display: grid;
		gap: 14px;
		background: var(--paper-2);
		padding: 20px;
	}
	.check {
		display: flex;
		gap: 8px;
		align-items: center;
		font-size: 14px;
	}
	.ok {
		color: var(--ok);
		margin: 0;
	}
	.error {
		margin: 0;
	}
	@media (max-width: 860px) {
		.editor {
			grid-template-columns: 1fr;
		}
		.side {
			position: static;
		}
		.three {
			grid-template-columns: 1fr;
		}
	}
</style>
