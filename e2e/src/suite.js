export async function runSuite({ scenarios, runScenario, concurrency = 1, signal }) {
    const count = Math.max(1, Math.min(concurrency, scenarios.length || 1));
    const runs = new Array(scenarios.length);
    let next = 0;
    const worker = async (workerIndex) => {
        while (next < scenarios.length && !signal?.aborted) {
            const index = next++;
            runs[index] = await runScenario(scenarios[index], workerIndex);
        }
    };
    await Promise.all(Array.from({ length: count }, (_, i) => worker(i)));
    const completed = runs.filter(Boolean);
    return { runs: completed, code: !signal?.aborted && completed.every(passed) ? 0 : 1 };
}

export const passed = (run) => run.result.ok;
