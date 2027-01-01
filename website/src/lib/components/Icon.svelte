<script lang="ts" module>
    const shapes = {
        bolt: 'M14 2 4 14h7l-1 8 10-12h-7z',
        station:
            'M4 21V5a2 2 0 0 1 2-2h7a2 2 0 0 1 2 2v16M2 21h15M7 7h5M15 12h2a2 2 0 0 1 2 2v3a1.5 1.5 0 0 0 3 0V9l-3-3',
        card: 'M3 5h18v14H3zM3 10h18M7 15h4',
        clock: 'M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18M12 7v5l3 2',
        shield: 'M12 3 4 6v6c0 5 3.5 8 8 9 4.5-1 8-4 8-9V6zM9 12l2 2 4-4',
        users: 'M9 11a4 4 0 1 0 0-8 4 4 0 0 0 0 8M2 21v-2a5 5 0 0 1 5-5h4a5 5 0 0 1 5 5v2M16 3.5a4 4 0 0 1 0 7M18 14.5a5 5 0 0 1 4 4.5v2',
        code: 'm8 7-5 5 5 5M16 7l5 5-5 5M14 4l-4 16',
        certificate:
            'M4 4h16v12h-5M9 16H4V4M8 8h8M12 12a3 3 0 1 0 0 6 3 3 0 0 0 0-6M10 17.5V22l2-1 2 1v-4.5',
        list: 'M4 6h2M4 12h2M4 18h2M10 6h10M10 12h10M10 18h10',
        database:
            'M4 6c0-1.7 3.6-3 8-3s8 1.3 8 3-3.6 3-8 3-8-1.3-8-3M4 6v12c0 1.7 3.6 3 8 3s8-1.3 8-3V6M4 12c0 1.7 3.6 3 8 3s8-1.3 8-3',
        key: 'M8 11a4 4 0 1 0 0 8 4 4 0 0 0 0-8M11 12l9-9M17 6l3 3M14 9l2 2',
    };

    export type IconName = keyof typeof shapes;
</script>

<script lang="ts">
    const { name, size = 24 }: { name: IconName; size?: number } = $props();
</script>

<svg
    viewBox="0 0 24 24"
    width={size}
    height={size}
    fill="none"
    stroke="currentColor"
    stroke-width="1.6"
    stroke-linecap="square"
    aria-hidden="true"
>
    <path d={shapes[name]} />
</svg>
