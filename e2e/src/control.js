const CONTROL_PAGE = new URL('./control.html', import.meta.url);

export async function openControl(browser, { onPage } = {}) {
    const context = await browser.newContext({ viewport: null });
    const page = await context.newPage();
    let handler = () => {};
    let closed = false;
    await page.exposeFunction('__e2eWatchEvent', (event) => handler(event));
    page.once('close', () => {
        closed = true;
        handler({ type: 'closed' });
    });
    await onPage?.(page);
    await page.goto(CONTROL_PAGE.href);
    const call = (name, value) => closed
        ? Promise.resolve()
        : page.evaluate(([method, argument]) => window.__e2eWatch[method](argument), [name, value]).catch(() => {});
    return {
        onEvent: (fn) => { handler = fn; },
        begin: (view) => call('begin', view),
        step: (view) => call('step', view),
        line: (view) => call('line', view),
        input: (view) => call('input', view),
        check: (view) => call('check', view),
        waiting: (view) => call('waiting', view),
        end: (view) => call('end', view),
        close: () => context.close().catch(() => {}),
    };
}
