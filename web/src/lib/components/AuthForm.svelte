<script lang="ts">
	import { api } from '$lib/api';
	import { session } from '$lib/state.svelte';
	import { toAsciiDigits } from '$lib/format';

	let { onDone }: { onDone?: () => void } = $props();

	let mode = $state<'login' | 'register'>('login');
	let phone = $state('');
	let name = $state('');
	let password = $state('');
	let error = $state('');
	let busy = $state(false);

	async function submit(e: SubmitEvent) {
		e.preventDefault();
		error = '';
		busy = true;
		try {
			const p = toAsciiDigits(phone);
			session.user = mode === 'login' ? await api.login(p, password) : await api.register(p, name, password);
			onDone?.();
		} catch (err) {
			error = (err as Error).message;
		} finally {
			busy = false;
		}
	}
</script>

<div class="auth">
	<div class="tabs" role="tablist">
		<button role="tab" aria-selected={mode === 'login'} class:active={mode === 'login'} onclick={() => (mode = 'login')}>ورود</button>
		<button role="tab" aria-selected={mode === 'register'} class:active={mode === 'register'} onclick={() => (mode = 'register')}>ثبت‌نام</button>
	</div>

	<form onsubmit={submit}>
		{#if mode === 'register'}
			<label class="field"><span>نام و نام خانوادگی</span><input bind:value={name} autocomplete="name" /></label>
		{/if}
		<label class="field">
			<span>شماره موبایل</span>
			<input bind:value={phone} inputmode="tel" autocomplete="tel" placeholder="۰۹۱۲۳۴۵۶۷۸۹" required class="ltr" />
		</label>
		<label class="field">
			<span>رمز عبور {#if mode === 'register'}<small class="muted">(دست‌کم ۸ نویسه)</small>{/if}</span>
			<input
				type="password"
				bind:value={password}
				autocomplete={mode === 'login' ? 'current-password' : 'new-password'}
				minlength={mode === 'register' ? 8 : undefined}
				required
			/>
		</label>
		{#if error}<p class="error" role="alert">{error}</p>{/if}
		<button class="btn block" disabled={busy}>{busy ? 'لطفاً صبر کنید…' : mode === 'login' ? 'ورود' : 'ساخت حساب'}</button>
	</form>
</div>

<style>
	.auth {
		display: grid;
		gap: 24px;
	}
	.tabs {
		display: flex;
		gap: 28px;
		border-bottom: 1px solid var(--line);
	}
	.tabs button {
		background: none;
		border: 0;
		padding: 10px 0;
		margin-bottom: -1px;
		border-bottom: 1px solid transparent;
		cursor: pointer;
		font-family: var(--font-display);
		font-size: 20px;
		color: var(--ink-2);
	}
	.tabs button.active {
		color: var(--ink);
		border-bottom-color: var(--ink);
	}
	form {
		display: grid;
		gap: 16px;
	}
	.error {
		margin: 0;
	}
	input.ltr {
		text-align: right;
	}
</style>
