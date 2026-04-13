// Wallet Selector Component
import { useWallet } from '@aptos-labs/wallet-adapter-react';
import { useAptosWalletLogin } from '@/hooks/useAptosWalletLogin';
import { Button } from '@/components/ui/button';
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from '@/components/ui/dialog';
import { Loader2, Wallet } from 'lucide-react';
import { useState } from 'react';

interface WalletSelectorProps {
  onSuccess?: () => void;
  trigger?: React.ReactNode;
}

export function WalletSelector({ onSuccess, trigger }: WalletSelectorProps) {
  const [open, setOpen] = useState(false);
  const { wallets, connect, connected, account } = useWallet();
  const walletLogin = useAptosWalletLogin();

  const handleConnect = async (walletName: string) => {
    try {
      // 1. Connect wallet
      await connect(walletName);

      // 2. Login with wallet
      const result = await walletLogin.mutateAsync();

      if (result) {
        setOpen(false);
        onSuccess?.();
      }
    } catch (error) {
      console.error('Wallet connection failed:', error);
    }
  };

  // If already connected and logged in, show connected state
  if (connected && account) {
    return (
      <div className="flex items-center gap-2">
        <div className="flex items-center gap-2 px-3 py-1.5 bg-green-50 text-green-700 rounded-full text-sm">
          <div className="w-2 h-2 bg-green-500 rounded-full" />
          {account.address.toString().slice(0, 6)}...{account.address.toString().slice(-4)}
        </div>
      </div>
    );
  }

  return (
    <Dialog open={open} onOpenChange={setOpen}>
      <DialogTrigger asChild>
        {trigger || (
          <Button variant="outline" className="gap-2">
            <Wallet className="w-4 h-4" />
            Connect Wallet
          </Button>
        )}
      </DialogTrigger>
      <DialogContent className="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>Connect Wallet</DialogTitle>
        </DialogHeader>
        <div className="grid gap-3 py-4">
          {wallets.map((wallet) => (
            <Button
              key={wallet.name}
              variant="outline"
              className="justify-start gap-3 h-14"
              onClick={() => handleConnect(wallet.name)}
              disabled={walletLogin.isPending}
            >
              {wallet.icon && (
                <img
                  src={wallet.icon}
                  alt={wallet.name}
                  className="w-8 h-8 rounded"
                />
              )}
              <div className="flex-1 text-left">
                <div className="font-medium">{wallet.name}</div>
                <div className="text-xs text-muted-foreground">
                  {wallet.readyState === 'Installed' ? 'Installed' : 'Not installed'}
                </div>
              </div>
              {walletLogin.isPending && (
                <Loader2 className="w-4 h-4 animate-spin" />
              )}
            </Button>
          ))}
        </div>
        <div className="text-xs text-muted-foreground text-center">
          By connecting, you agree to sign a message to authenticate your wallet.
          No blockchain transaction will be triggered.
        </div>
      </DialogContent>
    </Dialog>
  );
}
