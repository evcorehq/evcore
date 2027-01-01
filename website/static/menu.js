/** Closes a menu after a click on a link to a section of the same page. */
for (const menu of document.querySelectorAll('header [popover]')) {
    menu.addEventListener('click', ({ target }) => {
        if (target instanceof Element && target.closest('a'))
            /** @type {HTMLElement} */ (menu).hidePopover();
    });
}

export {};
