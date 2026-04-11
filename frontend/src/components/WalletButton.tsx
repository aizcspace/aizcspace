/**
 * 钱包连接按钮组件
 */

import React, { useState } from 'react';
import { useWallet } from '@/hooks/useWallet';
import { Button } from '@/components/ui/button';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import { Wallet, Copy, ExternalLink, LogOut, ChevronDown } from 'lucide-react';
import { useToast } from '@/hooks/use-toast';
import { getExplorerUrl } from '@/config/aptos';
import { Badge } from '@/components/ui/badge';

export function WalletButton() {
  const {
    connected,
    connecting,
    address,
    formattedAddress,
    walletName,
    connect,
    disconnect,
    getBalance,
  } = useWallet();

  const { toast } = useToast();
  const [showWalletDialog, setShowWalletDialog] = useState(false);
  const [balance, setBalance] = useState<string>('0');

  // 加载余额
  React.useEffect(() => {
    if (connected && address) {
      getBalance().then((bal) => {
        const aptBalance = Number(bal) / 100000000; // 转换为 APT
        setBalance(aptBalance.toFixed(4));
      });
    }
  }, [connected, address, getBalance]);

  // 复制地址
  const handleCopyAddress = async () => {
    if (address) {
      await navigator.clipboard.writeText(address);
      toast({
        title: '已复制',
        description: '钱包地址已复制到剪贴板',
      });
    }
  };

  // 在区块链浏览器中查看
  const handleViewInExplorer = () => {
    if (address) {
      window.open(getExplorerUrl('account', address), '_blank');
    }
  };

  // 连接钱包
  const handleConnect = async () => {
    try {
      await connect();
      setShowWalletDialog(false);
    } catch (error) {
      console.error('Failed to connect wallet:', error);
    }
  };

  // 未连接状态
  if (!connected) {
    return (
      <>
        <Button
          onClick={handleConnect}
          disabled={connecting}
          variant="default"
          size="default"
        >
          <Wallet className="h-4 w-4 mr-2" />
          {connecting ? '连接中...' : '连接钱包'}
        </Button>

        {/* 钱包选择对话框（可选） */}
        <Dialog open={showWalletDialog} onOpenChange={setShowWalletDialog}>
          <DialogContent>
            <DialogHeader>
              <DialogTitle>选择钱包</DialogTitle>
              <DialogDescription>
                选择您要连接的 Aptos 钱包
              </DialogDescription>
            </DialogHeader>

            <div className="space-y-2">
              <Button
                onClick={handleConnect}
                variant="outline"
                className="w-full justify-start"
              >
                <img
                  src="/wallets/petra.png"
                  alt="Petra"
                  className="h-6 w-6 mr-3"
                  onError={(e) => {
                    e.currentTarget.style.display = 'none';
                  }}
                />
                Petra Wallet
              </Button>

              <Button
                onClick={handleConnect}
                variant="outline"
                className="w-full justify-start"
              >
                <img
                  src="/wallets/martian.png"
                  alt="Martian"
                  className="h-6 w-6 mr-3"
                  onError={(e) => {
                    e.currentTarget.style.display = 'none';
                  }}
                />
                Martian Wallet
              </Button>
            </div>

            <p className="text-xs text-muted-foreground mt-4">
              没有钱包？{' '}
              <a
                href="https://petra.app"
                target="_blank"
                rel="noopener noreferrer"
                className="text-primary hover:underline"
              >
                安装 Petra Wallet
              </a>
            </p>
          </DialogContent>
        </Dialog>
      </>
    );
  }

  // 已连接状态
  return (
    <DropdownMenu>
      <DropdownMenuTrigger asChild>
        <Button variant="outline" size="default">
          <Wallet className="h-4 w-4 mr-2" />
          <span className="hidden sm:inline">{formattedAddress}</span>
          <span className="sm:hidden">钱包</span>
          <ChevronDown className="h-4 w-4 ml-2" />
        </Button>
      </DropdownMenuTrigger>

      <DropdownMenuContent align="end" className="w-64">
        <DropdownMenuLabel>
          <div className="flex flex-col space-y-1">
            <p className="text-sm font-medium">我的钱包</p>
            <div className="flex items-center gap-2">
              <Badge variant="secondary" className="text-xs">
                {walletName || 'Petra'}
              </Badge>
              <Badge variant="outline" className="text-xs">
                {balance} APT
              </Badge>
            </div>
          </div>
        </DropdownMenuLabel>

        <DropdownMenuSeparator />

        <DropdownMenuItem onClick={handleCopyAddress}>
          <Copy className="h-4 w-4 mr-2" />
          复制地址
        </DropdownMenuItem>

        <DropdownMenuItem onClick={handleViewInExplorer}>
          <ExternalLink className="h-4 w-4 mr-2" />
          在浏览器中查看
        </DropdownMenuItem>

        <DropdownMenuSeparator />

        <DropdownMenuItem onClick={disconnect} className="text-destructive">
          <LogOut className="h-4 w-4 mr-2" />
          断开连接
        </DropdownMenuItem>
      </DropdownMenuContent>
    </DropdownMenu>
  );
}
