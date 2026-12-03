import { usePoll } from '@inertiajs/react';

import AppShell from '../../components/AppShell';

interface RuntimeSnapshot {
    go_version: string;
    num_cpu: number;
    gomaxprocs: number;
    num_goroutine: number;
    heap_alloc_mb: number;
    heap_inuse_mb: number;
    sys_mb: number;
    num_gc: number;
    uptime_seconds: number;
    total_requests: number;
    active_requests: number;
}

interface DBPoolSnapshot {
    max_open: number;
    open: number;
    in_use: number;
    idle: number;
    wait_count: number;
    wait_duration_ms: number;
    file_size_bytes: number;
}

interface QueueDepth {
    pending: number;
    delayed: number;
    reserved: number;
}

interface SpanRecord {
    trace_id: string;
    span_id: string;
    parent_id?: string;
    name: string;
    duration_ms: number;
    status: string;
    started_at: string;
    attributes?: Record<string, string>;
}

interface Props {
    runtime: RuntimeSnapshot;
    dbStats: DBPoolSnapshot;
    queue: QueueDepth;
    spans: SpanRecord[];
    envSummary: Record<string, string | boolean>;
}

export default function MonitorIndex({ runtime, dbStats, queue, spans, envSummary }: Props) {
    usePoll(2000);

    return (
        <AppShell subtitle="实时资源占用观测（每 2 秒自动局部轮询）+ OpenTelemetry 进程内 Span 追踪">
            <section className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
                <MetricCard
                    label="Go Heap Alloc / Inuse"
                    value={`${runtime.heap_alloc_mb.toFixed(2)} / ${runtime.heap_inuse_mb.toFixed(2)} MB`}
                    sub={`Sys: ${runtime.sys_mb.toFixed(2)} MB · GC: ${runtime.num_gc} 次`}
                />
                <MetricCard
                    label="活跃 Goroutines"
                    value={`${runtime.num_goroutine}`}
                    sub={`GOMAXPROCS=${runtime.gomaxprocs} · CPU=${runtime.num_cpu}`}
                />
                <MetricCard
                    label="HTTP 请求计数"
                    value={`${runtime.total_requests}`}
                    sub={`当前并发在途: ${runtime.active_requests} · 运行 ${runtime.uptime_seconds}s`}
                />
                <MetricCard
                    label="SQLite 连接池与体积"
                    value={`${(dbStats.file_size_bytes / 1024).toFixed(1)} KB`}
                    sub={`Open=${dbStats.open} InUse=${dbStats.in_use} Idle=${dbStats.idle} Wait=${dbStats.wait_count}`}
                />
            </section>

            <section className="grid gap-4 lg:grid-cols-2">
                <div className="rounded-2xl border border-slate-200 bg-white p-5 shadow-2xs">
                    <h2 className="text-sm font-semibold text-slate-900">运行架构与驱动配置</h2>
                    <dl className="mt-3 grid grid-cols-2 gap-2 text-xs">
                        {Object.entries(envSummary).map(([k, v]) => (
                            <div key={k} className="rounded-lg bg-slate-50 px-3 py-2">
                                <dt className="font-mono text-[11px] text-slate-400">{k}</dt>
                                <dd className="mt-0.5 font-semibold text-slate-800">{String(v)}</dd>
                            </div>
                        ))}
                    </dl>
                </div>

                <div className="rounded-2xl border border-slate-200 bg-white p-5 shadow-2xs">
                    <h2 className="text-sm font-semibold text-slate-900">队列实时水位 & JSON 监控端点</h2>
                    <div className="mt-3 grid grid-cols-3 gap-2 text-center text-xs">
                        <div className="rounded-lg bg-slate-50 p-3">
                            <p className="text-slate-500">Pending</p>
                            <p className="mt-1 text-xl font-semibold text-slate-900">{queue.pending}</p>
                        </div>
                        <div className="rounded-lg bg-amber-50 p-3">
                            <p className="text-amber-700">Delayed</p>
                            <p className="mt-1 text-xl font-semibold text-amber-800">{queue.delayed}</p>
                        </div>
                        <div className="rounded-lg bg-blue-50 p-3">
                            <p className="text-blue-700">Reserved</p>
                            <p className="mt-1 text-xl font-semibold text-blue-800">{queue.reserved}</p>
                        </div>
                    </div>
                    <p className="mt-3 text-xs text-slate-500">
                        压测/脚本采集端点：
                        <a
                            href="/api/metrics"
                            target="_blank"
                            rel="noreferrer"
                            className="ml-1 font-mono text-indigo-600 underline"
                        >
                            GET /api/metrics
                        </a>
                        {' · '}
                        <a href="/up" target="_blank" rel="noreferrer" className="font-mono text-emerald-600 underline">
                            GET /up
                        </a>
                    </p>
                </div>
            </section>

            <section className="rounded-2xl border border-slate-200 bg-white p-5 shadow-2xs">
                <div className="flex items-center justify-between">
                    <div>
                        <h2 className="text-base font-semibold text-slate-900">
                            OpenTelemetry 实时链路追踪（最近 35 条 Span）
                        </h2>
                        <p className="text-xs text-slate-500">
                            由框架自动埋点（HTTP 请求、SQL 查询、Cache、自定义 `tracing.Start`），进程内环形缓冲区采集
                        </p>
                    </div>
                    <span className="rounded-full bg-indigo-50 px-2.5 py-1 text-xs font-medium text-indigo-700">
                        {spans.length} spans
                    </span>
                </div>

                <div className="mt-4 overflow-x-auto">
                    <table className="w-full border-collapse text-left text-xs">
                        <thead>
                            <tr className="border-b border-slate-200 text-slate-500">
                                <th className="py-2 pr-3">Span Name</th>
                                <th className="py-2 pr-3">耗时</th>
                                <th className="py-2 pr-3">状态</th>
                                <th className="py-2 pr-3">TraceID</th>
                                <th className="py-2">关键属性</th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-slate-100 font-mono text-[11px]">
                            {spans.map((s, idx) => (
                                <tr key={`${s.span_id}-${idx}`} className="hover:bg-slate-50">
                                    <td className="py-1.5 pr-3 font-semibold text-slate-800">{s.name}</td>
                                    <td className="py-1.5 pr-3 text-slate-600">{s.duration_ms.toFixed(2)} ms</td>
                                    <td className="py-1.5 pr-3">
                                        <span
                                            className={`rounded px-1.5 py-0.5 ${
                                                s.status === 'error'
                                                    ? 'bg-rose-100 text-rose-700'
                                                    : 'bg-emerald-100 text-emerald-700'
                                            }`}
                                        >
                                            {s.status}
                                        </span>
                                    </td>
                                    <td className="py-1.5 pr-3 text-slate-400">{s.trace_id.slice(0, 12)}…</td>
                                    <td className="max-w-xs truncate py-1.5 text-slate-500">
                                        {s.attributes
                                            ? Object.entries(s.attributes)
                                                  .map(([k, v]) => `${k}=${v}`)
                                                  .join(' · ')
                                            : '-'}
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
            </section>
        </AppShell>
    );
}

function MetricCard({ label, value, sub }: { label: string; value: string; sub: string }) {
    return (
        <div className="rounded-xl border border-slate-200 bg-white p-4 shadow-2xs">
            <p className="text-xs font-medium text-slate-500">{label}</p>
            <p className="mt-1 text-xl font-semibold text-slate-900">{value}</p>
            <p className="mt-1 text-[11px] text-slate-400">{sub}</p>
        </div>
    );
}
