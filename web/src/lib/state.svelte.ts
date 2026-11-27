// App-wide state: the signed-in user, categories and the cart (kept in
// localStorage so it survives reloads and works before signing in).
import { api, type Category, type Product, type User, type Variant } from './api';

export type CartLine = {
	variant_id: number;
	slug: string;
	name: string;
	size: string;
	color: string;
	price: number;
	image: string;
	quantity: number;
};

const CART_KEY = 'bt-cart-v1';

function loadCart(): CartLine[] {
	try {
		const raw = localStorage.getItem(CART_KEY);
		const parsed = raw ? JSON.parse(raw) : [];
		return Array.isArray(parsed) ? parsed : [];
	} catch {
		return [];
	}
}

class Session {
	user = $state<User | null>(null);
	ready = $state(false);

	async load() {
		try {
			this.user = await api.me();
		} catch {
			this.user = null;
		} finally {
			this.ready = true;
		}
	}

	async logout() {
		await api.logout().catch(() => {});
		this.user = null;
	}
}

class Catalog {
	categories = $state<Category[]>([]);

	async load() {
		if (this.categories.length) return;
		try {
			this.categories = await api.categories();
		} catch {
			/* the nav simply stays empty */
		}
	}
}

class Cart {
	lines = $state<CartLine[]>([]);
	open = $state(false);

	count = $derived(this.lines.reduce((n, l) => n + l.quantity, 0));
	total = $derived(this.lines.reduce((n, l) => n + l.quantity * l.price, 0));

	init() {
		this.lines = loadCart();
	}

	private save() {
		try {
			localStorage.setItem(CART_KEY, JSON.stringify(this.lines));
		} catch {
			/* private mode: cart lives in memory only */
		}
	}

	add(p: Product, v: Variant, quantity = 1) {
		const existing = this.lines.find((l) => l.variant_id === v.id);
		if (existing) {
			existing.quantity = Math.min(existing.quantity + quantity, v.stock);
		} else {
			const cover = p.media.find((m) => m.kind === 'image') ?? p.media[0];
			this.lines.push({
				variant_id: v.id,
				slug: p.slug,
				name: p.name,
				size: v.size,
				color: v.color,
				price: p.price,
				image: cover?.kind === 'image' ? cover.url : '',
				quantity: Math.min(quantity, v.stock)
			});
		}
		this.save();
		this.open = true;
	}

	setQuantity(variantId: number, q: number) {
		const line = this.lines.find((l) => l.variant_id === variantId);
		if (!line) return;
		if (q <= 0) this.remove(variantId);
		else {
			line.quantity = Math.min(q, 50);
			this.save();
		}
	}

	remove(variantId: number) {
		this.lines = this.lines.filter((l) => l.variant_id !== variantId);
		this.save();
	}

	clear() {
		this.lines = [];
		this.save();
	}
}

export const session = new Session();
export const catalog = new Catalog();
export const cart = new Cart();
