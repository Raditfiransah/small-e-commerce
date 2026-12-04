import { browser } from '$app/env';
import type { TokenResponse } from '#lib/types.ts';

const BASE_URL = (
	(import.meta.env.VITE_API_URL as string | undefined) ?? 'http://localhost:8080/api/v1'
).replace(/\/$/, '');

const ACCESS_KEY = 'form.access';
const REFRESH_KEY = 'form.refresh';

export class ApiError extends Error {
	status: number;

	constructor(message: string, status: number) {
		super(message);
		this.name = 'ApiError';
		this.status = status;
	}
}

export function getAccessToken(): string | null {
	return browser ? localStorage.getItem(ACCESS_KEY) : null;
}

export function getRefreshToken(): string | null {
	return browser ? localStorage.getItem(REFRESH_KEY) : null;
}

export function setTokens(tokens: Pick<TokenResponse, 'access_token' | 'refresh_token'>): void {
	if (!browser) return;
	localStorage.setItem(ACCESS_KEY, tokens.access_token);
	localStorage.setItem(REFRESH_KEY, tokens.refresh_token);
}

export function clearTokens(): void {
	if (!browser) return;
	localStorage.removeItem(ACCESS_KEY);
	localStorage.removeItem(REFRESH_KEY);
}

let refreshInFlight: Promise<boolean> | null = null;

async function refreshSession(): Promise<boolean> {
	const refreshToken = getRefreshToken();
	if (!refreshToken) return false;

	if (!refreshInFlight) {
		refreshInFlight = fetch(`${BASE_URL}/auth/refresh`, {
			method: 'POST',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify({ refresh_token: refreshToken })
		})
			.then(async (response) => {
				if (!response.ok) {
					clearTokens();
					return false;
				}
				setTokens((await response.json()) as TokenResponse);
				return true;
			})
			.catch(() => false)
			.finally(() => {
				refreshInFlight = null;
			});
	}

	return refreshInFlight;
}

export async function refreshAccessToken(): Promise<boolean> {
	return refreshSession();
}

interface RequestOptions {
	method?: string;
	body?: unknown;
	auth?: boolean;
	retry?: boolean;
	headers?: Record<string, string>;
}

export async function request<T>(path: string, options: RequestOptions = {}): Promise<T> {
	const { method = 'GET', body, auth = true, retry = true } = options;
	const headers: Record<string, string> = { ...(options.headers ?? {}) };

	if (body !== undefined) headers['Content-Type'] = 'application/json';
	const token = getAccessToken();
	if (auth && token) headers.Authorization = `Bearer ${token}`;

	const response = await fetch(`${BASE_URL}${path}`, {
		method,
		headers,
		body: body === undefined ? undefined : JSON.stringify(body)
	});

	if (response.status === 401 && auth && retry && getRefreshToken()) {
		const refreshed = await refreshSession();
		if (refreshed) return request<T>(path, { ...options, retry: false });
	}

	if (response.status === 204) return undefined as T;

	const text = await response.text();
	let payload: unknown = null;
	if (text) {
		try {
			payload = JSON.parse(text);
		} catch {
			payload = text;
		}
	}

	if (!response.ok) {
		const message =
			payload && typeof payload === 'object' && 'error' in payload
				? String((payload as { error: unknown }).error)
				: `Request failed with status ${response.status}`;
		throw new ApiError(message, response.status);
	}

	return payload as T;
}

export const api = {
	get: <T>(path: string, options?: RequestOptions) =>
		request<T>(path, { ...options, method: 'GET' }),
	post: <T>(path: string, body?: unknown, options?: RequestOptions) =>
		request<T>(path, { ...options, method: 'POST', body }),
	put: <T>(path: string, body?: unknown, options?: RequestOptions) =>
		request<T>(path, { ...options, method: 'PUT', body }),
	patch: <T>(path: string, body?: unknown, options?: RequestOptions) =>
		request<T>(path, { ...options, method: 'PATCH', body }),
	del: <T>(path: string, options?: RequestOptions) =>
		request<T>(path, { ...options, method: 'DELETE' })
};

export { BASE_URL };
