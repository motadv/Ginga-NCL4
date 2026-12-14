export function displayRecord(id, stage) {
    return { id, screen: { width: Math.round(stage.clientWidth), height: Math.round(stage.clientHeight) } };
}
