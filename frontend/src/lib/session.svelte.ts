export type Role = 'admin' | 'operator' | 'viewer' | '';

export interface User {
    name: string;
    role: Role;
    /** Where an admin manages the users. Empty when there is no such page. */
    usersPage: string;
}

/** Who uses this page. */
class Session {
    view = $state<'loading' | 'signedOut' | 'signedIn' | 'failed'>('loading');
    user = $state<User | null>(null);

    /** Whether the user may change something. The API checks it again. */
    mayChange = $derived(
        this.user?.role === 'admin' || this.user?.role === 'operator',
    );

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
