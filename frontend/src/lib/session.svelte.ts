import type { components } from './contract.ts';

export type Permission = components['schemas']['Permission'];

/** What a role allows, and where. */
export interface Grant {
    permissions: Permission[];
    /** Whether it counts for every site, and for what has no site. */
    everySite: boolean;
    sites: number[];
}

export interface User {
    name: string;
    grants: Grant[];
    /** Whether EVCore manages the users, and not another provider. */
    managesUsers: boolean;
    /** The console of Keycloak, for its administrators. Else empty. */
    console: string;
}

/** Who uses this page. */
class Session {
    view = $state<'loading' | 'signedOut' | 'signedIn' | 'failed'>('loading');
    user = $state<User | null>(null);

    /** Whether the user has a permission somewhere. The API checks it again. */
    may(permission: Permission): boolean {
        return this.#grants(permission).some(
            ({ everySite, sites }) => everySite || sites.length > 0,
        );
    }

    /** Whether the user has a permission at a site. Null is for no site. */
    mayAt(permission: Permission, siteId: number | null): boolean {
        return this.#grants(permission).some(
            ({ everySite, sites }) =>
                everySite || (siteId !== null && sites.includes(siteId)),
        );
    }

    /** Whether the user may do all that a role allows, where it counts. */
    covers({ permissions, everySite, sites }: Grant): boolean {
        const places = everySite ? [null] : sites;
        return permissions.every((permission) =>
            places.every((siteId) => this.mayAt(permission, siteId)),
        );
    }

    #grants(permission: Permission): Grant[] {
        return (this.user?.grants ?? []).filter(({ permissions }) =>
            permissions.includes(permission),
        );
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
