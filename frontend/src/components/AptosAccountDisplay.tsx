/**
 * APTOS 账户信息显示组件
 * 显示用户的 APTOS 账户地址、余额和账户类型
 */

import React, { useState } from 'react';
import { Card, CardContent, CardHeader, CardTitle } from './ui/card';
import { Button } from './ui/button';
import { Input } from './ui/input';
import { Label } from './ui/label';
import { useAptosAccount } from '../hooks/useAptosAccount';
import { useLanguage } from '../context/LanguageContext';
import { Wallet, Copy, Check, RefreshCw, ExternalLink, Lock, Key } from 'lucide-react';
import { toast } from 'sonner';

export function AptosAccountDisplay() {
  const { isZh } = useLanguage();
  const {
    aptosAccount,
    balance,
    loading,
    error,
    refresh,
    bindSelfCustodyWallet,
    isManaged,
    isSelfCustody,
    hasAptosAccount,
  } = useAptosAccount();

  const [copied, setCopied] = useState(false);
  const [showBindModal, setShowBindModal] = useState(false);
  const [bindAddress, setBindAddress] = useState('');
  const [bindPublicKey, setBindPublicKey] = useState('');
  const [binding, setBinding] = useState(false);

  /**
   * 复制地址到剪贴板
   */
  const handleCopyAddress = async () => {
    if (!aptosAccount?.aptos_address) return;

    try {
      await navigator.clipboard.writeText(aptosAccount.aptos_address);
      setCopied(true);
      toast.success(isZh ? '地址已复制' : 'Address copied');
      setTimeout(() => setCopied(false), 2000);
    } catch (err) {
      console.error('复制失败:', err);
      toast.error(isZh ? '复制失败' : 'Copy failed');
    }
  };

  /**
   * 绑定自托管钱包
   */
  const handleBind = async () => {
    if (!bindAddress) {
      toast.error(isZh ? '请输入 APTOS 地址' : 'Please enter APTOS address');
      return;
    }

    // 验证地址格式
    if (!/^0x[a-fA-F0-9]{1,64}$/.test(bindAddress)) {
      toast.error(isZh ? '无效的 APTOS 地址格式' : 'Invalid APTOS address format');
      return;
    }

    setBinding(true);
    try {
      await bindSelfCustodyWallet(bindAddress, bindPublicKey || undefined);
      toast.success(isZh ? '绑定成功' : 'Binding successful');
      setShowBindModal(false);
      setBindAddress('');
      setBindPublicKey('');
    } catch (err: any) {
      console.error('绑定失败:', err);
      toast.error(isZh ? `绑定失败：${err.message}` : `Binding failed: ${err.message}`);
    } finally {
      setBinding(false);
    }
  };

  /**
   * 打开区块浏览器
   */
  const openExplorer = () => {
    if (!aptosAccount?.aptos_address) return;

    const network = aptosAccount.aptos_network;
    let explorerUrl = '';

    switch (network) {
      case 'mainnet':
        explorerUrl = `https://explorer.aptoslabs.com/account/${aptosAccount.aptos_address}?network=mainnet`;
        break;
      case 'testnet':
        explorerUrl = `https://explorer.aptoslabs.com/account/${aptosAccount.aptos_address}?network=testnet`;
        break;
      case 'devnet':
        explorerUrl = `https://explorer.aptoslabs.com/account/${aptosAccount.aptos_address}?network=devnet`;
        break;
      default:
        toast.info(isZh ? '本地网络暂无区块浏览器' : 'No explorer available for local network');
        return;
    }

    window.open(explorerUrl, '_blank');
  };

  // 加载中状态
  if (loading && !aptosAccount) {
    return (
      <Card>
        <CardHeader>
          <CardTitle className="flex items-center">
            <Wallet className="w-5 h-5 mr-2" />
            {isZh ? 'APTOS 账户' : 'APTOS Account'}
          </CardTitle>
        </CardHeader>
        <CardContent>
          <div className="flex items-center justify-center py-8">
            <div className="animate-spin rounded-full h-8 w-8 border-2 border-blue-600 border-t-transparent"></div>
            <span className="ml-3 text-gray-600">
              {isZh ? '加载中...' : 'Loading...'}
            </span>
          </div>
        </CardContent>
      </Card>
    );
  }

  // 错误状态
  if (error) {
    return (
      <Card>
        <CardHeader>
          <CardTitle className="flex items-center">
            <Wallet className="w-5 h-5 mr-2" />
            {isZh ? 'APTOS 账户' : 'APTOS Account'}
          </CardTitle>
        </CardHeader>
        <CardContent>
          <div className="bg-red-50 border border-red-200 rounded-lg p-4">
            <p className="text-red-700 text-sm">
              {isZh ? '加载失败：' : 'Failed to load: '}
              {error}
            </p>
            <Button
              variant="outline"
              size="sm"
              onClick={refresh}
              className="mt-2"
            >
              <RefreshCw className="w-4 h-4 mr-2" />
              {isZh ? '重试' : 'Retry'}
            </Button>
          </div>
        </CardContent>
      </Card>
    );
  }

  // 未找到账户
  if (!hasAptosAccount) {
    return (
      <Card>
        <CardHeader>
          <CardTitle className="flex items-center">
            <Wallet className="w-5 h-5 mr-2" />
            {isZh ? 'APTOS 账户' : 'APTOS Account'}
          </CardTitle>
        </CardHeader>
        <CardContent>
          <div className="bg-yellow-50 border border-yellow-200 rounded-lg p-4">
            <p className="text-yellow-700 text-sm mb-3">
              {isZh
                ? '您还没有 APTOS 账户。系统会在您首次登录时自动为您创建托管账户。'
                : 'You don\'t have an APTOS account yet. The system will automatically create a managed account for you on first login.'}
            </p>
            <Button
              variant="outline"
              size="sm"
              onClick={refresh}
            >
              <RefreshCw className="w-4 h-4 mr-2" />
              {isZh ? '刷新' : 'Refresh'}
            </Button>
          </div>
        </CardContent>
      </Card>
    );
  }

  // 显示账户信息
  return (
    <>
      <Card>
        <CardHeader>
          <div className="flex items-center justify-between">
            <CardTitle className="flex items-center">
              <Wallet className="w-5 h-5 mr-2" />
              {isZh ? 'APTOS 账户' : 'APTOS Account'}
            </CardTitle>
            <Button
              variant="ghost"
              size="sm"
              onClick={refresh}
              disabled={loading}
            >
              <RefreshCw className={`w-4 h-4 ${loading ? 'animate-spin' : ''}`} />
            </Button>
          </div>
        </CardHeader>
        <CardContent className="space-y-4">
          {/* 账户类型标签 */}
          <div className="flex items-center space-x-2">
            {isManaged ? (
              <div className="flex items-center bg-blue-100 text-blue-700 px-3 py-1 rounded-full text-sm">
                <Lock className="w-4 h-4 mr-1" />
                {isZh ? '托管账户' : 'Managed Account'}
              </div>
            ) : (
              <div className="flex items-center bg-green-100 text-green-700 px-3 py-1 rounded-full text-sm">
                <Key className="w-4 h-4 mr-1" />
                {isZh ? '自托管账户' : 'Self-Custody Account'}
              </div>
            )}
            <div className="bg-gray-100 text-gray-700 px-3 py-1 rounded-full text-sm">
              {aptosAccount.aptos_network.toUpperCase()}
            </div>
          </div>

          {/* APTOS 地址 */}
          <div className="space-y-2">
            <Label className="text-sm font-medium text-gray-700">
              {isZh ? 'APTOS 地址' : 'APTOS Address'}
            </Label>
            <div className="flex items-center space-x-2">
              <Input
                value={aptosAccount.aptos_address}
                readOnly
                className="font-mono text-sm"
              />
              <Button
                variant="outline"
                size="sm"
                onClick={handleCopyAddress}
              >
                {copied ? (
                  <Check className="w-4 h-4 text-green-600" />
                ) : (
                  <Copy className="w-4 h-4" />
                )}
              </Button>
              {aptosAccount.aptos_network !== 'local' && (
                <Button
                  variant="outline"
                  size="sm"
                  onClick={openExplorer}
                >
                  <ExternalLink className="w-4 h-4" />
                </Button>
              )}
            </div>
          </div>

          {/* 余额 */}
          {balance && (
            <div className="space-y-2">
              <Label className="text-sm font-medium text-gray-700">
                {isZh ? '余额' : 'Balance'}
              </Label>
              <div className="bg-gray-50 border border-gray-200 rounded-lg p-3">
                <div className="text-2xl font-bold text-gray-900">
                  {balance.formattedBalance} <span className="text-lg text-gray-600">APT</span>
                </div>
                <div className="text-xs text-gray-500 mt-1">
                  {balance.balance} octas
                </div>
              </div>
            </div>
          )}

          {/* 账户信息 */}
          <div className="text-xs text-gray-500 space-y-1">
            <div>
              {isZh ? '创建时间：' : 'Created: '}
              {new Date(aptosAccount.created_at).toLocaleString()}
            </div>
            {aptosAccount.last_used_at && (
              <div>
                {isZh ? '最后使用：' : 'Last used: '}
                {new Date(aptosAccount.last_used_at).toLocaleString()}
              </div>
            )}
          </div>

          {/* 操作按钮 */}
          {isManaged && (
            <div className="pt-4 border-t">
              <Button
                variant="outline"
                onClick={() => setShowBindModal(true)}
                className="w-full"
              >
                <Key className="w-4 h-4 mr-2" />
                {isZh ? '升级到自托管钱包' : 'Upgrade to Self-Custody Wallet'}
              </Button>
              <p className="text-xs text-gray-500 mt-2">
                {isZh
                  ? '绑定您自己的 APTOS 钱包（如 Petra、Martian），完全掌控私钥'
                  : 'Bind your own APTOS wallet (e.g. Petra, Martian) to fully control your private keys'}
              </p>
            </div>
          )}
        </CardContent>
      </Card>

      {/* 绑定自托管钱包弹窗 */}
      {showBindModal && (
        <div className="fixed inset-0 bg-black/50 flex items-center justify-center z-50">
          <Card className="w-full max-w-md mx-4">
            <CardHeader>
              <CardTitle>
                {isZh ? '绑定自托管 APTOS 钱包' : 'Bind Self-Custody APTOS Wallet'}
              </CardTitle>
            </CardHeader>
            <CardContent className="space-y-4">
              <div className="bg-yellow-50 border border-yellow-200 rounded-lg p-3 text-sm text-yellow-700">
                {isZh
                  ? '⚠️ 绑定后，您的托管账户将被替换为自托管账户。请确保您有该 APTOS 地址的私钥访问权限。'
                  : '⚠️ After binding, your managed account will be replaced with a self-custody account. Make sure you have access to the private key of this APTOS address.'}
              </div>

              <div className="space-y-2">
                <Label htmlFor="aptos-address">
                  {isZh ? 'APTOS 地址' : 'APTOS Address'}
                  <span className="text-red-500 ml-1">*</span>
                </Label>
                <Input
                  id="aptos-address"
                  placeholder="0x..."
                  value={bindAddress}
                  onChange={(e) => setBindAddress(e.target.value)}
                  className="font-mono"
                />
              </div>

              <div className="space-y-2">
                <Label htmlFor="public-key">
                  {isZh ? '公钥（可选）' : 'Public Key (Optional)'}
                </Label>
                <Input
                  id="public-key"
                  placeholder="0x..."
                  value={bindPublicKey}
                  onChange={(e) => setBindPublicKey(e.target.value)}
                  className="font-mono"
                />
                <p className="text-xs text-gray-500">
                  {isZh
                    ? '如果您知道公钥，可以填写以便系统验证'
                    : 'If you know the public key, you can fill it in for verification'}
                </p>
              </div>

              <div className="flex space-x-3">
                <Button
                  variant="outline"
                  onClick={() => {
                    setShowBindModal(false);
                    setBindAddress('');
                    setBindPublicKey('');
                  }}
                  disabled={binding}
                  className="flex-1"
                >
                  {isZh ? '取消' : 'Cancel'}
                </Button>
                <Button
                  onClick={handleBind}
                  disabled={binding || !bindAddress}
                  className="flex-1"
                >
                  {binding ? (
                    <>
                      <div className="animate-spin rounded-full h-4 w-4 border-2 border-white border-t-transparent mr-2"></div>
                      {isZh ? '绑定中...' : 'Binding...'}
                    </>
                  ) : (
                    <>
                      <Key className="w-4 h-4 mr-2" />
                      {isZh ? '确认绑定' : 'Confirm Bind'}
                    </>
                  )}
                </Button>
              </div>
            </CardContent>
          </Card>
        </div>
      )}
    </>
  );
}
