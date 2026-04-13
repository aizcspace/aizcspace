import { useEffect, useMemo, useRef, useState } from 'react';
import { useNavigationAdapter } from '@/packages/core/platform';
import { ChevronLeft, ChevronRight, CheckCircle2, Wallet, AlertCircle, Link as LinkIcon, Image as ImageIcon, Globe, GitBranch, Users, Layers, Bot, Workflow, BookOpen, ShieldCheck } from 'lucide-react';

import { Card, CardContent, CardHeader, CardTitle } from '../../../components/ui/card';
import { Dialog, DialogContent, DialogTitle } from '../../../components/ui/dialog';
import { Button } from '../../../components/ui/button';
import { Input } from '../../../components/ui/input';
import { Textarea } from '../../../components/ui/textarea';
import { useLanguage } from '../../../context/LanguageContext';
import { createProject, listGitlabNamespaces } from '../../../services/projects';
import { apiClient } from '../../../services/api-simple';
import { useStakeLock } from './hooks';

export function CreateProjectWizard() {
  const { isZh } = useLanguage();
  const navigation = useNavigationAdapter();
  const [step, setStep] = useState(1);
  const [name, setName] = useState('');
  const [description, setDescription] = useState('');
  const [repoName, setRepoName] = useState('');
  const [category, setCategory] = useState('');
  const [logo, setLogo] = useState('');
  const [site, setSite] = useState('');
  const fileInputRef = useRef<HTMLInputElement | null>(null);
  const [price, setPrice] = useState<number | undefined>();
  const [locking, setLocking] = useState(false);
  const [projectId, setProjectId] = useState<string | undefined>();
  const { lock } = useStakeLock();
  const [errMsg, setErrMsg] = useState<string | undefined>();
  const [showLogoPreview, setShowLogoPreview] = useState(false);
  const [namespaces, setNamespaces] = useState<any[]>([]);
  const [namespaceId, setNamespaceId] = useState<string>('');
  // const { data: stakingCfg } = useStakingConfig();

  useEffect(() => {
    (async () => {
      try {
        const res = await apiClient.get<any>('/v2/projects/token/R2R/price');
        setPrice(Number(res.usd_price) || undefined);
      } catch {
        setPrice(undefined);
      }
    })();
  }, []);

  // 拉取 GitLab 命名空间（可选）
  useEffect(() => {
    (async () => {
      try {
        const list = await listGitlabNamespaces({ page: 1, per_page: 100 });
        setNamespaces(Array.isArray(list) ? list : []);
      } catch {}
    })();
  }, []);

  const requiredToken = useMemo(() => {
    if (!price || price <= 0) return undefined;
    return Math.ceil((100 / price) * 1000) / 1000; // 3 位小数演示
  }, [price]);

  const next = () => setStep((s) => Math.min(3, s + 1));
  const prev = () => setStep((s) => Math.max(1, s - 1));

  // 本地草稿
  useEffect(()=>{
    try {
      const raw = localStorage.getItem('cpw_draft');
      if (!raw) return;
      const d = JSON.parse(raw);
      if (d.name) setName(d.name);
      if (d.description) setDescription(d.description);
      if (d.repoName) setRepoName(d.repoName);
      if (d.category) setCategory(d.category);
      if (d.logo) setLogo(d.logo);
      if (d.site) setSite(d.site);
    } catch {}
  }, []);
  useEffect(()=>{
    try { localStorage.setItem('cpw_draft', JSON.stringify({ name, description, repoName, category, logo, site })); } catch {}
  }, [name, description, repoName, category, logo, site]);

  const createDraft = async () => {
    setErrMsg(undefined);
    // repoName 只允许英文/数字/连字符/下划线
    if (repoName && !/^[a-z0-9-_]+$/i.test(repoName)) {
      alert(isZh ? '仓库名仅允许字母、数字、连字符和下划线' : 'Repo name must be [A-Za-z0-9-_]');
      return;
    }
    try {
      const res: any = await createProject({ name, description, gitlabRepoName: repoName || undefined, gitlabNamespaceId: namespaceId || undefined });
      setProjectId(res?.id);
      next();
    } catch (e: any) {
      const msg = e?.message || (isZh ? '创建失败，请检查登录状态与GitLab授权' : 'Create failed. Check auth and GitLab PAT');
      setErrMsg(msg);
      console.error('create project failed', e);
    }
  };

  const lockStake = async () => {
    if (!projectId || !requiredToken) return;
    setLocking(true);
    setErrMsg(undefined);
    try {
      const hash = await lock(String(requiredToken));
      // 调用真实 API 锁定质押
      await apiClient.post(`/v2/projects/${projectId}/stake/lock`, {
        amount: String(requiredToken),
        tx_hash: hash
      });
      next();
    } catch (error: any) {
      setErrMsg(error?.response?.data?.detail || error?.message || (isZh ? '质押锁定失败' : 'Stake lock failed'));
    } finally {
      setLocking(false);
    }
  };

  const submitForReview = async () => {
    if (!projectId) {
      setErrMsg(isZh ? '项目ID不存在，请先创建项目' : 'Project ID not found, please create project first');
      return;
    }
    setLocking(true);
    setErrMsg(undefined);
    try {
      await apiClient.post(`/v2/projects/${projectId}/submit`, {});
      navigation.replace(`/console/projects/${projectId}`);
    } catch (error: any) {
      setErrMsg(error?.response?.data?.detail || error?.message || (isZh ? '提交审核失败' : 'Submit failed'));
    } finally {
      setLocking(false);
    }
  };

  return (
    <div className="p-6 space-y-6">
      <div className="flex items-center justify-between">
        <Button variant="ghost" onClick={() => (step === 1 ? navigation.replace('/console/projects') : prev())}>
          <ChevronLeft className="w-4 h-4 mr-1" />{isZh ? '返回' : 'Back'}
        </Button>
        <div className="text-sm text-gray-500">{isZh ? '创建项目向导' : 'Create Project Wizard'} · {step}/3</div>
      </div>

      {step === 1 && (
        <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
          <Card className="lg:col-span-2">
            <CardHeader><CardTitle className="flex items-center gap-2"><ShieldCheck className="w-4 h-4" />{isZh ? '基础信息' : 'Basic Info'}</CardTitle></CardHeader>
            <CardContent className="space-y-4">
              {/* 质押提示已按需求移除 */}
              <div>
                <label className="text-sm text-gray-600 flex items-center gap-1 mb-1"><Globe className="w-3 h-3" />{isZh?'项目名称':'Project name'}</label>
                <Input placeholder={isZh ? '项目名称' : 'Project name'} value={name} onChange={(e) => setName(e.target.value)} />
              </div>
              <div>
                <label className="text-sm text-gray-600 flex items-center gap-1 mb-1"><BookOpen className="w-3 h-3" />{isZh?'项目简介':'Description'}</label>
                <Textarea placeholder={isZh ? '一句话介绍你的项目…' : 'One-line description…'} value={description} onChange={(e) => setDescription(e.target.value)} />
              </div>
              <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                <div>
                  <label className="text-sm text-gray-600 flex items-center gap-1 mb-1"><Layers className="w-3 h-3" />{isZh?'类别（可选）':'Category (optional)'}</label>
                  <Input placeholder={isZh ? '如：开发工具 / 运营' : 'e.g. DevTool / Ops'} value={category} onChange={(e)=>setCategory(e.target.value)} />
                </div>
                <div>
                  <label className="text-sm text-gray-600 flex items-center gap-1 mb-2"><ImageIcon className="w-3 h-3" />{isZh?'Logo（上传，可选）':'Logo (Upload, optional)'}</label>
                  <div className="flex items-center gap-3">
                    <input
                      ref={fileInputRef}
                      type="file"
                      accept="image/*"
                      className="hidden"
                      onChange={(e) => {
                        const f = e.target.files && e.target.files[0];
                        if (!f) return;
                        const reader = new FileReader();
                        reader.onload = () => {
                          const dataUrl = String(reader.result || '');
                          setLogo(dataUrl); // 以 dataURL 预览（可选：后续上传到对象存储再替换为URL）
                        };
                        reader.readAsDataURL(f);
                      }}
                    />
                    <Button
                      variant="outline"
                      type="button"
                      onClick={() => fileInputRef.current?.click()}
                    >
                      {isZh ? '选择图片' : 'Choose Image'}
                    </Button>
                    {logo && (
                      <Button
                        variant="ghost"
                        type="button"
                        onClick={() => setLogo('')}
                      >
                        {isZh ? '移除' : 'Remove'}
                      </Button>
                    )}
                  </div>
                  {logo && (
                    <div className="mt-3">
                      <img
                        src={logo}
                        alt="logo preview"
                        className="h-16 w-16 rounded border object-cover cursor-pointer hover:opacity-90"
                        onClick={() => setShowLogoPreview(true)}
                        title={isZh ? '点击查看大图' : 'Click to view'}
                      />
                    </div>
                  )}
                </div>
              </div>
              <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                <div>
                  <label className="text-sm text-gray-600 flex items-center gap-1 mb-1"><LinkIcon className="w-3 h-3" />{isZh?'官网（可选）':'Website (optional)'}</label>
                  <Input placeholder="https://..." value={site} onChange={(e)=>setSite(e.target.value)} />
                </div>
                <div>
                  <label className="text-sm text-gray-600 flex items-center gap-1 mb-1"><GitBranch className="w-3 h-3" />{isZh?'仓库名（英文/数字/_-）':'Repo name (A-Za-z0-9-_)'}</label>
                  <Input placeholder={isZh? '例如: my-awesome-project':'e.g. my-awesome-project'} value={repoName} onChange={(e) => setRepoName(e.target.value)} />
                </div>
              </div>
              {!!namespaces.length && (
                <div>
                  <label className="text-sm text-gray-600 flex items-center gap-1 mb-1"><GitBranch className="w-3 h-3" />{isZh?'命名空间（可选）':'Namespace (optional)'}</label>
                  <select className="h-9 w-full border rounded-md px-2 bg-white" value={namespaceId} onChange={(e)=>setNamespaceId(e.target.value)}>
                    <option value="">{isZh?'默认个人空间':'Default personal namespace'}</option>
                    {namespaces.map((ns)=> (
                      <option key={String(ns.id || ns.full_path)} value={String(ns.id || ns.full_path)}>{ns.full_path || ns.name || ns.username}</option>
                    ))}
                  </select>
                </div>
              )}
              {(!name || name.trim().length<2) && (
                <div className="flex items-center text-amber-600 text-sm"><AlertCircle className="w-4 h-4 mr-1" />{isZh?'请填写至少2个字符的项目名称':'Please enter at least 2 characters for project name'}</div>
              )}
              {errMsg && (
                <div className="text-sm text-red-600">{errMsg}</div>
              )}
              <div className="flex justify-end">
                <Button onClick={createDraft} disabled={!name || name.trim().length<2}>{isZh ? '下一步' : 'Next'}<ChevronRight className="w-4 h-4 ml-1" /></Button>
              </div>
            </CardContent>
          </Card>
          {/* 右侧摘要 */}
          <Card>
            <CardHeader><CardTitle>{isZh?'创建预览':'Preview'}</CardTitle></CardHeader>
            <CardContent className="text-sm space-y-2">
              <div className="flex items-center gap-2"><ShieldCheck className="w-4 h-4" /><span className="font-medium">{name || (isZh?'未命名项目':'Untitled')}</span></div>
              <div className="text-gray-600 line-clamp-3">{description || (isZh?'暂无简介':'No description')}</div>
              <div className="text-xs text-gray-500">{isZh?'类别':'Category'}：{category || '-'}</div>
              <div className="text-xs text-gray-500 flex items-center gap-2">Logo：
                {logo ? (
                  <img
                    src={logo}
                    alt="logo preview"
                    className="h-8 w-8 rounded border object-cover cursor-pointer hover:opacity-90"
                    onClick={() => setShowLogoPreview(true)}
                    title={isZh ? '点击查看大图' : 'Click to view'}
                  />
                ) : (
                  '-' 
                )}
              </div>
              <div className="text-xs text-gray-500">Site：{site || '-'}</div>
              <div className="text-xs text-gray-500">Repo：{repoName || '-'}</div>
            </CardContent>
          </Card>
        </div>
      )}

      {step === 2 && (
        <Card>
          <CardHeader><CardTitle>{isZh ? '质押校验（至少等价 $100）' : 'Stake Check (≥ $100)'}</CardTitle></CardHeader>
          <CardContent className="space-y-4 text-sm">
            <div>{isZh ? '代币' : 'Token'}: PTKN</div>
            <div>{isZh ? '喂价(USD)' : 'Price(USD)'}: {price ?? '--'}</div>
            <div>{isZh ? '需要锁定(PTKN)' : 'Required(PTKN)'}: <span className="font-medium">{requiredToken ?? '--'}</span></div>
            <div className="flex justify-end">
              <Button onClick={lockStake} disabled={!requiredToken || locking}><Wallet className="w-4 h-4 mr-1" />{locking ? (isZh ? '锁定中…' : 'Locking…') : (isZh ? '锁定并继续' : 'Lock & Continue')}</Button>
            </div>
          </CardContent>
        </Card>
      )}

      {step === 3 && (
        <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
          <Card className="lg:col-span-2">
            <CardHeader><CardTitle>{isZh ? '提交审核' : 'Submit for Review'}</CardTitle></CardHeader>
            <CardContent className="space-y-4 text-sm">
              <div className="flex items-center text-green-600"><CheckCircle2 className="w-4 h-4 mr-1" />{isZh ? '质押已锁定，满足创建条件' : 'Stake locked, ready to submit'}</div>
              <div className="grid grid-cols-2 gap-3 text-xs text-gray-600">
                <div className="inline-flex items-center gap-1"><Users className="w-3 h-3" />{isZh?'创建者':'Creator'}：{isZh?'你自己':'You'}</div>
                <div className="inline-flex items-center gap-1"><Bot className="w-3 h-3" />Agents：0</div>
                <div className="inline-flex items-center gap-1"><Workflow className="w-3 h-3" />Workflows：0</div>
                <div className="inline-flex items-center gap-1"><BookOpen className="w-3 h-3" />{isZh?'知识库':'KB'}：0</div>
              </div>
              <div className="flex justify-end">
                <Button onClick={submitForReview}>{isZh ? '提交审核' : 'Submit'}</Button>
              </div>
            </CardContent>
          </Card>
          <Card>
            <CardHeader><CardTitle>{isZh?'最终预览':'Final Preview'}</CardTitle></CardHeader>
            <CardContent className="text-sm space-y-2">
              <div className="font-medium">{name || (isZh?'未命名项目':'Untitled')}</div>
              <div className="text-gray-600 line-clamp-4">{description || (isZh?'暂无简介':'No description')}</div>
              <div className="text-xs text-gray-500">Repo：{repoName || '-'}</div>
              <div className="text-xs text-gray-500">{isZh?'类别':'Category'}：{category || '-'}</div>
              <div className="text-xs text-gray-500 flex items-center gap-2">Logo：
                {logo ? (
                  <img
                    src={logo}
                    alt="logo preview"
                    className="h-8 w-8 rounded border object-cover cursor-pointer hover:opacity-90"
                    onClick={() => setShowLogoPreview(true)}
                    title={isZh ? '点击查看大图' : 'Click to view'}
                  />
                ) : (
                  '-' 
                )}
              </div>
              <div className="text-xs text-gray-500">Site：{site || '-'}</div>
            </CardContent>
          </Card>
        </div>
      )}
      {/* Logo 预览弹窗 */}
      <Dialog open={showLogoPreview} onOpenChange={(open) => setShowLogoPreview(open)}>
        <DialogContent className="max-w-3xl">
          <DialogTitle className="sr-only">{isZh ? 'Logo 预览' : 'Logo Preview'}</DialogTitle>
          <div className="w-full flex flex-col items-center gap-3">
            {logo ? (
              <img
                src={logo}
                alt="logo preview large"
                className="max-h-[70vh] w-auto rounded border"
              />
            ) : null}
            {logo ? (
              <a
                className="text-sm text-blue-600 hover:text-blue-800 underline"
                href={logo}
                download={isZh ? '项目Logo' : 'project-logo'}
              >
                {isZh ? '下载原图' : 'Download original'}
              </a>
            ) : null}
          </div>
        </DialogContent>
      </Dialog>
    </div>
  );
}

export default CreateProjectWizard;


