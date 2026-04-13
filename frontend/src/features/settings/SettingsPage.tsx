/**
 * SettingsPage - 设置页面主入口
 */

import React, { useState } from "react";
import { useQuery, useMutation } from "@tanstack/react-query";
import { apiClient } from "@/services/api";
import { useLanguage } from "@/context/LanguageContext";
import { useToast } from "@/hooks/use-toast";
import { Skeleton } from "@/components/ui/skeleton";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Textarea } from "@/components/ui/textarea";
import { Badge } from "@/components/ui/badge";
import { Switch } from "@/components/ui/switch";
import { Separator } from "@/components/ui/separator";
import { Avatar, AvatarFallback, AvatarImage } from "@/components/ui/avatar";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { Key, Smartphone, Monitor, Clock, Trash2, Loader2, LogOut, Check, Link2 } from "lucide-react";
import { useNavigationAdapter } from "@/packages/core/platform";

const API_BASE = "/api/v1/settings";

export function SettingsPage() {
  const { isZh } = useLanguage();
  const [activeTab, setActiveTab] = useState("profile");
  const tabs = [
    { id: "profile", label: isZh ? "个人资料" : "Profile" },
    { id: "security", label: isZh ? "安全设置" : "Security" },
    { id: "cli", label: isZh ? "CLI 配置" : "CLI Config" },
    { id: "notifications", label: isZh ? "通知设置" : "Notifications" },
    { id: "billing", label: isZh ? "账单与订阅" : "Billing" },
    { id: "workspace", label: isZh ? "工作空间" : "Workspace" },
  ];
  return (
    <div className="flex h-full">
      <div className="w-64 border-r bg-gray-50 p-4">
        <nav className="space-y-1">
          {tabs.map(tab => (
            <button
              key={tab.id}
              onClick={() => setActiveTab(tab.id)}
              className={`flex items-center w-full px-3 py-2 rounded-lg text-sm ${activeTab === tab.id ? "bg-white shadow text-blue-600" : "text-gray-700 hover:bg-white"}`}
            >
              {tab.label}
            </button>
          ))}
        </nav>
      </div>
      <div className="flex-1 p-8 overflow-y-auto">
        {activeTab === "profile" && <ProfileSettings isZh={isZh} />}
        {activeTab === "security" && <SecuritySettings isZh={isZh} />}
        {activeTab === "cli" && <CLISettings isZh={isZh} />}
        {activeTab === "notifications" && <NotificationSettings isZh={isZh} />}
        {activeTab === "billing" && <BillingSettings isZh={isZh} />}
        {activeTab === "workspace" && <WorkspaceSettings isZh={isZh} />}
      </div>
    </div>
  );
}

function ProfileSettings({ isZh }) {
  const { toast } = useToast();
  const [form, setForm] = useState({ display_name: "", email: "", avatar: "", bio: "", company: "", location: "", website: "" });
  const [loading, setLoading] = useState(false);
  const { data: profile, isLoading } = useQuery({ queryKey: ["settings-profile"], queryFn: async () => { const res = await apiClient.get(API_BASE + "/profile"); return res.data; } });
  React.useEffect(() => { if (profile) setForm(profile); }, [profile]);
  const updateMutation = useMutation({ mutationFn: async (data: any) => apiClient.put(API_BASE + "/profile", data), onSuccess: () => toast({ title: isZh ? "个人资料已更新" : "Profile updated" }), onError: () => toast({ title: isZh ? "更新失败" : "Update failed", variant: "destructive" }) });
  const handleSubmit = async (e) => { e.preventDefault(); setLoading(true); try { await updateMutation.mutateAsync(form); } finally { setLoading(false); } };
  const label = (zh, en) => isZh ? zh : en;
  if (isLoading) return <Skeleton className="h-96 w-full" />;
  return (
    <div className="max-w-2xl space-y-6">
      <h2 className="text-2xl font-bold">{label("个人资料", "Profile")}</h2>
      <form onSubmit={handleSubmit} className="space-y-6">
        <Card><CardHeader><CardTitle>{label("头像", "Avatar")}</CardTitle></CardHeader><CardContent><div className="flex items-center gap-4"><Avatar className="w-20 h-20"><AvatarImage src={form.avatar} /><AvatarFallback>{form.display_name?.[0] || "U"}</AvatarFallback></Avatar><Button type="button" variant="outline" size="sm">{label("上传新头像", "Upload new avatar")}</Button></div></CardContent></Card>
        <Card><CardHeader><CardTitle>{label("基本信息", "Basic Information")}</CardTitle></CardHeader><CardContent className="space-y-4">
          <div className="space-y-2"><Label htmlFor="display_name">{label("显示名称", "Display Name")} *</Label><Input id="display_name" value={form.display_name} onChange={(e) => setForm({ ...form, display_name: e.target.value })} placeholder={label("您的显示名称", "Your display name")} /></div>
          <div className="space-y-2"><Label htmlFor="email">{label("邮箱", "Email")}</Label><Input id="email" value={form.email} disabled className="bg-muted" /><p className="text-xs text-muted-foreground">{label("邮箱地址不可修改", "Email cannot be changed")}</p></div>
          <div className="space-y-2"><Label htmlFor="bio">{label("个人简介", "Bio")}</Label><Textarea id="bio" value={form.bio} onChange={(e) => setForm({ ...form, bio: e.target.value })} placeholder={label("介绍一下自己...", "Tell us about yourself...")} rows={3} /></div>
          <div className="grid grid-cols-2 gap-4"><div className="space-y-2"><Label htmlFor="company">{label("公司", "Company")}</Label><Input id="company" value={form.company} onChange={(e) => setForm({ ...form, company: e.target.value })} /></div><div className="space-y-2"><Label htmlFor="location">{label("位置", "Location")}</Label><Input id="location" value={form.location} onChange={(e) => setForm({ ...form, location: e.target.value })} placeholder={label("城市, 国家", "City, Country")} /></div></div>
          <div className="space-y-2"><Label htmlFor="website">{label("网站", "Website")}</Label><Input id="website" value={form.website} onChange={(e) => setForm({ ...form, website: e.target.value })} placeholder="https://example.com" /></div>
        </CardContent></Card>
        <div className="flex justify-end"><Button type="submit" disabled={loading}>{loading && <Loader2 className="mr-2 h-4 w-4 animate-spin" />}{label("保存更改", "Save Changes")}</Button></div>
      </form>
    </div>
  );
}

function SecuritySettings({ isZh }) {
  const { toast } = useToast();
  const navigation = useNavigationAdapter();
  const [showPasswordForm, setShowPasswordForm] = useState(false);
  const [passwordData, setPasswordData] = useState({ current: "", new_pw: "", confirm: "" });
  const { data: security, isLoading } = useQuery({ queryKey: ["settings-security"], queryFn: async () => { const res = await apiClient.get(API_BASE + "/security"); return res.data; } });
  const changePasswordMutation = useMutation({ mutationFn: async (data: any) => apiClient.post(API_BASE + "/security/password", data), onSuccess: () => { toast({ title: isZh ? "密码已更新" : "Password updated" }); setShowPasswordForm(false); setPasswordData({ current: "", new_pw: "", confirm: "" }); }, onError: () => toast({ title: isZh ? "密码更新失败" : "Password update failed", variant: "destructive" }) });
  const revokeSessionMutation = useMutation({ mutationFn: async (id: string) => apiClient.delete(API_BASE + "/security/sessions/" + id), onSuccess: () => toast({ title: isZh ? "会话已撤销" : "Session revoked" }) });
  const revokeApiKeyMutation = useMutation({ mutationFn: async (id: string) => apiClient.delete(API_BASE + "/security/api-keys/" + id), onSuccess: () => toast({ title: isZh ? "API 密钥已撤销" : "API key revoked" }) });
  const label = (zh, en) => isZh ? zh : en;
  if (isLoading) return <Skeleton className="h-96 w-full" />;
  return (
    <div className="max-w-2xl space-y-6">
      <h2 className="text-2xl font-bold">{label("安全设置", "Security")}</h2>
      <Card><CardHeader><CardTitle className="flex items-center gap-2"><Link2 className="h-5 w-5" />{label("社交账号绑定", "Social Accounts")}</CardTitle><CardDescription>{label("绑定或解绑第三方社交账号", "Link or unlink third-party social accounts")}</CardDescription></CardHeader><CardContent><div className="flex items-center justify-between"><div><p className="font-medium">{label("管理社交账号", "Manage Social Accounts")}</p><p className="text-sm text-muted-foreground">{label("绑定 Google、GitHub 等账号以便快速登录", "Link Google, GitHub, etc. for quick login")}</p></div><Button variant="outline" onClick={() => navigation.push("/settings/social-binding")}>{label("管理绑定", "Manage")}</Button></div></CardContent></Card>
      <Card><CardHeader><CardTitle>{label("密码", "Password")}</CardTitle><CardDescription>{label("修改您的登录密码", "Change your login password")}</CardDescription></CardHeader><CardContent>{!showPasswordForm ? <Button onClick={() => setShowPasswordForm(true)}>{label("修改密码", "Change Password")}</Button> : <div className="space-y-4"><div className="space-y-2"><Label>{label("当前密码", "Current Password")}</Label><Input type="password" value={passwordData.current} onChange={(e) => setPasswordData({ ...passwordData, current: e.target.value })} /></div><div className="space-y-2"><Label>{label("新密码", "New Password")}</Label><Input type="password" value={passwordData.new_pw} onChange={(e) => setPasswordData({ ...passwordData, new_pw: e.target.value })} /></div><div className="space-y-2"><Label>{label("确认密码", "Confirm Password")}</Label><Input type="password" value={passwordData.confirm} onChange={(e) => setPasswordData({ ...passwordData, confirm: e.target.value })} /></div><div className="flex gap-2"><Button onClick={() => changePasswordMutation.mutate({ current_password: passwordData.current, new_password: passwordData.new_pw })} disabled={!passwordData.current || !passwordData.new_pw || passwordData.new_pw !== passwordData.confirm}>{changePasswordMutation.isPending && <Loader2 className="mr-2 h-4 w-4 animate-spin" />}{label("更新密码", "Update Password")}</Button><Button variant="outline" onClick={() => setShowPasswordForm(false)}>{label("取消", "Cancel")}</Button></div></div>}</CardContent></Card>
      <Card><CardHeader><CardTitle className="flex items-center gap-2"><Smartphone className="h-5 w-5" />{label("两步验证", "Two-Factor Authentication")}</CardTitle><CardDescription>{label("使用身份验证器应用增强账户安全性", "Enhance account security")}</CardDescription></CardHeader><CardContent><div className="flex items-center justify-between"><div><p className="font-medium">{security?.two_factor_enabled ? label("已启用", "Enabled") : label("未启用", "Disabled")}</p><p className="text-sm text-muted-foreground">{security?.two_factor_enabled ? label("您的账户已受两步验证保护", "Your account is protected") : label("建议启用以提高账户安全性", "Recommended for better security")}</p></div><Button variant={security?.two_factor_enabled ? "outline" : "default"}>{security?.two_factor_enabled ? label("管理 2FA", "Manage 2FA") : label("启用 2FA", "Enable 2FA")}</Button></div></CardContent></Card>
      <Card><CardHeader><CardTitle className="flex items-center gap-2"><Monitor className="h-5 w-5" />{label("登录设备", "Active Sessions")}</CardTitle><CardDescription>{label("管理您的登录设备和会话", "Manage your logged-in devices")}</CardDescription></CardHeader><CardContent><div className="space-y-4">{security?.active_sessions?.map((s) => <div key={s.id} className="flex items-center justify-between p-3 border rounded-lg"><div className="flex items-center gap-3"><Monitor className="h-5 w-5 text-muted-foreground" /><div><p className="font-medium flex items-center gap-2">{s.device}{s.current && <Badge variant="secondary" className="text-xs">{label("当前", "Current")}</Badge>}</p><p className="text-sm text-muted-foreground">{s.browser} | {s.location} | {s.ip_address}</p><p className="text-xs text-muted-foreground mt-1">{label("最后活动", "Last active")}: {new Date(s.last_active).toLocaleString(isZh ? "zh-CN" : "en-US")}</p></div></div>{!s.current && <Button variant="ghost" size="sm" onClick={() => revokeSessionMutation.mutate(s.id)}><LogOut className="h-4 w-4 mr-1" />{label("撤销", "Revoke")}</Button>}</div>)}</div></CardContent></Card>
      <Card><CardHeader><CardTitle className="flex items-center gap-2"><Key className="h-5 w-5" />{label("API 密钥", "API Keys")}</CardTitle><CardDescription>{label("管理您的 API 访问密钥", "Manage your API access keys")}</CardDescription></CardHeader><CardContent><div className="space-y-4">{security?.api_keys?.map((k) => <div key={k.id} className="flex items-center justify-between p-3 border rounded-lg"><div><p className="font-medium">{k.name}</p><p className="text-sm text-muted-foreground font-mono">{k.key_preview}...</p><p className="text-xs text-muted-foreground mt-1">{label("创建于", "Created")}: {new Date(k.created_at).toLocaleDateString(isZh ? "zh-CN" : "en-US")}</p></div><Button variant="ghost" size="sm" className="text-destructive" onClick={() => revokeApiKeyMutation.mutate(k.id)}><Trash2 className="h-4 w-4 mr-1" />{label("撤销", "Revoke")}</Button></div>)}<Button variant="outline"><Key className="h-4 w-4 mr-2" />{label("创建新密钥", "Create New Key")}</Button></div></CardContent></Card>
    </div>
  );
}

function CLISettings({ isZh }) {
  const { toast } = useToast();
  const [cliConfig, setCliConfig] = useState({ default_cli: "claude", auto_update: true, update_channel: "stable" });
  const updateMutation = useMutation({ mutationFn: async (data: any) => apiClient.put(API_BASE + "/cli", data), onSuccess: () => toast({ title: isZh ? "CLI 配置已更新" : "CLI config updated" }) });
  const label = (zh, en) => isZh ? zh : en;
  return (
    <div className="max-w-2xl space-y-6">
      <h2 className="text-2xl font-bold">{label("CLI 配置", "CLI Configuration")}</h2>
      <Card><CardHeader><CardTitle>{label("默认 CLI", "Default CLI")}</CardTitle><CardDescription>{label("选择默认使用的 CLI 工具", "Select your default CLI tool")}</CardDescription></CardHeader><CardContent><Select value={cliConfig.default_cli} onValueChange={(v) => { const c = { ...cliConfig, default_cli: v }; setCliConfig(c); updateMutation.mutate(c); }}><SelectTrigger><SelectValue /></SelectTrigger><SelectContent><SelectItem value="claude">Claude CLI</SelectItem><SelectItem value="gemini">Gemini CLI</SelectItem><SelectItem value="copilot">GitHub Copilot</SelectItem><SelectItem value="kiro">Kiro CLI</SelectItem></SelectContent></Select></CardContent></Card>
      <Card><CardHeader><CardTitle>{label("自动更新", "Auto Update")}</CardTitle><CardDescription>{label("自动更新 CLI 工具到最新版本", "Automatically update CLI tools")}</CardDescription></CardHeader><CardContent><div className="flex items-center justify-between"><div><p className="font-medium">{label("启用自动更新", "Enable Auto Update")}</p><p className="text-sm text-muted-foreground">{cliConfig.auto_update ? label("已启用", "Enabled") : label("已禁用", "Disabled")}</p></div><Switch checked={cliConfig.auto_update} onCheckedChange={(checked) => { const c = { ...cliConfig, auto_update: checked }; setCliConfig(c); updateMutation.mutate(c); }} /></div></CardContent></Card>
      <Card><CardHeader><CardTitle>{label("更新渠道", "Update Channel")}</CardTitle><CardDescription>{label("选择 CLI 更新的版本渠道", "Choose update version channel")}</CardDescription></CardHeader><CardContent><Select value={cliConfig.update_channel} onValueChange={(v) => { const c = { ...cliConfig, update_channel: v }; setCliConfig(c); updateMutation.mutate(c); }}><SelectTrigger><SelectValue /></SelectTrigger><SelectContent><SelectItem value="stable">{label("稳定版", "Stable")}</SelectItem><SelectItem value="beta">{label("测试版", "Beta")}</SelectItem><SelectItem value="nightly">{label("开发版", "Nightly")}</SelectItem></SelectContent></Select></CardContent></Card>
    </div>
  );
}

function NotificationSettings({ isZh }) {
  const { toast } = useToast();
  const [prefs, setPrefs] = useState({ email_workflow: true, email_credit: true, email_dividend: false, email_model: true, push_workflow: true, push_credit: true, push_dividend: false, push_model: false, dnd_enabled: false, dnd_start: "22:00", dnd_end: "08:00" });
  const { data, isLoading } = useQuery({ queryKey: ["settings-notifications"], queryFn: async () => { const res = await apiClient.get(API_BASE + "/notifications"); return res.data; } });
  React.useEffect(() => { if (data) setPrefs(data); }, [data]);
  const updateMutation = useMutation({ mutationFn: async (newPrefs: any) => apiClient.put(API_BASE + "/notifications", newPrefs), onSuccess: () => toast({ title: isZh ? "通知设置已更新" : "Notification settings updated" }) });
  const togglePref = (key: string) => { const np = { ...prefs, [key]: !prefs[key] }; setPrefs(np); updateMutation.mutate({ [key]: !prefs[key] }); };
  const label = (zh, en) => isZh ? zh : en;
  if (isLoading) return <Skeleton className="h-96 w-full" />;
  const types = [
    { k: "workflow", e: "email_workflow", p: "push_workflow", l: label("工作流完成", "Workflow Completed"), d: label("工作流执行完成时通知", "Notify when workflow completes") },
    { k: "credit", e: "email_credit", p: "push_credit", l: label("积分不足", "Credits Low"), d: label("积分余额低于阈值时通知", "Notify when credits are low") },
    { k: "dividend", e: "email_dividend", p: "push_dividend", l: label("收到分红", "Dividend Received"), d: label("投资项目分红时通知", "Notify on dividends") },
    { k: "model", e: "email_model", p: "push_model", l: label("模型审核", "Model Approved"), d: label("模型审核结果通知", "Notify on model review") },
  ];
  return (
    <div className="max-w-2xl space-y-6">
      <h2 className="text-2xl font-bold">{label("通知设置", "Notifications")}</h2>
      <Card><CardHeader><CardTitle>{label("通知类型", "Notification Types")}</CardTitle></CardHeader><CardContent className="space-y-6"><div className="flex items-center justify-between text-sm text-muted-foreground"><span>{label("类型", "Type")}</span><div className="flex gap-8"><span className="w-16 text-center">Email</span><span className="w-16 text-center">Push</span></div></div><Separator />{types.map((t) => <div key={t.k} className="flex items-center justify-between"><div className="flex-1"><p className="font-medium">{t.l}</p><p className="text-sm text-muted-foreground">{t.d}</p></div><div className="flex gap-8"><Switch checked={prefs[t.e]} onCheckedChange={() => togglePref(t.e)} /><Switch checked={prefs[t.p]} onCheckedChange={() => togglePref(t.p)} /></div></div>)}</CardContent></Card>
      <Card><CardHeader><CardTitle className="flex items-center gap-2"><Clock className="h-5 w-5" />{label("免打扰时间", "Do Not Disturb")}</CardTitle><CardDescription>{label("设置不接收通知的时间段", "Set time periods to silence notifications")}</CardDescription></CardHeader><CardContent className="space-y-4"><div className="flex items-center justify-between"><div><p className="font-medium">{label("启用免打扰", "Enable Do Not Disturb")}</p><p className="text-sm text-muted-foreground">{label("在指定时间段内静音所有通知", "Mute all notifications during specified hours")}</p></div><Switch checked={prefs.dnd_enabled} onCheckedChange={() => togglePref("dnd_enabled")} /></div>{prefs.dnd_enabled && <div className="flex items-center gap-4"><div className="space-y-2"><Label>{label("开始时间", "Start Time")}</Label><Input type="time" value={prefs.dnd_start} onChange={(e) => { const np = { ...prefs, dnd_start: e.target.value }; setPrefs(np); updateMutation.mutate({ dnd_start: e.target.value }); }} className="w-32" /></div><span className="pt-6">{label("至", "to")}</span><div className="space-y-2"><Label>{label("结束时间", "End Time")}</Label><Input type="time" value={prefs.dnd_end} onChange={(e) => { const np = { ...prefs, dnd_end: e.target.value }; setPrefs(np); updateMutation.mutate({ dnd_end: e.target.value }); }} className="w-32" /></div></div>}</CardContent></Card>
    </div>
  );
}

function BillingSettings({ isZh }) {
  const { data, isLoading } = useQuery({ queryKey: ["settings-billing"], queryFn: async () => { const res = await apiClient.get(API_BASE + "/billing"); return res.data; } });
  const label = (zh, en) => isZh ? zh : en;
  if (isLoading) return <Skeleton className="h-96 w-full" />;
  const b = data;
  return (
    <div className="max-w-2xl space-y-6">
      <h2 className="text-2xl font-bold">{label("账单与订阅", "Billing & Subscription")}</h2>
      <Card><CardHeader><CardTitle>{label("当前订阅", "Current Subscription")}</CardTitle></CardHeader><CardContent>
        {b ? <div className="space-y-4"><div className="flex justify-between items-center"><div><p className="font-semibold text-lg">{b.plan_name}</p><p className="text-sm text-muted-foreground">¥{b.price}/{label("月", "month")}</p></div><Badge>{b.status}</Badge></div><div className="text-sm text-muted-foreground space-y-1"><p>{label("下次续费", "Next billing")}: {new Date(b.next_billing_date).toLocaleDateString(isZh ? "zh-CN" : "en-US")}</p><p>{label("自动续费", "Auto renew")}: {b.auto_renew ? label("已开启", "Enabled") : label("已关闭", "Disabled")}</p></div><div className="flex gap-2"><Button variant="outline">{label("升级套餐", "Upgrade Plan")}</Button><Button variant="outline">{label("管理支付方式", "Manage Payment")}</Button></div></div> : <div><p className="text-muted-foreground mb-4">{label("您当前没有订阅套餐", "No active subscription")}</p><Button>{label("查看套餐", "View Plans")}</Button></div>}
      </CardContent></Card>
      {b && <Card><CardHeader><CardTitle>{label("使用统计", "Usage Statistics")}</CardTitle></CardHeader><CardContent><div className="grid grid-cols-3 gap-4"><div><p className="text-2xl font-bold">{b.usage_api_calls.toLocaleString()}</p><p className="text-sm text-muted-foreground">{label("API 调用", "API Calls")}</p></div><div><p className="text-2xl font-bold">{b.usage_storage} GB</p><p className="text-sm text-muted-foreground">{label("存储", "Storage")}</p></div><div><p className="text-2xl font-bold">{b.resource_quota?.bandwidth_gb || 0} GB</p><p className="text-sm text-muted-foreground">{label("带宽", "Bandwidth")}</p></div></div></CardContent></Card>}
      {b?.invoices?.length > 0 && <Card><CardHeader><CardTitle>{label("发票历史", "Invoice History")}</CardTitle></CardHeader><CardContent><div className="space-y-4">{b.invoices.map((inv) => <div key={inv.id} className="flex items-center justify-between p-3 border rounded-lg"><div><p className="font-medium">¥{inv.amount}</p><p className="text-sm text-muted-foreground">{new Date(inv.date).toLocaleDateString(isZh ? "zh-CN" : "en-US")}</p></div><div className="flex items-center gap-2"><Badge variant={inv.paid ? "default" : "destructive"}>{inv.paid ? label("已支付", "Paid") : label("未支付", "Unpaid")}</Badge>{inv.paid && <Button variant="ghost" size="sm">{label("下载", "Download")}</Button>}</div></div>)}</div></CardContent></Card>}
    </div>
  );
}

function WorkspaceSettings({ isZh }) {
  const { toast } = useToast();
  const [workspaceName, setWorkspaceName] = useState("");
  const { data: workspace, isLoading } = useQuery({ queryKey: ["settings-workspace"], queryFn: async () => { const res = await apiClient.get(API_BASE + "/workspace"); return res.data; } });
  React.useEffect(() => { if (workspace) setWorkspaceName(workspace.workspace_name); }, [workspace]);
  const updateMutation = useMutation({ mutationFn: async (data: any) => apiClient.put(API_BASE + "/workspace", data), onSuccess: () => toast({ title: isZh ? "工作空间已更新" : "Workspace updated" }), onError: () => toast({ title: isZh ? "更新失败" : "Update failed", variant: "destructive" }) });
  const label = (zh, en) => isZh ? zh : en;
  if (isLoading) return <Skeleton className="h-96 w-full" />;
  return (
    <div className="max-w-2xl space-y-6">
      <h2 className="text-2xl font-bold">{label("工作空间", "Workspace")}</h2>
      <Card><CardHeader><CardTitle>{label("工作空间信息", "Workspace Info")}</CardTitle></CardHeader><CardContent className="space-y-4">
        <div className="space-y-2"><Label>{label("工作空间名称", "Workspace Name")}</Label><div className="flex gap-2"><Input value={workspaceName} onChange={(e) => setWorkspaceName(e.target.value)} placeholder={label("输入工作空间名称", "Enter workspace name")} /><Button onClick={() => updateMutation.mutate({ workspace_name: workspaceName })} disabled={!workspaceName || workspaceName === workspace?.workspace_name}>{updateMutation.isPending ? <Loader2 className="h-4 w-4 animate-spin" /> : <Check className="h-4 w-4" />}</Button></div></div>
        <div className="space-y-2"><Label>{label("工作空间 ID", "Workspace ID")}</Label><Input value={workspace?.workspace_id || ""} disabled className="bg-muted font-mono" /></div>
        <div className="space-y-2"><Label>{label("当前套餐", "Current Plan")}</Label><Input value={workspace?.plan || ""} disabled className="bg-muted" /></div>
      </CardContent></Card>
      {workspace?.resource_quota && <Card><CardHeader><CardTitle>{label("资源配额", "Resource Quota")}</CardTitle></CardHeader><CardContent><div className="grid grid-cols-3 gap-4"><div><p className="text-2xl font-bold">{workspace.resource_quota.api_calls.toLocaleString()}</p><p className="text-sm text-muted-foreground">{label("API 调用配额", "API Calls Quota")}</p></div><div><p className="text-2xl font-bold">{workspace.resource_quota.storage_gb} GB</p><p className="text-sm text-muted-foreground">{label("存储配额", "Storage Quota")}</p></div><div><p className="text-2xl font-bold">{workspace.resource_quota.bandwidth_gb} GB</p><p className="text-sm text-muted-foreground">{label("带宽配额", "Bandwidth Quota")}</p></div></div></CardContent></Card>}
    </div>
  );
}
