import type { Permission } from './session.svelte.ts';

/** The words for each permission, in the order of the screens. */
export const permissionWords: Record<Permission, string> = {
    'stations.read': 'See the stations',
    'stations.write': 'Add, move and delete stations',
    'stations.secure': 'Change the security of a station',
    'stations.command': 'Send any command to a station',
    'charging.control': 'Start and stop charges, and unlock connectors',
    'sites.read': 'See the sites',
    'sites.write': 'Change the sites',
    'tokens.read': 'See the tokens',
    'tokens.write': 'Change the tokens',
    'sessions.read': 'See the sessions',
    'audit.read': 'See the audit log',
    'users.read': 'See the users and the roles',
    'users.write': 'Change the users',
    'roles.write': 'Change the roles',
};

/** The permissions for what a site has. The other ones need every site. */
export const sitePermissions: Permission[] = [
    'stations.read',
    'stations.write',
    'stations.secure',
    'stations.command',
    'charging.control',
    'sites.read',
    'sites.write',
    'sessions.read',
];

/** Every permission. */
export const permissions = Object.keys(permissionWords) as Permission[];
