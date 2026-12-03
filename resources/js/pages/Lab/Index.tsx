import { router, useForm, usePoll } from '@inertiajs/react';
import { type FormEvent, useState } from 'react';

import AppShell, { readCsrfToken } from '../../components/AppShell';

interface QueueSnapshot {
    pending: number;
    delayed: number;
    reserved: number;
    failed: number;
}

interface FailedJobView {
    id: string;
    name: string;
    queue: string;
    error: string;
    failed_at: string;
}

interface BatchRow {
    id: string;
    name: string | null;
    total_jobs: number;
    pending_jobs: number;
    failed_jobs: number;
    created_at: string;
    finished_at: string | null;
}

interface WorkflowStep {
    name: string;
    kind: string;
    status: string;
    tries: number;
}

interface WorkflowView {
    id: string;
    name: string;
    status: string;
    attributes: Record<string, string>;
    waiting_for: string[];
    steps: WorkflowStep[];
    output?: string;
    error?: string;
    started_at: string;
    ended_at?: string;
}

interface ActivityLog {
    id: number;
    category: string;
    title: string;
    detail: string | null;
    created_at: string;
}

interface Props {
    queueStats: QueueSnapshot;
    failedJobs: FailedJobView[];
    batches: BatchRow[];
    workflowRuns: WorkflowView[];
    activities: ActivityLog[];
    scheduleLogs: ActivityLog[];
}

interface ConcurrencyResult {
    tasks: number;
    step_delay_ms: number;
    sequential_ms: number;
    concurrent_ms: number;
    speedup: number;
    trace_id: string;
    background: string;
}

function fmtTime(iso?: string | null): string {
    if (!iso) return '';
    const d = new Date(iso);
    if (Number.isNaN(d.getTime())) return iso;
    return d.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit', second: '2-digit' });
}

export default function LabIndex({ queueStats, failedJobs, batches, workflowRuns, activities, scheduleLogs }: Props) {
    usePoll(3000);

    const jobForm = useForm({
        label: '异步报表生成',
        delay_sec: 0,
        should_fail: false,
    });

    const wfForm = useForm({
        title: '生产发布审批单',
    });

    const [concLoading, setConcLoading] = useState(false);
    const [concResult, setConcResult] = useState<ConcurrencyResult | null>(null);
    const [throttleLog, setThrottleLog] = useState<string[]>([]);

    function submitJob(event: FormEvent) {
        event.preventDefault();
        jobForm.post('/lab/jobs', { preserveScroll: true });
    }

    function submitWorkflow(event: FormEvent) {
        event.preventDefault();
        wfForm.post('/lab/workflows', { preserveScroll: true });
    }

    async function runConcurrencyTest() {
        setConcLoading(true);
        try {
            const resp = await fetch('/lab/concurrency', {
                method: 'POST',
                headers: {
                    Accept: 'application/json',
                    'Content-Type': 'application/json',
                    'X-XSRF-TOKEN': readCsrfToken(),
                },
                body: '{}',
            });
            const data = (await resp.json()) as ConcurrencyResult;
            setConcResult(data);
            router.reload({ only: ['activities'] });
        } finally {
            setConcLoading(false);
        }
    }

    async function sendThrottlePing() {
        const resp = await fetch('/lab/throttle-ping', {
            method: 'POST',
            headers: {
                Accept: 'application/json',
                'Content-Type': 'application/json',
                'X-XSRF-TOKEN': readCsrfToken(),
            },
            body: '{}',
        });
        const remaining = resp.headers.get('X-RateLimit-Remaining') ?? '-';
        const retryAfter = resp.headers.get('Retry-After');
        const line = `[${new Date().toLocaleTimeString('zh-CN')}] HTTP ${resp.status} · Remaining=${remaining}${
            retryAfter ? ` · Retry-After=${retryAfter}s` : ''
        }`;
        setThrottleLog((prev) => [line, ...prev].slice(0, 8));
    }

    return (
        <AppShell subtitle="SQLite 驱动真实 Worker (queue:work --concurrency=4) + Durable Workflows + task.Run + Scheduler">
            <section className="grid gap-4 lg:grid-cols-2">
                <div className="flex flex-col gap-4 rounded-2xl border border-slate-200 bg-white p-5 shadow-2xs">
                    <div className="flex items-center justify-between">
                        <div>
                            <h2 className="text-base font-semibold text-slate-900">1. Queues 异步队列</h2>
                            <p className="text-xs text-slate-500">独立 Worker 容器消费 SQLite `jobs` / `job_batches`</p>
                        </div>
                        <div className="flex gap-1.5 text-[11px] font-medium">
                            <span className="rounded bg-slate-100 px-2 py-0.5">待处理 {queueStats.pending}</span>
                            <span className="rounded bg-amber-50 px-2 py-0.5 text-amber-700">
                                延时 {queueStats.delayed}
                            </span>
                            <span className="rounded bg-blue-50 px-2 py-0.5 text-blue-700">
                                运行中 {queueStats.reserved}
                            </span>
                            <span className="rounded bg-rose-50 px-2 py-0.5 text-rose-700">
                                失败 {queueStats.failed}
                            </span>
                        </div>
                    </div>

                    <form onSubmit={submitJob} className="flex flex-col gap-2.5 rounded-xl bg-slate-50 p-3">
                        <div className="grid gap-2 sm:grid-cols-[1fr_90px]">
                            <input
                                type="text"
                                value={jobForm.data.label}
                                onChange={(e) => jobForm.setData('label', e.target.value)}
                                className="rounded-lg border border-slate-300 bg-white px-2.5 py-1.5 text-xs"
                                placeholder="任务名称"
                            />
                            <input
                                type="number"
                                min={0}
                                max={30}
                                value={jobForm.data.delay_sec}
                                onChange={(e) => jobForm.setData('delay_sec', Number(e.target.value))}
                                className="rounded-lg border border-slate-300 bg-white px-2.5 py-1.5 text-xs"
                                title="延时秒数"
                            />
                        </div>
                        <div className="flex flex-wrap items-center justify-between gap-2">
                            <label className="flex items-center gap-1.5 text-xs text-slate-600">
                                <input
                                    type="checkbox"
                                    checked={jobForm.data.should_fail}
                                    onChange={(e) => jobForm.setData('should_fail', e.target.checked)}
                                    className="accent-rose-600"
                                />
                                首次模拟失败（进 `failed_jobs` 演示重试）
                            </label>
                            <button
                                type="submit"
                                disabled={jobForm.processing}
                                className="rounded-lg bg-slate-900 px-3 py-1.5 text-xs font-medium text-white hover:bg-slate-800"
                            >
                                派发单任务
                            </button>
                        </div>
                        {jobForm.errors.label && <p className="text-xs text-rose-600">{jobForm.errors.label}</p>}
                    </form>

                    <div className="flex flex-wrap gap-2">
                        <button
                            type="button"
                            onClick={() => router.post('/lab/chains', {}, { preserveScroll: true })}
                            className="rounded-lg border border-indigo-200 bg-indigo-50 px-3 py-1.5 text-xs font-medium text-indigo-700 hover:bg-indigo-100"
                        >
                            派发 3 步 Job Chain（串行）
                        </button>
                        <button
                            type="button"
                            onClick={() => router.post('/lab/batches', {}, { preserveScroll: true })}
                            className="rounded-lg border border-emerald-200 bg-emerald-50 px-3 py-1.5 text-xs font-medium text-emerald-700 hover:bg-emerald-100"
                        >
                            派发 5 分片 Job Batch（并发 + 回调）
                        </button>
                    </div>

                    {batches.length > 0 && (
                        <div className="flex flex-col gap-2">
                            <p className="text-xs font-semibold text-slate-700">最近 Job Batches</p>
                            {batches.map((b) => {
                                const done = b.total_jobs - b.pending_jobs;
                                const pct = b.total_jobs > 0 ? Math.round((done / b.total_jobs) * 100) : 0;
                                return (
                                    <div
                                        key={b.id}
                                        className="rounded-lg border border-slate-100 bg-slate-50 p-2.5 text-xs"
                                    >
                                        <div className="flex justify-between">
                                            <span className="font-medium text-slate-800">
                                                {b.name ?? b.id.slice(0, 8)}
                                            </span>
                                            <span className="text-slate-500">
                                                {done}/{b.total_jobs} ({pct}%)
                                            </span>
                                        </div>
                                        <div className="mt-1.5 h-1.5 overflow-hidden rounded-full bg-slate-200">
                                            <div
                                                className="h-full bg-emerald-500 transition-all"
                                                style={{ width: `${pct}%` }}
                                            />
                                        </div>
                                    </div>
                                );
                            })}
                        </div>
                    )}

                    {failedJobs.length > 0 && (
                        <div className="flex flex-col gap-2">
                            <p className="text-xs font-semibold text-rose-700">失败任务队列（failed_jobs）</p>
                            {failedJobs.map((fj) => (
                                <div
                                    key={fj.id}
                                    className="flex items-start justify-between gap-2 rounded-lg border border-rose-200 bg-rose-50/60 p-2.5 text-xs"
                                >
                                    <div className="min-w-0">
                                        <p className="font-medium text-rose-900">{fj.name}</p>
                                        <p className="truncate text-[11px] text-rose-700">{fj.error}</p>
                                    </div>
                                    <div className="flex shrink-0 gap-1">
                                        <button
                                            type="button"
                                            onClick={() =>
                                                router.post(
                                                    `/lab/failed-jobs/${fj.id}/retry`,
                                                    {},
                                                    { preserveScroll: true },
                                                )
                                            }
                                            className="rounded bg-slate-900 px-2 py-1 text-[11px] text-white"
                                        >
                                            重试
                                        </button>
                                        <button
                                            type="button"
                                            onClick={() =>
                                                router.delete(`/lab/failed-jobs/${fj.id}`, { preserveScroll: true })
                                            }
                                            className="rounded border border-rose-300 px-2 py-1 text-[11px] text-rose-700"
                                        >
                                            删
                                        </button>
                                    </div>
                                </div>
                            ))}
                        </div>
                    )}
                </div>

                <div className="flex flex-col gap-4 rounded-2xl border border-slate-200 bg-white p-5 shadow-2xs">
                    <div>
                        <h2 className="text-base font-semibold text-slate-900">2. Durable Workflows（持久化工作流）</h2>
                        <p className="text-xs text-slate-500">
                            单 Go 方法编排：提交检查点 → `run.Sleep(3s)` → `run.WaitFor` 等待人工决策 → 自动建任务 +
                            通知
                        </p>
                    </div>

                    <form onSubmit={submitWorkflow} className="flex gap-2">
                        <input
                            type="text"
                            value={wfForm.data.title}
                            onChange={(e) => wfForm.setData('title', e.target.value)}
                            className="grow rounded-lg border border-slate-300 px-3 py-1.5 text-xs"
                            placeholder="输入审批单标题"
                        />
                        <button
                            type="submit"
                            disabled={wfForm.processing}
                            className="rounded-lg bg-slate-900 px-3 py-1.5 text-xs font-medium text-white hover:bg-slate-800"
                        >
                            启动 Workflow
                        </button>
                    </form>

                    {workflowRuns.length === 0 ? (
                        <p className="rounded-xl border border-dashed border-slate-200 p-6 text-center text-xs text-slate-400">
                            暂无 Workflow 运行记录，点击上方启动一条审批流（休眠与挂起期间重启容器仍会续跑）。
                        </p>
                    ) : (
                        <div className="flex flex-col gap-2.5">
                            {workflowRuns.map((wf) => {
                                const waiting = wf.waiting_for && wf.waiting_for.length > 0;
                                return (
                                    <div
                                        key={wf.id}
                                        className="rounded-xl border border-slate-200 bg-slate-50/70 p-3 text-xs"
                                    >
                                        <div className="flex flex-wrap items-center justify-between gap-2">
                                            <div>
                                                <span className="font-semibold text-slate-900">
                                                    {wf.attributes?.title || wf.name}
                                                </span>
                                                <span className="ml-2 font-mono text-[11px] text-slate-400">
                                                    {wf.id.slice(0, 8)}
                                                </span>
                                            </div>
                                            <span
                                                className={`rounded-full px-2 py-0.5 text-[11px] font-medium ${
                                                    wf.status === 'completed'
                                                        ? 'bg-emerald-100 text-emerald-700'
                                                        : waiting
                                                          ? 'bg-amber-100 text-amber-800'
                                                          : 'bg-indigo-100 text-indigo-700'
                                                }`}
                                            >
                                                {wf.status} · {wf.attributes?.phase || '-'}
                                            </span>
                                        </div>

                                        {wf.steps.length > 0 && (
                                            <ul className="mt-2 flex flex-col gap-1 border-l-2 border-slate-200 pl-2.5 text-[11px]">
                                                {wf.steps.map((s, i) => (
                                                    <li
                                                        key={`${s.name}-${i}`}
                                                        className="flex justify-between text-slate-600"
                                                    >
                                                        <span>{s.name}</span>
                                                        <span className="font-mono text-slate-400">{s.status}</span>
                                                    </li>
                                                ))}
                                            </ul>
                                        )}

                                        {waiting && (
                                            <div className="mt-2.5 flex flex-wrap gap-2">
                                                <button
                                                    type="button"
                                                    onClick={() =>
                                                        router.post(
                                                            `/lab/workflows/${wf.id}/decision`,
                                                            { decision: 'approved' },
                                                            { preserveScroll: true },
                                                        )
                                                    }
                                                    className="rounded-lg bg-emerald-600 px-3 py-1 text-xs font-medium text-white hover:bg-emerald-700"
                                                >
                                                    批准（自动创建 Task）
                                                </button>
                                                <button
                                                    type="button"
                                                    onClick={() =>
                                                        router.post(
                                                            `/lab/workflows/${wf.id}/decision`,
                                                            { decision: 'rejected' },
                                                            { preserveScroll: true },
                                                        )
                                                    }
                                                    className="rounded-lg bg-rose-600 px-3 py-1 text-xs font-medium text-white hover:bg-rose-700"
                                                >
                                                    驳回
                                                </button>
                                                <button
                                                    type="button"
                                                    onClick={() =>
                                                        router.delete(`/lab/workflows/${wf.id}`, {
                                                            preserveScroll: true,
                                                        })
                                                    }
                                                    className="rounded-lg border border-slate-300 px-2.5 py-1 text-xs text-slate-600"
                                                >
                                                    取消
                                                </button>
                                            </div>
                                        )}

                                        {wf.output && (
                                            <pre className="mt-2 overflow-x-auto rounded bg-white p-2 font-mono text-[11px] text-slate-700">
                                                {wf.output}
                                            </pre>
                                        )}
                                    </div>
                                );
                            })}
                        </div>
                    )}
                </div>
            </section>

            <section className="grid gap-4 lg:grid-cols-2">
                <div className="flex flex-col gap-3 rounded-2xl border border-slate-200 bg-white p-5 shadow-2xs">
                    <div className="flex items-center justify-between">
                        <div>
                            <h2 className="text-base font-semibold text-slate-900">
                                3. 受管并发 `task.Run` + `r.Background`
                            </h2>
                            <p className="text-xs text-slate-500">
                                4 路 I/O+DB 子任务串行 vs 并发实测，并附带响应后异步写库
                            </p>
                        </div>
                        <button
                            type="button"
                            disabled={concLoading}
                            onClick={() => void runConcurrencyTest()}
                            className="rounded-lg bg-slate-900 px-3 py-1.5 text-xs font-medium text-white hover:bg-slate-800 disabled:opacity-50"
                        >
                            {concLoading ? '测试中...' : '立即实测'}
                        </button>
                    </div>

                    {concResult && (
                        <div className="flex flex-col gap-2 rounded-xl bg-slate-50 p-3 text-xs">
                            <div className="flex justify-between">
                                <span>串行 4 路总耗时</span>
                                <span className="font-mono font-semibold text-rose-600">
                                    {concResult.sequential_ms.toFixed(1)} ms
                                </span>
                            </div>
                            <div className="h-2 overflow-hidden rounded-full bg-slate-200">
                                <div className="h-full bg-rose-500" style={{ width: '100%' }} />
                            </div>
                            <div className="flex justify-between">
                                <span>`task.Run` 并发总耗时（加速 {concResult.speedup.toFixed(2)}x）</span>
                                <span className="font-mono font-semibold text-emerald-600">
                                    {concResult.concurrent_ms.toFixed(1)} ms
                                </span>
                            </div>
                            <div className="h-2 overflow-hidden rounded-full bg-slate-200">
                                <div
                                    className="h-full bg-emerald-500"
                                    style={{
                                        width: `${Math.min(
                                            100,
                                            Math.max(8, (concResult.concurrent_ms / concResult.sequential_ms) * 100),
                                        )}%`,
                                    }}
                                />
                            </div>
                            <p className="text-[11px] text-slate-500">{concResult.background}</p>
                            {concResult.trace_id && (
                                <p className="font-mono text-[11px] text-slate-400">TraceID: {concResult.trace_id}</p>
                            )}
                        </div>
                    )}
                </div>

                <div className="flex flex-col gap-3 rounded-2xl border border-slate-200 bg-white p-5 shadow-2xs">
                    <div className="flex items-center justify-between">
                        <div>
                            <h2 className="text-base font-semibold text-slate-900">4. Rate Limiting（令牌桶限流）</h2>
                            <p className="text-xs text-slate-500">
                                限额 5 次/分钟（基于 SQLite `cache` 表），快速点击 6 次即触发 429
                            </p>
                        </div>
                        <button
                            type="button"
                            onClick={() => void sendThrottlePing()}
                            className="rounded-lg border border-amber-300 bg-amber-50 px-3 py-1.5 text-xs font-medium text-amber-800 hover:bg-amber-100"
                        >
                            发送探测请求
                        </button>
                    </div>
                    <div className="min-h-24 rounded-xl bg-slate-950 p-3 font-mono text-[11px] text-slate-200">
                        {throttleLog.length === 0 ? (
                            <span className="text-slate-500">点击右侧按钮连续探测限流响应头...</span>
                        ) : (
                            throttleLog.map((line, i) => (
                                <div key={i} className={line.includes('429') ? 'text-rose-400' : 'text-emerald-400'}>
                                    {line}
                                </div>
                            ))
                        )}
                    </div>
                </div>
            </section>

            <section className="grid gap-4 lg:grid-cols-3">
                <div className="rounded-2xl border border-slate-200 bg-white p-5 shadow-2xs">
                    <h3 className="text-sm font-semibold text-slate-900">5. 定时调度心跳（schedule:work）</h3>
                    <p className="mt-0.5 text-xs text-slate-500">独立容器每分钟自动执行 `EveryMinute()`</p>
                    <ul className="mt-3 flex flex-col gap-2 text-xs">
                        {scheduleLogs.length === 0 ? (
                            <li className="text-slate-400">等待首个分钟心跳到达...</li>
                        ) : (
                            scheduleLogs.map((l) => (
                                <li key={l.id} className="rounded-lg bg-slate-50 px-2.5 py-2">
                                    <p className="font-medium text-slate-800">{fmtTime(l.created_at)}</p>
                                    <p className="text-[11px] text-slate-500">{l.detail}</p>
                                </li>
                            ))
                        )}
                    </ul>
                </div>

                <div className="rounded-2xl border border-slate-200 bg-white p-5 shadow-2xs lg:col-span-2">
                    <h3 className="text-sm font-semibold text-slate-900">
                        6. 实时事件与后台活动流（Events / Queue / Workflow / Background）
                    </h3>
                    <ul className="mt-3 flex max-h-80 flex-col gap-1.5 overflow-y-auto text-xs">
                        {activities.map((a) => (
                            <li
                                key={a.id}
                                className="flex items-start justify-between gap-2 rounded-lg border border-slate-100 bg-slate-50/70 px-3 py-2"
                            >
                                <div className="min-w-0">
                                    <div className="flex items-center gap-2">
                                        <span className="rounded bg-slate-200 px-1.5 py-0.5 font-mono text-[10px] uppercase text-slate-700">
                                            {a.category}
                                        </span>
                                        <span className="font-medium text-slate-800">{a.title}</span>
                                    </div>
                                    {a.detail && (
                                        <p className="mt-0.5 truncate text-[11px] text-slate-500">{a.detail}</p>
                                    )}
                                </div>
                                <span className="shrink-0 font-mono text-[11px] text-slate-400">
                                    {fmtTime(a.created_at)}
                                </span>
                            </li>
                        ))}
                    </ul>
                </div>
            </section>
        </AppShell>
    );
}
