declare global {
    namespace App {}

    interface Window {
        /** The commands for Google Analytics. */
        dataLayer?: unknown[];
    }
}

export {};
