import { passed } from './suite.js';
import { disabledLine } from './scenarios.js';


export function buildSummary({ runs, skipped = [], outputDir }) {
    const failed = runs.filter((run) => !passed(run));
    const lines = [`${runs.length - failed.length} of ${runs.length} Scenarios passed.`];
    if (failed.length) lines.push('Failed:', ...failed.map(failureLine));
    if (skipped.length) lines.push('WARNING: disabled, so skipped:', ...skipped.map(disabledLine));
    if (outputDir) lines.push(`Run outputs: ${outputDir}`);
    return lines.join('\n');
}

const failureLine = ({ scenario, name, result }) => `- ${scenario} ${name}: ${result.reason ?? 'failed'}`;
