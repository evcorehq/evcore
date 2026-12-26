import type { components } from './contract.ts';

export type Permission = components['schemas']['Permission'];

export interface User {
    name: string;
    permissions: Permission[];
    /** Whether EVCore manages the users, and not another provider. */
    managesUsers: boolean;
    /** The console of Keycloak, for its administrators. Else empty. */
    console: string;
}

/** Who uses this page. */
class Session {
    view = $state<'loading' | 'signedOut' | 'signedIn' | 'failed'>('loading');
    user = $state<User | null>(null);

    /** Whether the user has a permission. The API checks it again. */
    may(permission: Permission): boolean {
        return this.user?.permissions.includes(permission) ?? false;
    }

    /** Asks the CSMS who is signed in. */
    async load(): Promise<void> {
        try {
            const response = await fetch('/api/me');
            if (!response.ok) throw new Error(String(response.status));
            this.user = (await response.json()) as User | null;
            this.view = this.user ? 'signedIn' : 'signedOut';
        } catch {
            this.view = 'failed';
        }
    }

    /** Notes that the CSMS does not know the user any more. */
    expire(): void {
        this.user = null;
        this.view = 'signedOut';
    }

    /** Signs the user out here, then at the provider of the sign-in. */
    async signOut(): Promise<void> {
        try {
            const response = await fetch('/auth/csms/sign-out', {
                method: 'POST',
            });
            if (!response.ok) throw new Error(String(response.status));
            const { next } = (await response.json()) as { next: string };
            location.assign(next);
        } catch {
            this.view = 'failed';
        }
    }
}

export const session = new Session();
