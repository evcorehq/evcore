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
}

/** What the CSMS says about who uses the page. */
interface Me {
    user: User | null;
    managesUsers: boolean;
}

/** What a user enters to sign in. */
export interface Credentials {
    name: string;
    password: string;
    /** Replaces the password, if it is not empty. */
    newPassword: string;
}

/** Why there is no login. */
export class Refusal extends Error {
    /** Whether the user has to choose a new password. */
    readonly choosePassword: boolean;

    constructor(message: string, choosePassword = false) {
        super(message);
        this.choosePassword = choosePassword;
    }
}

/** Who uses this page. */
class Session {
    view = $state<'loading' | 'signedOut' | 'signedIn' | 'failed'>('loading');
    user = $state<User | null>(null);
    /** Whether EVCore manages the users, and not another provider. */
    managesUsers = $state(true);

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
            const me = (await response.json()) as Me;
            this.user = me.user;
            this.managesUsers = me.managesUsers;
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

    /** Signs the user in with a password, or throws a {@link Refusal}. */
    async signIn(credentials: Credentials): Promise<void> {
        let response: Response;
        try {
            response = await fetch('/auth/csms/sign-in', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify(credentials),
            });
        } catch {
            throw new Refusal('EVCore does not answer.');
        }
        if (!response.ok) {
            const refused = (await response.json().catch(() => ({
                error: `EVCore answered ${String(response.status)}.`,
                choosePassword: false,
            }))) as { error: string; choosePassword: boolean };
            throw new Refusal(refused.error, refused.choosePassword);
        }
        await this.load();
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
