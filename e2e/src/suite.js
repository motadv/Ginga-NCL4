export async function runSuite({ scenarios, runScenario }) {
    const runs = [];
    for (const scenario of scenarios) runs.push(await runScenario(scenario));
    return { runs, code: runs.every(passed) ? 0 : 1 };
}

export const passed = (run) => run.result.ok;
