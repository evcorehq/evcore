import { messageOf } from './api.ts';

export interface Page<T> {
    items: T[];
    nextPageToken: string;
}

/** How often a live page asks for news, in milliseconds. */
const interval = 5000;

/** Runs work now, and again every few seconds while the user sees the page. */
export function live(work: () => Promise<void>): () => void {
    let busy = false;
    const run = async () => {
        if (busy) return;
        busy = true;
        await work().finally(() => (busy = false));
    };
    const runVisible = () => {
        if (!document.hidden) void run();
    };

    void run();
    const timer = setInterval(runVisible, interval);
    document.addEventListener('visibilitychange', runVisible);
    return () => {
        clearInterval(timer);
        document.removeEventListener('visibilitychange', runVisible);
    };
}

/** A list of the API that grows page by page. */
export class Listing<T> {
    items = $state.raw<T[]>([]);
    loaded = $state(false);
    error = $state('');
    /** The token of the next page. Empty when there is none. */
    next = $state('');

    #pages = 1;
    /** Counts the calls, so that a slow old answer replaces nothing. */
    #call = 0;
    readonly #read: (pageToken: string) => Promise<Page<T>>;

    constructor(read: (pageToken: string) => Promise<Page<T>>) {
        this.#read = read;
    }

    /** Reads the pages that the user sees again. */
    refresh = async (): Promise<void> => {
        const call = ++this.#call;
        try {
            const items: T[] = [];
            let next = '';
            for (let page = 0; page < this.#pages; page++) {
                const answer = await this.#read(next);
                items.push(...answer.items);
                next = answer.nextPageToken;
                if (!next) break;
            }
            if (call !== this.#call) return;
            this.items = items;
            this.next = next;
            this.error = '';
            this.loaded = true;
        } catch (error) {
            if (call === this.#call) this.error = messageOf(error);
        }
    };

    /** Adds the next page. */
    more = async (): Promise<void> => {
        this.#pages++;
        await this.refresh();
    };

    /** Starts again at the first page, after a change of a filter. */
    restart = async (): Promise<void> => {
        this.#pages = 1;
        await this.refresh();
    };
}
