/** The repository of the product. */
export const repository = 'https://github.com/evcorehq/evcore';

/** A page of the documentation, which is in the repository. */
export function file(path: string): string {
    return `${repository}/blob/main/${path}`;
}

export interface Link {
    name: string;
    /** A path of this site, such as /platform/, or a whole address. */
    href: string;
}

export interface Group {
    name: string;
    links: Link[];
}

export interface Menu {
    name: string;
    id: string;
    groups: Group[];
    /** The link in the coloured part of the menu. */
    feature: Link & { text: string; action: string };
}

const octane = {
    name: 'Octane',
    href: 'https://evcorehq.github.io/octane/',
};
const virtualEvse = {
    name: 'virtual-evse',
    href: 'https://evcorehq.github.io/virtual-evse/',
};

export const menus: Menu[] = [
    {
        name: 'Platform',
        id: 'menu-platform',
        groups: [
            {
                name: 'Operate',
                links: [
                    { name: 'Stations', href: '/platform/#stations' },
                    { name: 'Charging sessions', href: '/platform/#sessions' },
                    { name: 'Tokens', href: '/platform/#tokens' },
                ],
            },
            {
                name: 'Secure',
                links: [
                    { name: 'Roles and permissions', href: '/security/#roles' },
                    { name: 'Certificates', href: '/security/#certificates' },
                    { name: 'Audit log', href: '/security/#audit' },
                ],
            },
            {
                name: 'Build',
                links: [
                    { name: 'JSON API', href: '/platform/#api' },
                    { name: 'Replaceable parts', href: '/platform/#parts' },
                ],
            },
        ],
        feature: {
            name: 'One package, the whole platform',
            text: 'The OCPP engine and the CSMS install together.',
            action: 'Explore the platform',
            href: '/platform/',
        },
    },
    {
        name: 'Solutions',
        id: 'menu-solutions',
        groups: [
            {
                name: 'Who it is for',
                links: [
                    {
                        name: 'Charge point operators',
                        href: '/solutions/#operators',
                    },
                    { name: 'Fleets and depots', href: '/solutions/#fleets' },
                    { name: 'Software teams', href: '/solutions/#teams' },
                ],
            },
        ],
        feature: {
            name: 'Your network, on your server',
            text: 'See how EVcore fits the way you charge.',
            action: 'See the solutions',
            href: '/solutions/',
        },
    },
    {
        name: 'Resources',
        id: 'menu-resources',
        groups: [
            {
                name: 'Learn',
                links: [
                    { name: 'Get started', href: '/get-started/' },
                    { name: 'Documentation', href: file('README.md') },
                    { name: 'Design', href: file('docs/design.md') },
                    { name: 'Changelog', href: file('CHANGELOG.md') },
                ],
            },
            { name: 'Test tools', links: [octane, virtualEvse] },
        ],
        feature: {
            name: 'What works today, and what comes next',
            text: 'EVcore is in development. Follow the work.',
            action: 'Read the roadmap',
            href: '/roadmap/',
        },
    },
    {
        name: 'Company',
        id: 'menu-company',
        groups: [
            {
                name: 'EVcore',
                links: [
                    { name: 'About', href: '/company/' },
                    { name: 'Open source', href: '/open-source/' },
                    { name: 'Roadmap', href: '/roadmap/' },
                    { name: 'Contact', href: '/company/#contact' },
                ],
            },
        ],
        feature: {
            name: 'The specification comes first',
            text: 'How we decide what EVcore does.',
            action: 'About EVcore',
            href: '/company/',
        },
    },
];

export const footer: Group[] = [
    {
        name: 'Platform',
        links: [
            { name: 'Overview', href: '/platform/' },
            { name: 'Security', href: '/security/' },
            { name: 'JSON API', href: '/platform/#api' },
            { name: 'Replaceable parts', href: '/platform/#parts' },
        ],
    },
    {
        name: 'Solutions',
        links: [
            { name: 'Charge point operators', href: '/solutions/#operators' },
            { name: 'Fleets and depots', href: '/solutions/#fleets' },
            { name: 'Software teams', href: '/solutions/#teams' },
        ],
    },
    {
        name: 'Resources',
        links: [
            { name: 'Get started', href: '/get-started/' },
            { name: 'Documentation', href: file('README.md') },
            { name: 'Changelog', href: file('CHANGELOG.md') },
            octane,
            virtualEvse,
        ],
    },
    {
        name: 'Company',
        links: [
            { name: 'About', href: '/company/' },
            { name: 'Open source', href: '/open-source/' },
            { name: 'Roadmap', href: '/roadmap/' },
            { name: 'Contact', href: '/company/#contact' },
            { name: 'Privacy', href: '/privacy/' },
        ],
    },
];
