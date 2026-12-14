import { execFile } from 'node:child_process';
import { join } from 'node:path';
import { promisify } from 'node:util';

export async function inspectBundles(repo, bundlesDir, bundles) {
    const folders = bundles.map((bundle) => join(bundlesDir, bundle));
    const { stdout } = await promisify(execFile)(join(repo, 'scripts/in-container'), ['dev', 'go', 'run', './cmd/ncl-paths', ...folders], { cwd: join(repo, 'engine') });
    const byFolder = JSON.parse(stdout);
    const paths = Object.create(null);
    const wireInterfaces = Object.create(null);
    const wirePaths = Object.create(null);
    const mediaTypes = Object.create(null);
    const errors = [];
    bundles.forEach((bundle, i) => {
        const { paths: foundPaths = [], wirePaths: foundWirePaths = [], wireInterfaces: foundInterfaces = [], mediaTypes: foundTypes = {}, error } = byFolder[folders[i]];
        if (error) errors.push(`bundle ${bundle}: ${error}`);
        else {
            paths[bundle] = foundPaths;
            wirePaths[bundle] = foundWirePaths;
            wireInterfaces[bundle] = foundInterfaces;
            mediaTypes[bundle] = foundTypes;
        }
    });
    return { paths, wirePaths, wireInterfaces, mediaTypes, errors };
}
