import '../css/app.css';
import { createInertiaApp } from '@inertiajs/react';
import { echo } from '@inertiajs/react/echo';
import { configureEcho } from '@laravel/echo-react';

let liveTransport: ReturnType<typeof echo> | undefined;

if (typeof window !== 'undefined') {
    const reverbKey = (import.meta.env.VITE_REVERB_APP_KEY as string | undefined) || 'laravel-go-demo-key';
    const reverbHost = (import.meta.env.VITE_REVERB_HOST as string | undefined) || window.location.hostname;
    const reverbPort = Number(import.meta.env.VITE_REVERB_PORT || 8080);
    const reverbScheme = (import.meta.env.VITE_REVERB_SCHEME as string | undefined) || 'http';
    const useTLS = reverbScheme === 'https';

    configureEcho({
        broadcaster: 'reverb',
        key: reverbKey,
        wsHost: reverbHost,
        wsPort: reverbPort,
        wssPort: reverbPort,
        forceTLS: useTLS,
        enabledTransports: useTLS ? ['ws', 'wss'] : ['ws'],
        namespace: false,
    });

    liveTransport = echo();
}

void createInertiaApp({
    serverHead: true,
    live: liveTransport,
    progress: {
        color: '#F53003',
    },
});
