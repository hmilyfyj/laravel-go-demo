import { Link, usePage } from '@inertiajs/react';
import { echoIsConfigured, useConnectionStatus } from '@laravel/echo-react';
import type { ReactNode } from 'react';

export interface SharedUser {
    id: number;
    name: string;
    email: string;
    is_admin: boolean;
}

export interface SharedProps {
    name?: string;
    auth?: {
        user: SharedUser | null;
    };
    features?: {
        compact_cards: boolean;
        show_advanced_meta: boolean;
    };
    reverb?: {
        enabled: boolean;
        key: string;
        host: string;
        port: number;
        scheme: string;
    };
    [key: string]: unknown;
}

function WsBadge({ enabled }: { enabled: boolean }) {
    if (!enabled || typeof window === 'undefined' || !echoIsConfigured()) {
        return (
            <span className="rounded-full bg-slate-100 px-2 py-0.5 text-[11px] font-medium text-slate-500">WS Off</span>
        );
    }

    return <WsLiveBadge />;
}

function WsLiveBadge() {
    const status = useConnectionStatus();
    const isConnected = status === 'connected';
    return (
        <span
            title={`Reverb WebSocket: ${status}`}
            className={`inline-flex items-center gap-1 rounded-full px-2 py-0.5 text-[11px] font-medium ${
                isConnected
                    ? 'bg-emerald-50 text-emerald-700 ring-1 ring-inset ring-emerald-600/20'
                    : 'bg-amber-50 text-amber-700 ring-1 ring-inset ring-amber-600/20'
            }`}
        >
            <span className={`size-1.5 rounded-full ${isConnected ? 'bg-emerald-500' : 'bg-amber-500'}`} />
            {isConnected ? 'Reverb Live' : `WS: ${status}`}
        </span>
    );
}

const NAV_ITEMS = [
    { href: '/', label: '任务清单', match: (u: string) => u === '/' || u.startsWith('/?') },
    { href: '/lab', label: '队列与工作流', match: (u: string) => u.startsWith('/lab') },
    { href: '/monitor', label: '资源与并发追踪', match: (u: string) => u.startsWith('/monitor') },
    {
        href: '/security',
        label: '认证/存储/通知',
        match: (u: string) => u.startsWith('/security') || u.startsWith('/login'),
    },
];

export function readCsrfToken(): string {
    if (typeof document === 'undefined') return '';
    const match = document.cookie.match(/(?:^|;\s*)XSRF-TOKEN=([^;]+)/);
    return match ? decodeURIComponent(match[1]) : '';
}

export default function AppShell({ subtitle, children }: { subtitle?: string; children: ReactNode }) {
    const page = usePage<SharedProps>();
    const toast = page.flash?.toast;
    const user = page.props.auth?.user ?? null;
    const reverbEnabled = Boolean(page.props.reverb?.enabled);

    return (
        <div className="min-h-screen bg-slate-50 text-slate-900">
            <header className="sticky top-0 z-20 border-b border-slate-200 bg-white/95 backdrop-blur">
                <div className="mx-auto flex max-w-5xl flex-wrap items-center justify-between gap-3 px-5 py-3">
                    <div className="flex items-center gap-3">
                        <Link
                            href="/"
                            className="inline-flex size-8 items-center justify-center rounded-lg bg-[#F53003] text-sm font-semibold text-white shadow-xs"
                        >
                            LG
                        </Link>
                        <div>
                            <div className="flex items-center gap-2">
                                <span className="text-sm font-semibold tracking-tight text-slate-900">
                                    Laravel Go 全栈能力实验室
                                </span>
                                <WsBadge enabled={reverbEnabled} />
                            </div>
                            {subtitle && <p className="text-[11px] text-slate-500">{subtitle}</p>}
                        </div>
                    </div>

                    <nav className="flex flex-wrap items-center gap-1.5 text-xs font-medium">
                        {NAV_ITEMS.map((item) => {
                            const active = item.match(page.url);
                            return (
                                <Link
                                    key={item.href}
                                    href={item.href}
                                    prefetch
                                    className={`rounded-lg px-2.5 py-1.5 transition ${
                                        active
                                            ? 'bg-slate-900 text-white'
                                            : 'text-slate-600 hover:bg-slate-100 hover:text-slate-900'
                                    }`}
                                >
                                    {item.label}
                                </Link>
                            );
                        })}
                        <Link
                            href="/welcome"
                            className="rounded-lg border border-slate-200 px-2 py-1.5 text-slate-500 transition hover:bg-slate-50 hover:text-slate-800"
                        >
                            Welcome
                        </Link>
                        <Link
                            href="/security"
                            className={`rounded-lg border px-2 py-1.5 ${
                                user
                                    ? 'border-indigo-200 bg-indigo-50 text-indigo-700'
                                    : 'border-slate-200 bg-white text-slate-500'
                            }`}
                        >
                            {user ? `${user.name}${user.is_admin ? ' · Admin' : ''}` : '访客'}
                        </Link>
                    </nav>
                </div>
            </header>

            <main className="mx-auto flex max-w-5xl flex-col gap-6 px-5 py-6">
                {typeof toast === 'string' && (
                    <div
                        role="status"
                        className="flex items-center justify-between rounded-xl border border-emerald-200 bg-emerald-50 px-4 py-2.5 text-sm font-medium text-emerald-800 shadow-2xs"
                    >
                        <span>{toast}</span>
                        <span className="text-xs text-emerald-600">Inertia Flash</span>
                    </div>
                )}

                {children}
            </main>
        </div>
    );
}
