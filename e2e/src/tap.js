import mqtt from 'mqtt';

export const now = () => performance.timeOrigin + performance.now();

let nextTap = 0;

export async function openTap(url, onMessage) {
    const id = `${process.pid}-${++nextTap}`;
    const client = await mqtt.connectAsync(url, { clientId: `ncl-e2e-${id}`, reconnectPeriod: 0 });
    const barrier = `ncl-e2e/${id}/barrier`;
    let release = null;
    client.on('message', (topic, payload, packet) => {
        const at = now();
        if (topic === barrier) return release?.();
        onMessage({ at, topic, payload: payload.toString(), retained: packet.retain });
    });
    await client.subscribeAsync(barrier);
    return {
        subscribe: (topics) => client.subscribeAsync(topics),
        publish: (topic, payload) => client.publishAsync(topic, payload),
        sync: () => new Promise((resolve, reject) => {
            const closed = () => finish(new Error('the broker tap closed before its barrier'));
            const timer = setTimeout(() => finish(new Error('the broker tap did not receive its barrier within 5 s')), 5000);
            function finish(err) {
                release = null;
                client.off('close', closed);
                clearTimeout(timer);
                if (err) reject(err);
                else resolve();
            }
            release = finish;
            client.once('close', closed);
            if (client.connected) client.publish(barrier, '');
            else closed();
        }),
        close: () => client.endAsync(),
    };
}
