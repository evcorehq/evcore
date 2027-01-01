/**
 * Asks each visitor once if the site may measure the visit, and sends the visit
 * to Google Analytics only after a yes. docs/design.md lists the events.
 */

const property = 'G-PSLQERM1TT';
const key = 'analytics-consent';
const yearInMs = 365 * 24 * 60 * 60 * 1000;
const readingTimeInMs = 1000;
const maxText = 100;

const banner = /** @type {HTMLElement} */ (document.querySelector('#consent'));
let measuring = false;

/** @returns {boolean | undefined} The answer of the last 12 months, if any. */
function savedAnswer() {
    try {
        const { accepted, time } = JSON.parse(localStorage.getItem(key) ?? '');
        return Date.now() - time < yearInMs ? accepted : undefined;
    } catch {
        return undefined;
    }
}

/** @param {boolean} accepted */
function answer(accepted) {
    banner.hidden = true;
    try {
        // A full storage can refuse the new answer, so the old one goes first.
        localStorage.removeItem(key);
        localStorage.setItem(
            key,
            JSON.stringify({ accepted, time: Date.now() }),
        );
    } catch {
        // Without storage, the answer counts for this page only.
    }
    if (accepted) {
        measure();
        return;
    }
    if (measuring) gtag('consent', 'update', { analytics_storage: 'denied' });
    deleteCookies();
    // Only a new page load removes the script of Google.
    if (measuring) location.reload();
}

// Google reads a command only as an "arguments" object, not as an array.
/** @type {(...command: unknown[]) => void} */
function gtag() {
    window.dataLayer ??= [];
    window.dataLayer.push(arguments);
}

function measure() {
    if (measuring) return;
    measuring = true;
    gtag('consent', 'default', {
        ad_storage: 'denied',
        ad_user_data: 'denied',
        ad_personalization: 'denied',
        analytics_storage: 'granted',
    });
    gtag('js', new Date());
    gtag('config', property, {
        allow_google_signals: false,
        allow_ad_personalization_signals: false,
    });
    watchVisit();

    // A copy of the site on another host does not count.
    if (location.hostname !== 'evcore.co') return;
    const script = document.createElement('script');
    script.async = true;
    script.src = `https://www.googletagmanager.com/gtag/js?id=${property}`;
    document.head.append(script);
}

function deleteCookies() {
    for (const cookie of document.cookie.split('; ')) {
        const name = cookie.split('=')[0] ?? '';
        if (!name.startsWith('_ga')) continue;
        document.cookie = `${name}=; Max-Age=0; path=/`;
        document.cookie = `${name}=; Max-Age=0; path=/; domain=${location.hostname}`;
    }
}

/** @param {Element} element */
function text(element) {
    return (element.textContent ?? '').trim().replace(/\s+/g, ' ');
}

/** @param {Element} link */
function place(link) {
    if (link.closest('header')) return 'header';
    if (link.closest('footer')) return 'footer';
    return link.closest('main') ? 'page' : 'closing';
}

/** Sends what Google Analytics does not see by itself. */
function watchVisit() {
    document.addEventListener('click', ({ target }) => {
        const link = target instanceof Element && target.closest('a');
        if (!link) return;
        const github = link.href.startsWith('https://github.com/evcorehq');
        gtag('event', github ? 'open_github' : 'click_link', {
            link_text: text(link).slice(0, maxText),
            link_url: link.href,
            link_place: place(link),
        });
    });

    document.addEventListener('copy', ({ target }) => {
        const code = target instanceof Element && target.closest('pre');
        if (!code) return;
        const line = String(getSelection()).trim().split('\n')[0] ?? '';
        gtag('event', 'copy_code', { code_text: line.slice(0, maxText) });
    });

    for (const menu of document.querySelectorAll('header [popover]')) {
        menu.addEventListener('toggle', (event) => {
            if (/** @type {ToggleEvent} */ (event).newState !== 'open') return;
            const button = document.querySelector(
                `[popovertarget="${menu.id}"]`,
            );
            if (button) gtag('event', 'open_menu', { menu_name: text(button) });
        });
    }

    /** @type {Map<Element, number>} */
    const timers = new Map();
    const sections = new IntersectionObserver((entries) => {
        for (const { target, isIntersecting } of entries) {
            clearTimeout(timers.get(target));
            if (!isIntersecting) continue;
            const send = () => {
                sections.unobserve(target);
                gtag('event', 'read_section', { section_name: text(target) });
            };
            timers.set(target, setTimeout(send, readingTimeInMs));
        }
    });
    for (const heading of document.querySelectorAll('main h2'))
        sections.observe(heading);
}

for (const button of document.querySelectorAll('[data-consent]')) {
    button.addEventListener('click', () => {
        const choice = button.getAttribute('data-consent');
        if (choice === 'ask') banner.hidden = false;
        else answer(choice === 'yes');
    });
    /** @type {HTMLElement} */ (button).hidden = false;
}

const saved = savedAnswer();
if (saved) measure();
banner.hidden = saved !== undefined;

export {};
