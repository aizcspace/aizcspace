// Wallet Connection Status Component
import { useWallet } from '@aptos-labs/wallet-adapter-react';
import { useCurrentUser } from '@/hooks/useAuthQuery';
import { Button } from '@/components/ui/button';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { Wallet, LogOut, Copy, ExternalLink } from 'lucide-react';
import { useToast } from '@/hooks/use-toast';

export function WalletStatus() {
  const { account, connected, disconnect } = useWallet();
  const { data: user } = useCurrentUser();
  const { toast } = useToast();

  const copyAddress = () => {
    if (account?.address) {
      navigator.clipboard.writeText(account.address.toString());
      toast({
        title: 'Address copied',
        description: 'Wallet address copied to clipboard',
      });
    }
  };

  const viewOnExplorer = () => {
    if (account?.address) {
      window.open(
        `https://explorer.aptoslabs.com/account/${account.address.toString()}`,
        '_blank'
      );
    }
  };

  const handleDisconnect = () => {
    disconnect();
    localStorage.removeItem('access_token');
    toast({
      title: 'Disconnected',
      description: 'Wallet disconnected successfully',
    });
  };

  if (!connected || !account) {
    return null;
  }

  return (
    <DropdownMenu>
      <DropdownMenuTrigger asChild>
        <Button variant="outline" className="gap-2">
          <Wallet className="w-4 h-4" />
          <span className="hidden sm:inline">
            {account.address.toString().slice(0, 6)}...{account.address.toString().slice(-4)}
          </span>
          <span className="sm:hidden">
            {account.address.toString().slice(0, 4)}...{account.address.toString().slice(-2)}
          </span>
        </Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end" className="w-56">
        <div className="px-2 py-1.5 text-sm">
          <div className="font-medium">{user?.username || 'Wallet User'}</div>
          <div className="text-xs text-muted-foreground truncate">
            {account.address.toString()}
          </div>
        </div>
        <DropdownMenuSeparator />
        <DropdownMenuItem onClick={copyAddress}>
          <Copy className="w-4 h-4 mr-2" />
          Copy Address
        </DropdownMenuItem>
        <DropdownMenuItem onClick={viewOnExplorer}>
          <ExternalLink className="w-4 h-4 mr-2" />
          View on Explorer
        </DropdownMenuItem>
        <DropdownMenuSeparator />
        <DropdownMenuItem onClick={handleDisconnect} className="text-red-600">
          <LogOut className="w-4 h-4 mr-2" />
          Disconnect
        </DropdownMenuItem>
      </DropdownMenuContent>
    </DropdownMenu>
  );
}
