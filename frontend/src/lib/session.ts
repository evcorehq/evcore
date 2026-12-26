export type Role = 'admin' | 'operator' | 'viewer' | '';

export interface User {
    name: string;
    role: Role;
    /** Where an admin manages the users. Empty when there is no such page. */
    usersPage: string;
}

/** Returns who is signed in, or null when nobody is. */
export async function currentUser(): Promise<User | null> {
    const response = await fetch('/api/me');
    if (!response.ok) throw new Error(`/api/me: ${String(response.status)}`);
    return (await response.json()) as User | null;
}

/** Signs the user out here, then at the provider of the sign-in. */
export async function signOut(): Promise<void> {
    const response = await fetch('/auth/csms/sign-out', { method: 'POST' });
    if (!response.ok) throw new Error(`sign-out: ${String(response.status)}`);
    const { next } = (await response.json()) as { next: string };
    location.assign(next);
}
