// Thin client for the Go API. Errors carry the server's Persian message.

export type Category = { id: number; slug: string; name: string; sort_order: number };
export type Media = { id: number; kind: 'image' | 'video'; url: string; poster_url?: string; alt: string; sort_order: number };
export type Variant = { id: number; size: string; color: string; stock: number };
export type Product = {
	id: number;
	slug: string;
	name: string;
	description: string;
	category_id: number | null;
	category_slug: string;
	category_name: string;
	price: number;
	compare_at_price: number | null;
	status: 'draft' | 'active' | 'archived';
	featured: boolean;
	media: Media[];
	variants: Variant[];
	in_stock: boolean;
	created_at: string;
};
export type ProductPage = { items: Product[]; total: number };
export type User = { id: number; phone: string; name: string; is_admin: boolean };
export type Shipping = {
	recipient: string;
	phone: string;
	province: string;
	city: string;
	address: string;
	postal_code: string;
};
export type OrderItem = {
	product_id: number | null;
	variant_id: number | null;
	name: string;
	size: string;
	color: string;
	unit_price: number;
	quantity: number;
};
export type OrderStatus = 'pending_payment' | 'paid' | 'shipped' | 'delivered' | 'cancelled';
export type Order = {
	id: number;
	user_phone?: string;
	status: OrderStatus;
	total: number;
	shipping: Shipping;
	note: string;
	items: OrderItem[];
	created_at: string;
};
export type ProductInput = {
	slug: string;
	name: string;
	description: string;
	category_id: number | null;
	price: number;
	compare_at_price: number | null;
	status: Product['status'];
	featured: boolean;
	variants: { size: string; color: string; stock: number }[];
};

export class ApiError extends Error {
	constructor(
		public status: number,
		message: string
	) {
		super(message);
	}
}

async function request<T>(method: string, path: string, body?: unknown): Promise<T> {
	const init: RequestInit = { method, credentials: 'same-origin', headers: {} };
	if (body instanceof FormData) {
		init.body = body;
	} else if (body !== undefined) {
		init.body = JSON.stringify(body);
		(init.headers as Record<string, string>)['Content-Type'] = 'application/json';
	}
	let res: Response;
	try {
		res = await fetch(path, init);
	} catch {
		throw new ApiError(0, 'اتصال به سرور برقرار نشد؛ اینترنت را بررسی کنید');
	}
	if (res.status === 204) return undefined as T;
	const data = await res.json().catch(() => ({}));
	if (!res.ok) throw new ApiError(res.status, data.error ?? 'خطایی رخ داد');
	return data as T;
}

const qs = (params: Record<string, string | number | boolean | undefined>) => {
	const p = new URLSearchParams();
	for (const [k, v] of Object.entries(params)) if (v !== undefined && v !== '' && v !== false) p.set(k, String(v));
	const s = p.toString();
	return s ? `?${s}` : '';
};

export const api = {
	categories: () => request<Category[]>('GET', '/api/categories'),
	products: (f: { category?: string; q?: string; featured?: boolean; sort?: string; limit?: number; offset?: number } = {}) =>
		request<ProductPage>('GET', '/api/products' + qs({ ...f, featured: f.featured ? 1 : undefined })),
	product: (slug: string) => request<Product>('GET', `/api/products/${encodeURIComponent(slug)}`),

	me: () => request<User>('GET', '/api/me'),
	login: (phone: string, password: string) => request<User>('POST', '/api/auth/login', { phone, password }),
	register: (phone: string, name: string, password: string) =>
		request<User>('POST', '/api/auth/register', { phone, name, password }),
	logout: () => request<void>('POST', '/api/auth/logout'),

	createOrder: (items: { variant_id: number; quantity: number }[], shipping: Shipping, note: string) =>
		request<Order>('POST', '/api/orders', { items, shipping, note }),
	myOrders: () => request<Order[]>('GET', '/api/orders'),

	admin: {
		products: (f: { q?: string; status?: string; limit?: number; offset?: number } = {}) =>
			request<ProductPage>('GET', '/api/admin/products' + qs(f)),
		product: (id: number) => request<Product>('GET', `/api/admin/products/${id}`),
		createProduct: (p: ProductInput) => request<Product>('POST', '/api/admin/products', p),
		updateProduct: (id: number, p: ProductInput) => request<Product>('PUT', `/api/admin/products/${id}`, p),
		deleteProduct: (id: number) => request<void>('DELETE', `/api/admin/products/${id}`),
		uploadMedia: (id: number, files: FileList | File[]) => {
			const fd = new FormData();
			for (const f of Array.from(files)) fd.append('files', f);
			return request<Media[]>('POST', `/api/admin/products/${id}/media`, fd);
		},
		updateMedia: (id: number, alt: string, sort_order: number) =>
			request<void>('PUT', `/api/admin/media/${id}`, { alt, sort_order }),
		deleteMedia: (id: number) => request<void>('DELETE', `/api/admin/media/${id}`),
		saveCategory: (c: Partial<Category>) =>
			c.id ? request<Category>('PUT', `/api/admin/categories/${c.id}`, c) : request<Category>('POST', '/api/admin/categories', c),
		deleteCategory: (id: number) => request<void>('DELETE', `/api/admin/categories/${id}`),
		orders: (status = '') => request<Order[]>('GET', '/api/admin/orders' + qs({ status })),
		setOrderStatus: (id: number, status: OrderStatus) => request<void>('PATCH', `/api/admin/orders/${id}`, { status })
	}
};
