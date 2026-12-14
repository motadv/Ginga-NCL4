export function fakeClock(start = 1_000_000) {
    let now = start;
    let timers = [];
    return {
        now: () => now,
        setTimeout(fn, ms) {
            const timer = { at: now + ms, fn };
            timers.push(timer);
            return timer;
        },
        clearTimeout(timer) { timers = timers.filter((t) => t !== timer); },
        advance(ms) {
            now += ms;
            const due = timers.filter((t) => t.at <= now);
            timers = timers.filter((t) => t.at > now);
            for (const t of due) t.fn();
        },
    };
}
