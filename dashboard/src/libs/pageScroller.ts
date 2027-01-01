/** What scrolls: the element below the header (`WithHeader`). Pages do not scroll within themselves. */
export const pageScroller = () => document.querySelector<HTMLElement>('[data-page-scroller]') ?? undefined
