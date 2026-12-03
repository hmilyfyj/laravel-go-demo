import { Deferred, Link, router, useForm, usePage } from '@inertiajs/react';
import { type FormEvent, useState } from 'react';

import AppShell, { type SharedProps } from '../../components/AppShell';

type Priority = 'low' | 'medium' | 'high';

interface TaskComment {
    id: number;
    task_id: number;
    author: string;
    body: string;
    created_at: string;
}

interface Task {
    id: number;
    title: string;
    notes: string | null;
    priority: Priority;
    completed: boolean;
    completed_at: string | null;
    created_at: string;
    updated_at: string;
    comments?: TaskComment[];
}

interface PaginationLink {
    url: string | null;
    label: string;
    page: number | null;
    active: boolean;
}

interface Paginator<T> {
    current_page: number;
    data: T[];
    last_page: number;
    per_page: number;
    total: number;
    links: PaginationLink[];
}

interface Filters {
    status: 'all' | 'open' | 'done';
    q: string;
}

interface Stats {
    total: number;
    open: number;
    done: number;
    cached_at: string;
}

interface Analytics {
    high_priority: number;
    medium_priority: number;
    low_priority: number;
    total_comments: number;
    total_logs: number;
    loaded_at: string;
}

interface RuntimeInfo {
    laravelVersion: string;
    goVersion: string;
    databaseDriver: string;
}

interface Props {
    tasks: Paginator<Task>;
    filters: Filters;
    stats: Stats;
    analytics?: Analytics;
    runtimeInfo: RuntimeInfo;
}

const PRIORITY_META: Record<Priority, { label: string; badge: string }> = {
    high: { label: '高优先级', badge: 'bg-rose-50 text-rose-700 ring-1 ring-inset ring-rose-600/20' },
    medium: { label: '中优先级', badge: 'bg-amber-50 text-amber-700 ring-1 ring-inset ring-amber-600/20' },
    low: { label: '低优先级', badge: 'bg-slate-100 text-slate-600 ring-1 ring-inset ring-slate-500/20' },
};

function formatDate(iso: string | null): string {
    if (!iso) return '';
    const date = new Date(iso);
    if (Number.isNaN(date.getTime())) return iso;
    return date.toLocaleString('zh-CN', {
        month: '2-digit',
        day: '2-digit',
        hour: '2-digit',
        minute: '2-digit',
        second: '2-digit',
    });
}

export default function Index({ tasks, filters, stats, analytics, runtimeInfo }: Props) {
    const page = usePage<SharedProps>();
    const compactCards = Boolean(page.props.features?.compact_cards);
    const showMeta = page.props.features?.show_advanced_meta ?? true;

    const createForm = useForm<{ title: string; notes: string; priority: Priority }>({
        title: '',
        notes: '',
        priority: 'medium',
    });

    const [searchText, setSearchText] = useState(filters.q ?? '');

    function handleCreate(event: FormEvent) {
        event.preventDefault();
        createForm.post('/tasks', {
            preserveScroll: true,
            onSuccess: () => createForm.reset('title', 'notes'),
        });
    }

    function submitInvalidSample(kind: 'empty' | 'too-long') {
        const title =
            kind === 'empty'
                ? ''
                : '这是一条故意超过八十个字符长度限制的测试标题，用于验证 Laravel Go 服务端强类型结构体校验规则 rule.Max(80) 是否实时拦截并返回字段错误提示';
        const payload = { title, notes: '', priority: createForm.data.priority };
        createForm.setData(payload);
        createForm.transform(() => payload);
        createForm.post('/tasks', {
            preserveScroll: true,
            onFinish: () => createForm.transform((data) => data),
        });
    }

    function handleSearch(event: FormEvent) {
        event.preventDefault();
        router.get(
            '/',
            {
                status: filters.status === 'all' ? undefined : filters.status,
                q: searchText.trim() || undefined,
            },
            { preserveState: true, preserveScroll: true, replace: true },
        );
    }

    function buildFilterUrl(status: Filters['status']): string {
        const params = new URLSearchParams();
        if (status !== 'all') params.set('status', status);
        if (searchText.trim()) params.set('q', searchText.trim());
        const qs = params.toString();
        return qs ? `/?${qs}` : '/';
    }

    function toggleFeature(flag: 'compact_cards' | 'show_advanced_meta', nextValue: boolean) {
        router.patch(`/features/${flag}`, { enabled: nextValue }, { preserveScroll: true });
    }

    function bustCache() {
        router.post('/lab/cache/bust', {}, { preserveScroll: true });
    }

    return (
        <AppShell
            subtitle={`Laravel Go v${runtimeInfo.laravelVersion} · ${runtimeInfo.goVersion} · ${runtimeInfo.databaseDriver}`}
        >
            <section className="grid gap-3 md:grid-cols-4">
                <div className="rounded-xl border border-slate-200 bg-white p-4 shadow-2xs">
                    <p className="text-xs font-medium text-slate-500">全部任务（Cache 30s）</p>
                    <p className="mt-1 text-2xl font-semibold text-slate-900">{stats.total}</p>
                    <div className="mt-1 flex items-center justify-between text-[11px] text-slate-400">
                        <span>缓存于 {formatDate(stats.cached_at)}</span>
                        <button
                            type="button"
                            onClick={bustCache}
                            className="font-medium text-indigo-600 hover:underline"
                        >
                            清缓存
                        </button>
                    </div>
                </div>

                <div className="rounded-xl border border-slate-200 bg-white p-4 shadow-2xs">
                    <p className="text-xs font-medium text-slate-500">进行中 / 已完成</p>
                    <p className="mt-1 text-2xl font-semibold">
                        <span className="text-amber-600">{stats.open}</span>
                        <span className="mx-1.5 text-slate-300">/</span>
                        <span className="text-emerald-600">{stats.done}</span>
                    </p>
                    <p className="mt-1 text-[11px] text-slate-400">绑定 inertia.Live 多窗口实时刷新</p>
                </div>

                <div className="rounded-xl border border-slate-200 bg-white p-4 shadow-2xs">
                    <p className="text-xs font-medium text-slate-500">Deferred Props（异步聚合）</p>
                    <Deferred
                        data="analytics"
                        fallback={<p className="mt-2 animate-pulse text-xs text-slate-400">后台延迟加载中...</p>}
                    >
                        {analytics && (
                            <div className="mt-1.5 flex flex-col gap-1 text-xs text-slate-700">
                                <div className="flex gap-2">
                                    <span className="text-rose-600">高 {analytics.high_priority}</span>
                                    <span className="text-amber-600">中 {analytics.medium_priority}</span>
                                    <span className="text-slate-500">低 {analytics.low_priority}</span>
                                </div>
                                <p className="text-[11px] text-slate-400">
                                    评论 {analytics.total_comments} · 事件日志 {analytics.total_logs}
                                </p>
                            </div>
                        )}
                    </Deferred>
                </div>

                <div className="rounded-xl border border-slate-200 bg-white p-4 shadow-2xs">
                    <p className="text-xs font-medium text-slate-500">Feature Flags（SQLite）</p>
                    <div className="mt-2 flex flex-col gap-1.5 text-xs">
                        <label className="flex cursor-pointer items-center justify-between">
                            <span className="text-slate-700">紧凑卡片视图</span>
                            <input
                                type="checkbox"
                                checked={compactCards}
                                onChange={(e) => toggleFeature('compact_cards', e.target.checked)}
                                className="size-4 accent-slate-900"
                            />
                        </label>
                        <label className="flex cursor-pointer items-center justify-between">
                            <span className="text-slate-700">显示元信息</span>
                            <input
                                type="checkbox"
                                checked={showMeta}
                                onChange={(e) => toggleFeature('show_advanced_meta', e.target.checked)}
                                className="size-4 accent-slate-900"
                            />
                        </label>
                    </div>
                </div>
            </section>

            <section className="rounded-2xl border border-slate-200 bg-white p-5 shadow-2xs">
                <div className="flex flex-wrap items-center justify-between gap-2">
                    <div>
                        <h2 className="text-base font-semibold text-slate-900">新建任务 / 笔记</h2>
                        <p className="text-xs text-slate-500">
                            Go Struct <code className="rounded bg-slate-100 px-1 py-0.5">r.Validate[StoreTask]()</code>{' '}
                            强类型校验 + 自动事件广播刷新其他标签页
                        </p>
                    </div>

                    <div className="flex flex-wrap gap-2">
                        <button
                            type="button"
                            disabled={createForm.processing}
                            onClick={() => submitInvalidSample('empty')}
                            className="rounded-lg border border-rose-200 bg-rose-50 px-2.5 py-1 text-xs font-medium text-rose-700 transition hover:bg-rose-100 disabled:opacity-50"
                        >
                            测试空标题校验
                        </button>
                        <button
                            type="button"
                            disabled={createForm.processing}
                            onClick={() => submitInvalidSample('too-long')}
                            className="rounded-lg border border-rose-200 bg-rose-50 px-2.5 py-1 text-xs font-medium text-rose-700 transition hover:bg-rose-100 disabled:opacity-50"
                        >
                            测试超长(&gt;80字)校验
                        </button>
                    </div>
                </div>

                <form onSubmit={handleCreate} noValidate className="mt-4 flex flex-col gap-3">
                    <div className="grid gap-3 sm:grid-cols-[1fr_150px]">
                        <div>
                            <label htmlFor="task-title" className="block text-xs font-medium text-slate-700">
                                标题 *
                            </label>
                            <input
                                id="task-title"
                                type="text"
                                value={createForm.data.title}
                                onChange={(e) => createForm.setData('title', e.target.value)}
                                placeholder="例如：测试 Reverb Live Props 双标签页实时同步"
                                className="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 placeholder:text-slate-400 focus:border-slate-900 focus:outline-none"
                            />
                            {createForm.errors.title && (
                                <p className="mt-1 text-xs font-medium text-rose-600" role="alert">
                                    {createForm.errors.title}
                                </p>
                            )}
                        </div>

                        <div>
                            <label htmlFor="task-priority" className="block text-xs font-medium text-slate-700">
                                优先级
                            </label>
                            <select
                                id="task-priority"
                                value={createForm.data.priority}
                                onChange={(e) => createForm.setData('priority', e.target.value as Priority)}
                                className="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 focus:border-slate-900 focus:outline-none"
                            >
                                <option value="high">高优先级</option>
                                <option value="medium">中优先级</option>
                                <option value="low">低优先级</option>
                            </select>
                            {createForm.errors.priority && (
                                <p className="mt-1 text-xs font-medium text-rose-600" role="alert">
                                    {createForm.errors.priority}
                                </p>
                            )}
                        </div>
                    </div>

                    <div>
                        <label htmlFor="task-notes" className="block text-xs font-medium text-slate-700">
                            详细说明（选填）
                        </label>
                        <textarea
                            id="task-notes"
                            rows={2}
                            value={createForm.data.notes}
                            onChange={(e) => createForm.setData('notes', e.target.value)}
                            placeholder="补充上下文、验证步骤或随手笔记..."
                            className="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 placeholder:text-slate-400 focus:border-slate-900 focus:outline-none"
                        />
                        {createForm.errors.notes && (
                            <p className="mt-1 text-xs font-medium text-rose-600" role="alert">
                                {createForm.errors.notes}
                            </p>
                        )}
                    </div>

                    <div className="flex items-center justify-end gap-2">
                        <button
                            type="submit"
                            disabled={createForm.processing}
                            className="rounded-lg bg-slate-900 px-4 py-2 text-sm font-medium text-white transition hover:bg-slate-800 disabled:opacity-50"
                        >
                            {createForm.processing ? '保存中...' : '添加任务'}
                        </button>
                    </div>
                </form>
            </section>

            <section className="flex flex-col gap-4">
                <div className="flex flex-wrap items-center justify-between gap-3">
                    <div className="inline-flex rounded-lg border border-slate-200 bg-white p-1 text-xs font-medium shadow-2xs">
                        {(
                            [
                                ['all', `全部 (${stats.total})`],
                                ['open', `进行中 (${stats.open})`],
                                ['done', `已完成 (${stats.done})`],
                            ] as const
                        ).map(([status, label]) => (
                            <Link
                                key={status}
                                href={buildFilterUrl(status)}
                                preserveScroll
                                className={`rounded-md px-3 py-1.5 transition ${
                                    filters.status === status
                                        ? 'bg-slate-900 text-white'
                                        : 'text-slate-600 hover:bg-slate-100 hover:text-slate-900'
                                }`}
                            >
                                {label}
                            </Link>
                        ))}
                    </div>

                    <form onSubmit={handleSearch} className="flex items-center gap-2">
                        <input
                            type="search"
                            value={searchText}
                            onChange={(e) => setSearchText(e.target.value)}
                            placeholder="search.Query 全文检索..."
                            className="w-56 rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs text-slate-900 placeholder:text-slate-400 focus:border-slate-900 focus:outline-none"
                        />
                        <button
                            type="submit"
                            className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs font-medium text-slate-700 transition hover:bg-slate-100"
                        >
                            搜索
                        </button>
                    </form>
                </div>

                {tasks.data.length === 0 ? (
                    <div className="rounded-2xl border border-dashed border-slate-300 bg-white p-10 text-center text-sm text-slate-500">
                        当前筛选条件下暂无任务，试试上方新增一条，或切换状态筛选。
                    </div>
                ) : (
                    <ul className="flex flex-col gap-3">
                        {tasks.data.map((task) => (
                            <TaskItem key={task.id} task={task} compact={compactCards} showMeta={showMeta} />
                        ))}
                    </ul>
                )}

                {tasks.last_page > 1 && (
                    <nav className="flex flex-wrap items-center justify-between gap-2 rounded-xl border border-slate-200 bg-white px-4 py-2.5 text-xs">
                        <span className="text-slate-500">
                            第 {tasks.current_page} / {tasks.last_page} 页 · 共 {tasks.total} 条（每页 {tasks.per_page}{' '}
                            条）
                        </span>
                        <div className="flex flex-wrap gap-1">
                            {tasks.links.map((link, idx) =>
                                link.url ? (
                                    <Link
                                        key={`${link.label}-${idx}`}
                                        href={link.url}
                                        preserveScroll
                                        className={`rounded-md px-2.5 py-1 transition ${
                                            link.active
                                                ? 'bg-slate-900 text-white'
                                                : 'border border-slate-200 text-slate-700 hover:bg-slate-50'
                                        }`}
                                    >
                                        {link.label.replace('&laquo;', '«').replace('&raquo;', '»')}
                                    </Link>
                                ) : (
                                    <span
                                        key={`${link.label}-${idx}`}
                                        className="rounded-md px-2.5 py-1 text-slate-300"
                                    >
                                        {link.label.replace('&laquo;', '«').replace('&raquo;', '»')}
                                    </span>
                                ),
                            )}
                        </div>
                    </nav>
                )}
            </section>
        </AppShell>
    );
}

function TaskItem({ task, compact, showMeta }: { task: Task; compact: boolean; showMeta: boolean }) {
    const [editing, setEditing] = useState(false);
    const [showComments, setShowComments] = useState((task.comments?.length ?? 0) > 0);
    const [busy, setBusy] = useState(false);

    const editForm = useForm<{ title: string; notes: string; priority: Priority }>({
        title: task.title,
        notes: task.notes ?? '',
        priority: task.priority,
    });

    const commentForm = useForm<{ body: string }>({ body: '' });

    function toggleCompletion() {
        const options = {
            preserveScroll: true,
            onStart: () => setBusy(true),
            onFinish: () => setBusy(false),
        };
        if (task.completed) {
            router.delete(`/tasks/${task.id}/completion`, options);
        } else {
            router.post(`/tasks/${task.id}/completion`, {}, options);
        }
    }

    function handleUpdate(event: FormEvent) {
        event.preventDefault();
        editForm.patch(`/tasks/${task.id}`, {
            preserveScroll: true,
            onSuccess: () => setEditing(false),
        });
    }

    function handleDelete() {
        router.delete(`/tasks/${task.id}`, {
            preserveScroll: true,
            onStart: () => setBusy(true),
            onFinish: () => setBusy(false),
        });
    }

    function handleAddComment(event: FormEvent) {
        event.preventDefault();
        commentForm.post(`/tasks/${task.id}/comments`, {
            preserveScroll: true,
            onSuccess: () => commentForm.reset('body'),
        });
    }

    function deleteComment(commentId: number) {
        router.delete(`/tasks/${task.id}/comments/${commentId}`, { preserveScroll: true });
    }

    function startEditing() {
        editForm.setData({
            title: task.title,
            notes: task.notes ?? '',
            priority: task.priority,
        });
        editForm.clearErrors();
        setEditing(true);
    }

    const priorityStyle = PRIORITY_META[task.priority] ?? PRIORITY_META.medium;
    const comments = task.comments ?? [];

    return (
        <li
            className={`rounded-2xl border border-slate-200 bg-white shadow-2xs transition hover:border-slate-300 ${
                compact ? 'p-3' : 'p-4'
            }`}
        >
            {editing ? (
                <form onSubmit={handleUpdate} noValidate className="flex flex-col gap-3">
                    <div className="grid gap-3 sm:grid-cols-[1fr_140px]">
                        <div>
                            <input
                                type="text"
                                value={editForm.data.title}
                                onChange={(e) => editForm.setData('title', e.target.value)}
                                className="w-full rounded-lg border border-slate-300 px-3 py-1.5 text-sm focus:border-slate-900 focus:outline-none"
                            />
                            {editForm.errors.title && (
                                <p className="mt-1 text-xs font-medium text-rose-600" role="alert">
                                    {editForm.errors.title}
                                </p>
                            )}
                        </div>
                        <div>
                            <select
                                value={editForm.data.priority}
                                onChange={(e) => editForm.setData('priority', e.target.value as Priority)}
                                className="w-full rounded-lg border border-slate-300 px-3 py-1.5 text-sm focus:border-slate-900 focus:outline-none"
                            >
                                <option value="high">高优先级</option>
                                <option value="medium">中优先级</option>
                                <option value="low">低优先级</option>
                            </select>
                        </div>
                    </div>

                    <div>
                        <textarea
                            rows={2}
                            value={editForm.data.notes}
                            onChange={(e) => editForm.setData('notes', e.target.value)}
                            placeholder="备注内容（可留空）"
                            className="w-full rounded-lg border border-slate-300 px-3 py-1.5 text-sm focus:border-slate-900 focus:outline-none"
                        />
                        {editForm.errors.notes && (
                            <p className="mt-1 text-xs font-medium text-rose-600" role="alert">
                                {editForm.errors.notes}
                            </p>
                        )}
                    </div>

                    <div className="flex items-center justify-end gap-2">
                        <button
                            type="button"
                            onClick={() => setEditing(false)}
                            className="rounded-lg border border-slate-300 px-3 py-1.5 text-xs font-medium text-slate-700 hover:bg-slate-50"
                        >
                            取消
                        </button>
                        <button
                            type="submit"
                            disabled={editForm.processing}
                            className="rounded-lg bg-slate-900 px-3 py-1.5 text-xs font-medium text-white hover:bg-slate-800 disabled:opacity-50"
                        >
                            {editForm.processing ? '保存中...' : '保存修改'}
                        </button>
                    </div>
                </form>
            ) : (
                <div className="flex flex-col gap-3">
                    <div className="flex items-start justify-between gap-4">
                        <div className="flex min-w-0 items-start gap-3">
                            <button
                                type="button"
                                disabled={busy}
                                onClick={toggleCompletion}
                                aria-label={task.completed ? '标记为未完成' : '标记为已完成'}
                                className={`mt-0.5 flex size-5 shrink-0 items-center justify-center rounded-md border text-xs font-bold transition ${
                                    task.completed
                                        ? 'border-emerald-600 bg-emerald-600 text-white'
                                        : 'border-slate-300 bg-white text-transparent hover:border-slate-500'
                                }`}
                            >
                                ✓
                            </button>

                            <div className="min-w-0">
                                <div className="flex flex-wrap items-center gap-2">
                                    <span
                                        className={`text-sm font-medium ${
                                            task.completed ? 'text-slate-400 line-through' : 'text-slate-900'
                                        }`}
                                    >
                                        {task.title}
                                    </span>
                                    <span
                                        className={`rounded-full px-2 py-0.5 text-[11px] font-medium ${priorityStyle.badge}`}
                                    >
                                        {priorityStyle.label}
                                    </span>
                                </div>

                                {!compact && task.notes && (
                                    <p
                                        className={`mt-1 text-xs leading-relaxed ${
                                            task.completed ? 'text-slate-400' : 'text-slate-600'
                                        }`}
                                    >
                                        {task.notes}
                                    </p>
                                )}

                                {showMeta && (
                                    <p className="mt-1.5 text-[11px] text-slate-400">
                                        #{task.id} · 创建于 {formatDate(task.created_at)}
                                        {task.completed_at ? ` · 完成于 ${formatDate(task.completed_at)}` : ''}
                                    </p>
                                )}
                            </div>
                        </div>

                        <div className="flex shrink-0 items-center gap-1.5">
                            <button
                                type="button"
                                onClick={() => setShowComments((v) => !v)}
                                className="rounded-lg border border-slate-200 px-2.5 py-1 text-xs font-medium text-slate-600 transition hover:bg-slate-50"
                            >
                                评论 ({comments.length})
                            </button>
                            <button
                                type="button"
                                disabled={busy}
                                onClick={startEditing}
                                className="rounded-lg border border-slate-200 px-2.5 py-1 text-xs font-medium text-slate-600 transition hover:bg-slate-50"
                            >
                                编辑
                            </button>
                            <button
                                type="button"
                                disabled={busy}
                                onClick={handleDelete}
                                className="rounded-lg border border-rose-200 px-2.5 py-1 text-xs font-medium text-rose-600 transition hover:bg-rose-50"
                            >
                                删除
                            </button>
                        </div>
                    </div>

                    {showComments && (
                        <div className="ml-8 rounded-xl border border-slate-100 bg-slate-50 p-3">
                            <p className="text-[11px] font-medium text-slate-500">
                                任务评论（`has_many` + `With(&quot;comments&quot;)` 预加载）
                            </p>
                            {comments.length > 0 && (
                                <ul className="mt-2 flex flex-col gap-1.5">
                                    {comments.map((c) => (
                                        <li
                                            key={c.id}
                                            className="flex items-start justify-between gap-2 rounded-lg bg-white px-2.5 py-1.5 text-xs"
                                        >
                                            <div>
                                                <span className="font-semibold text-slate-800">{c.author}</span>
                                                <span className="mx-1.5 text-slate-300">·</span>
                                                <span className="text-slate-600">{c.body}</span>
                                            </div>
                                            <button
                                                type="button"
                                                onClick={() => deleteComment(c.id)}
                                                className="shrink-0 text-[11px] text-rose-500 hover:underline"
                                            >
                                                删
                                            </button>
                                        </li>
                                    ))}
                                </ul>
                            )}

                            <form onSubmit={handleAddComment} noValidate className="mt-2 flex gap-2">
                                <input
                                    type="text"
                                    value={commentForm.data.body}
                                    onChange={(e) => commentForm.setData('body', e.target.value)}
                                    placeholder="写一条关联评论（2-300 字）..."
                                    className="grow rounded-lg border border-slate-200 bg-white px-2.5 py-1 text-xs focus:border-slate-900 focus:outline-none"
                                />
                                <button
                                    type="submit"
                                    disabled={commentForm.processing}
                                    className="rounded-lg bg-slate-800 px-3 py-1 text-xs font-medium text-white hover:bg-slate-700 disabled:opacity-50"
                                >
                                    发表
                                </button>
                            </form>
                            {commentForm.errors.body && (
                                <p className="mt-1 text-[11px] text-rose-600">{commentForm.errors.body}</p>
                            )}
                        </div>
                    )}
                </div>
            )}
        </li>
    );
}
