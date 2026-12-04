import { browser } from '$app/env';
import { api, clearTokens, getAccessToken, getRefreshToken, refreshAccessToken, setTokens } from '#lib/api.ts';
import type { TokenResponse, User } from '#lib/types.ts';

class AuthStore {
	user = $state<User | null>(null);
	loading = $state(true);

	private initPromise: Promise<void> | null = null;

	get isAuthenticated(): boolean {
		return this.user !== null;
	}

	get isAdmin(): boolean {
		return this.user?.role === 'ADMIN' || this.user?.role === 'SUPER_ADMIN';
	}

	async init(): Promise<void> {
		if (!browser) return;
		if (this.initPromise) return this.initPromise;

		this.initPromise = (async () => {
			this.loading = true;
			try {
				if (getAccessToken() || getRefreshToken()) {
					await this.loadProfile();
				}
			} catch {
				this.user = null;
				clearTokens();
			} finally {
				this.loading = false;
			}
		})();

		return this.initPromise;
	}

	async loadProfile(): Promise<User> {
		let session = await api.get<{ user_id: string; role: User['role'] }>('/auth/validate');
		const profile = await api.get<User>(`/users/${session.user_id}`);

		if (profile.role !== session.role) {
			const refreshed = await refreshAccessToken();
			if (refreshed) {
				session = await api.get<{ user_id: string; role: User['role'] }>('/auth/validate');
			}
		}

		this.user = { ...profile, role: session.role };
		return this.user;
	}

	async login(email: string, password: string): Promise<void> {
		const tokens = await api.post<TokenResponse>(
			'/auth/login',
			{ email, password },
			{ auth: false }
		);
		setTokens(tokens);
		try {
			await this.loadProfile();
		} catch (error) {
			clearTokens();
			this.user = null;
			throw error;
		}
	}

	async register(name: string, email: string, password: string): Promise<void> {
		await api.post(
			'/auth/register',
			{ name, email, password },
			{ auth: false }
		);
		await this.login(email, password);
	}

	logout(): void {
		this.user = null;
		clearTokens();
	}
}

export const auth = new AuthStore();
