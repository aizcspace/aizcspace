import { useState, useEffect } from 'react';
import { Button } from './ui/button';
import { Card, CardContent, CardHeader, CardTitle } from './ui/card';

interface WalletInfo {
  name: string;
  detected: boolean;
  version?: string;
  isConnected?: boolean;
  accounts?: string[];
}

export function WalletDebugger() {
  const [wallets, setWallets] = useState<WalletInfo[]>([]);
  const [logs, setLogs] = useState<string[]>([]);

  const addLog = (message: string) => {
    const timestamp = new Date().toLocaleTimeString();
    setLogs(prev => [...prev, `[${timestamp}] ${message}`]);
  };

  const detectWallets = () => {
    addLog('🔍 开始检测钱包...');
    const detectedWallets: WalletInfo[] = [];

    // 检测 MetaMask
    if (typeof window !== 'undefined' && (window as any).ethereum) {
      const ethereum = (window as any).ethereum;
      
      if (ethereum.isMetaMask) {
        detectedWallets.push({
          name: 'MetaMask',
          detected: true,
          version: ethereum.version,
        });
        addLog('✅ MetaMask 检测到');
      } else {
        detectedWallets.push({
          name: 'MetaMask',
          detected: false,
        });
        addLog('❌ MetaMask 未检测到');
      }

      // 检测其他钱包
      if (ethereum.isTrust) {
        detectedWallets.push({
          name: 'Trust Wallet',
          detected: true,
        });
        addLog('✅ Trust Wallet 检测到');
      }

      if (ethereum.isCoinbaseWallet) {
        detectedWallets.push({
          name: 'Coinbase Wallet',
          detected: true,
        });
        addLog('✅ Coinbase Wallet 检测到');
      }
    } else {
      addLog('❌ 未检测到任何以太坊钱包');
    }

    // 检测 Phantom (Solana)
    if (typeof window !== 'undefined' && (window as any).solana) {
      const solana = (window as any).solana;
      if (solana.isPhantom) {
        detectedWallets.push({
          name: 'Phantom (Solana)',
          detected: true,
        });
        addLog('✅ Phantom Wallet 检测到');
      }
    } else {
      addLog('❌ 未检测到 Phantom Wallet');
    }

    setWallets(detectedWallets);
    addLog(`🔍 检测完成，发现 ${detectedWallets.filter(w => w.detected).length} 个钱包`);
  };

  const testConnection = async (walletName: string) => {
    addLog(`🔗 测试连接 ${walletName}...`);
    
    try {
      if (walletName === 'MetaMask' || walletName === 'Trust Wallet' || walletName === 'Coinbase Wallet') {
        if ((window as any).ethereum) {
          const accounts = await (window as any).ethereum.request({
            method: 'eth_requestAccounts',
          });
          addLog(`✅ ${walletName} 连接成功，账户: ${accounts[0]}`);
        }
      } else if (walletName === 'Phantom (Solana)') {
        if ((window as any).solana) {
          const response = await (window as any).solana.connect();
          addLog(`✅ Phantom 连接成功，公钥: ${response.publicKey.toString()}`);
        }
      }
    } catch (error: any) {
      addLog(`❌ ${walletName} 连接失败: ${error.message}`);
    }
  };

  const clearLogs = () => {
    setLogs([]);
  };

  useEffect(() => {
    detectWallets();
  }, []);

  return (
    <div className="max-w-4xl mx-auto p-6 space-y-6">
      <Card>
        <CardHeader>
          <CardTitle>钱包连接调试器</CardTitle>
        </CardHeader>
        <CardContent className="space-y-4">
          <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
            {wallets.map((wallet, index) => (
              <div
                key={index}
                className={`p-4 border rounded-lg ${
                  wallet.detected ? 'border-green-500 bg-green-50' : 'border-red-500 bg-red-50'
                }`}
              >
                <div className="flex items-center justify-between">
                  <div>
                    <h3 className="font-semibold">{wallet.name}</h3>
                    <p className={`text-sm ${wallet.detected ? 'text-green-600' : 'text-red-600'}`}>
                      {wallet.detected ? '已检测到' : '未检测到'}
                    </p>
                    {wallet.version && (
                      <p className="text-xs text-gray-500">版本: {wallet.version}</p>
                    )}
                  </div>
                  {wallet.detected && (
                    <Button
                      size="sm"
                      onClick={() => testConnection(wallet.name)}
                      className="bg-blue-500 hover:bg-blue-600"
                    >
                      测试连接
                    </Button>
                  )}
                </div>
              </div>
            ))}
          </div>
          <div className="flex gap-2">
            <Button onClick={detectWallets} variant="outline">
              重新检测
            </Button>
            <Button onClick={clearLogs} variant="outline">
              清空日志
            </Button>
          </div>
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle>调试日志</CardTitle>
        </CardHeader>
        <CardContent>
          <div className="bg-gray-900 text-green-400 p-4 rounded-lg font-mono text-sm max-h-96 overflow-y-auto">
            {logs.length === 0 ? (
              <p className="text-gray-500">暂无日志</p>
            ) : (
              logs.map((log, index) => (
                <div key={index} className="mb-1">
                  {log}
                </div>
              ))
            )}
          </div>
        </CardContent>
      </Card>
    </div>
  );
}
