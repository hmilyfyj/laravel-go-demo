import { router, useForm, usePage } from '@inertiajs/react';
import { type FormEvent, useState } from 'react';

import AppShell, { readCsrfToken, type SharedProps } from '../../components/AppShell';

interface UploadedFile {
    id: number;
    original_name: string;
    stored_path: string;
    disk: string;
    mime_type: string;
    size_bytes: number;
    uploaded_by: string;
    created_at: string;
}

interface ActivityLog {
    id: number;
    category: string;
    title: string;
    detail: string | null;
    created_at: string;
}

interface DemoAccount {
    name: string;
    email: string;
    password: string;
    role: string;
}

interface Props {
    files: UploadedFile[];
    notifLogs: ActivityLog[];
    authLogs: ActivityLog[];
    canManageSystem: boolean;
    demoAccounts: DemoAccount[];
}

export default function SecurityIndex({ files, notifLogs, authLogs, canManageSystem, demoAccounts }: Props) {
    const page = usePage<SharedProps>();
    const user = page.props.auth?.user ?? null;

    const loginForm = useForm({ email: 'admin@demo.local', password: 'password', remember: false });
    const regForm = useForm({ name: '', email: '', password: '' });
    const fileForm = useForm<{ file: File | null }>({ file: null });
    const notifForm = useForm({
        subject: 'Laravel Go 多渠道通知测试',
        message: '通过 notification.Queue 同时派发 Mail 与 SMS（log 驱动）',
    });

    const [policyResult, setPolicyResult] = useState<string | null>(null);

    function handleLogin(e: FormEvent) {
        e.preventDefault();
        loginForm.post('/login', { preserveScroll: true });
    }

    function handleRegister(e: FormEvent) {
        e.preventDefault();
        regForm.post('/register', {
            preserveScroll: true,
            onSuccess: () => regForm.reset('name', 'email', 'password'),
        });
    }

    async function testAdminPolicy() {
        const resp = await fetch('/security/admin-policy', {
            method: 'POST',
            headers: {
                Accept: 'application/json',
                'Content-Type': 'application/json',
                'X-XSRF-TOKEN': readCsrfToken(),
            },
            body: '{}',
        });
        const text = await resp.text();
        setPolicyResult(`HTTP ${resp.status} → ${text}`);
        router.reload({ only: ['authLogs'] });
    }

    function handleUpload(e: FormEvent) {
        e.preventDefault();
        fileForm.post('/security/files', {
            forceFormData: true,
            preserveScroll: true,
            onSuccess: () => fileForm.reset('file'),
        });
    }

    function handleSendNotif(e: FormEvent) {
        e.preventDefault();
        notifForm.post('/security/notifications', { preserveScroll: true });
    }

    return (
        <AppShell subtitle="Session 认证 · 编译期强类型 Policy (auth.Ability) · Local Storage 文件存储 · Mail/SMS 通知队列">
            <section className="grid gap-4 lg:grid-cols-2">
                <div className="flex flex-col gap-4 rounded-2xl border border-slate-200 bg-white p-5 shadow-2xs">
                    <div className="flex items-center justify-between">
                        <div>
                            <h2 className="text-base font-semibold text-slate-900">
                                1. Session 认证与强类型 Policy 鉴权
                            </h2>
                            <p className="text-xs text-slate-500">
                                当前身份：
                                <strong className="text-slate-900">
                                    {user ? `${user.name} (${user.email})` : '未登录（访客）'}
                                </strong>
                            </p>
                        </div>
                        {user && (
                            <button
                                type="button"
                                onClick={() => router.post('/logout', {}, { preserveScroll: true })}
                                className="rounded-lg border border-slate-300 px-3 py-1 text-xs font-medium text-slate-700 hover:bg-slate-50"
                            >
                                退出登录
                            </button>
                        )}
                    </div>

                    <div className="flex flex-wrap gap-2">
                        {demoAccounts.map((acc) => (
                            <button
                                key={acc.email}
                                type="button"
                                onClick={() => {
                                    loginForm.setData({ email: acc.email, password: acc.password, remember: false });
                                }}
                                className="rounded-lg border border-slate-200 bg-slate-50 px-2.5 py-1.5 text-left text-xs hover:bg-slate-100"
                            >
                                <div className="font-semibold text-slate-800">{acc.email}</div>
                                <div className="text-[11px] text-slate-500">{acc.role}</div>
                            </button>
                        ))}
                    </div>

                    <form onSubmit={handleLogin} noValidate className="grid gap-2 sm:grid-cols-[1fr_1fr_auto]">
                        <input
                            type="email"
                            value={loginForm.data.email}
                            onChange={(e) => loginForm.setData('email', e.target.value)}
                            placeholder="邮箱"
                            className="rounded-lg border border-slate-300 px-2.5 py-1.5 text-xs"
                        />
                        <input
                            type="password"
                            value={loginForm.data.password}
                            onChange={(e) => loginForm.setData('password', e.target.value)}
                            placeholder="密码（password）"
                            className="rounded-lg border border-slate-300 px-2.5 py-1.5 text-xs"
                        />
                        <button
                            type="submit"
                            disabled={loginForm.processing}
                            className="rounded-lg bg-slate-900 px-3 py-1.5 text-xs font-medium text-white hover:bg-slate-800"
                        >
                            登录
                        </button>
                    </form>
                    {loginForm.errors.email && <p className="text-xs text-rose-600">{loginForm.errors.email}</p>}

                    <div className="rounded-xl border border-indigo-100 bg-indigo-50/50 p-3 text-xs">
                        <div className="flex flex-wrap items-center justify-between gap-2">
                            <div>
                                <p className="font-semibold text-indigo-950">
                                    策略校验：`auth.Authorize(r, models.ManageSystem())`
                                </p>
                                <p className="text-[11px] text-indigo-700">
                                    访客→401 · Member→403 Forbidden · Admin→200（当前权限：
                                    {canManageSystem ? '可放行' : '受限'}）
                                </p>
                            </div>
                            <button
                                type="button"
                                onClick={() => void testAdminPolicy()}
                                className="rounded-lg bg-indigo-600 px-3 py-1.5 text-xs font-medium text-white hover:bg-indigo-700"
                            >
                                测试策略接口
                            </button>
                        </div>
                        {policyResult && (
                            <pre className="mt-2 overflow-x-auto rounded bg-slate-950 p-2 font-mono text-[11px] text-slate-200">
                                {policyResult}
                            </pre>
                        )}
                    </div>

                    <form onSubmit={handleRegister} noValidate className="border-t border-slate-100 pt-3">
                        <p className="mb-2 text-xs font-semibold text-slate-700">注册新本地账号（bcrypt 哈希）</p>
                        <div className="grid gap-2 sm:grid-cols-3">
                            <input
                                type="text"
                                value={regForm.data.name}
                                onChange={(e) => regForm.setData('name', e.target.value)}
                                placeholder="昵称"
                                className="rounded-lg border border-slate-300 px-2.5 py-1.5 text-xs"
                            />
                            <input
                                type="email"
                                value={regForm.data.email}
                                onChange={(e) => regForm.setData('email', e.target.value)}
                                placeholder="新邮箱"
                                className="rounded-lg border border-slate-300 px-2.5 py-1.5 text-xs"
                            />
                            <input
                                type="password"
                                value={regForm.data.password}
                                onChange={(e) => regForm.setData('password', e.target.value)}
                                placeholder="密码（≥6位）"
                                className="rounded-lg border border-slate-300 px-2.5 py-1.5 text-xs"
                            />
                        </div>
                        {(regForm.errors.name || regForm.errors.email || regForm.errors.password) && (
                            <p className="mt-1 text-xs text-rose-600">
                                {regForm.errors.name || regForm.errors.email || regForm.errors.password}
                            </p>
                        )}
                        <button
                            type="submit"
                            disabled={regForm.processing}
                            className="mt-2 rounded-lg border border-slate-300 px-3 py-1 text-xs font-medium text-slate-700 hover:bg-slate-50"
                        >
                            注册并登录
                        </button>
                    </form>
                </div>

                <div className="flex flex-col gap-4 rounded-2xl border border-slate-200 bg-white p-5 shadow-2xs">
                    <div>
                        <h2 className="text-base font-semibold text-slate-900">
                            2. File Storage 文件存储（local 持久化盘）
                        </h2>
                        <p className="text-xs text-slate-500">
                            强类型 `*web.Upload` 校验（≤ 2MB）+ `storage.Use(&quot;local&quot;)` 落盘与
                            `web.DiskDownload`
                        </p>
                    </div>

                    <form
                        onSubmit={handleUpload}
                        className="flex flex-wrap items-center gap-2 rounded-xl bg-slate-50 p-3"
                    >
                        <input
                            type="file"
                            onChange={(e) => fileForm.setData('file', e.target.files?.[0] ?? null)}
                            className="grow text-xs text-slate-600 file:mr-2 file:rounded-md file:border-0 file:bg-slate-900 file:px-2.5 file:py-1 file:text-xs file:text-white"
                        />
                        <button
                            type="submit"
                            disabled={fileForm.processing}
                            className="rounded-lg bg-slate-900 px-3 py-1.5 text-xs font-medium text-white hover:bg-slate-800 disabled:opacity-50"
                        >
                            上传保存
                        </button>
                    </form>
                    {fileForm.errors.file && <p className="text-xs text-rose-600">{fileForm.errors.file}</p>}

                    {files.length === 0 ? (
                        <p className="rounded-xl border border-dashed border-slate-200 p-6 text-center text-xs text-slate-400">
                            暂未上传文件，选择任意小文件测试持久化存储与下载。
                        </p>
                    ) : (
                        <ul className="flex flex-col gap-2 text-xs">
                            {files.map((f) => (
                                <li
                                    key={f.id}
                                    className="flex items-center justify-between gap-2 rounded-lg border border-slate-100 bg-slate-50 px-3 py-2"
                                >
                                    <div className="min-w-0">
                                        <p className="truncate font-medium text-slate-800">{f.original_name}</p>
                                        <p className="text-[11px] text-slate-400">
                                            {(f.size_bytes / 1024).toFixed(1)} KB · {f.mime_type} · {f.uploaded_by}
                                        </p>
                                    </div>
                                    <div className="flex shrink-0 gap-1.5">
                                        <a
                                            href={`/security/files/${f.id}/download`}
                                            className="rounded border border-slate-300 bg-white px-2 py-1 text-[11px] font-medium text-slate-700 hover:bg-slate-100"
                                        >
                                            下载
                                        </a>
                                        <button
                                            type="button"
                                            onClick={() =>
                                                router.delete(`/security/files/${f.id}`, { preserveScroll: true })
                                            }
                                            className="rounded border border-rose-200 px-2 py-1 text-[11px] text-rose-600 hover:bg-rose-50"
                                        >
                                            删
                                        </button>
                                    </div>
                                </li>
                            ))}
                        </ul>
                    )}
                </div>
            </section>

            <section className="grid gap-4 lg:grid-cols-2">
                <div className="flex flex-col gap-3 rounded-2xl border border-slate-200 bg-white p-5 shadow-2xs">
                    <div>
                        <h2 className="text-base font-semibold text-slate-900">
                            3. Mail &amp; SMS 通知队列（notification.Queue）
                        </h2>
                        <p className="text-xs text-slate-500">
                            通过 Worker 异步投递多渠道通知（本 Demo 使用安全 `log` 通道，不外发真实邮件/短信）
                        </p>
                    </div>
                    <form onSubmit={handleSendNotif} className="flex flex-col gap-2">
                        <input
                            type="text"
                            value={notifForm.data.subject}
                            onChange={(e) => notifForm.setData('subject', e.target.value)}
                            className="rounded-lg border border-slate-300 px-3 py-1.5 text-xs"
                            placeholder="通知主题"
                        />
                        <textarea
                            rows={2}
                            value={notifForm.data.message}
                            onChange={(e) => notifForm.setData('message', e.target.value)}
                            className="rounded-lg border border-slate-300 px-3 py-1.5 text-xs"
                            placeholder="通知正文"
                        />
                        <div className="flex justify-end">
                            <button
                                type="submit"
                                disabled={notifForm.processing}
                                className="rounded-lg bg-slate-900 px-3 py-1.5 text-xs font-medium text-white hover:bg-slate-800"
                            >
                                派发通知
                            </button>
                        </div>
                    </form>
                    <ul className="flex flex-col gap-1.5 text-xs">
                        {notifLogs.map((l) => (
                            <li key={l.id} className="rounded-lg bg-slate-50 px-3 py-2">
                                <p className="font-medium text-slate-800">{l.title}</p>
                                {l.detail && <p className="text-[11px] text-slate-500">{l.detail}</p>}
                            </li>
                        ))}
                    </ul>
                </div>

                <div className="rounded-2xl border border-slate-200 bg-white p-5 shadow-2xs">
                    <h2 className="text-base font-semibold text-slate-900">4. 认证与策略审计日志</h2>
                    <ul className="mt-3 flex flex-col gap-1.5 text-xs">
                        {authLogs.length === 0 ? (
                            <li className="text-slate-400">登录、注册或点击策略测试后将在此显示审计记录。</li>
                        ) : (
                            authLogs.map((l) => (
                                <li key={l.id} className="rounded-lg bg-slate-50 px-3 py-2 text-slate-700">
                                    {l.title}
                                </li>
                            ))
                        )}
                    </ul>
                </div>
            </section>
        </AppShell>
    );
}
