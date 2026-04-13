import { useEffect, useState } from 'react';
import { useSearchParams } from 'react-router-dom';
import { useNavigationAdapter } from '@/packages/core/platform';
import { toast } from 'sonner';
import {
  Github,
  Chrome,
  Gitlab,
  Link2,
  Unlink,
  AlertCircle,
  CheckCircle2,
  Loader2,
} from 'lucide-react';

// Microsoft icon not available in lucide-react, use custom SVG
const MicrosoftIcon = () => (
  <svg viewBox="0 0 21 21" className="h-5 w-5">
    <rect x="1" y="1" width="9" height="9" fill="currentColor" />
    <rect x="11" y="1" width="9" height="9" fill="currentColor" />
    <rect x="1" y="11" width="9" height="9" fill="currentColor" />
    <rect x="11" y="11" width="9" height="9" fill="currentColor" />
  </svg>
);

import { Button } from '@/components/ui/button';
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from '@/components/ui/card';
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog';
import { Badge } from '@/components/ui/badge';
import { Separator } from '@/components/ui/separator';
import { useLanguage } from '@/context/LanguageContext';
import { authApi } from '@/services/api/auth';
import type { SocialIdentity, SocialProvider } from '@/types/api';

interface ProviderConfig {
  id: SocialProvider;
  name: string;
  icon: React.ReactNode;
  color: string;
  bgColor: string;
}

const providers: ProviderConfig[] = [
  {
    id: 'google',
    name: 'Google',
    icon: <Chrome className="w-5 h-5" />,
    color: 'text-red-500',
    bgColor: 'bg-red-50 hover:bg-red-100',
  },
  {
    id: 'github',
    name: 'GitHub',
    icon: <Github className="w-5 h-5" />,
    color: 'text-gray-700',
    bgColor: 'bg-gray-50 hover:bg-gray-100',
  },
  {
    id: 'gitlab',
    name: 'GitLab',
    icon: <Gitlab className="w-5 h-5" />,
    color: 'text-orange-500',
    bgColor: 'bg-orange-50 hover:bg-orange-100',
  },
  {
    id: 'microsoft',
    name: 'Microsoft',
    icon: <MicrosoftIcon />,
    color: 'text-blue-500',
    bgColor: 'bg-blue-50 hover:bg-blue-100',
  },
];

export function SocialBindingPage() {
  const { isZh } = useLanguage();
  const navigation = useNavigationAdapter();
  const [searchParams] = useSearchParams();

  const [identities, setIdentities] = useState<SocialIdentity[]>([]);
  const [loading, setLoading] = useState(true);
  const [bindingProvider, setBindingProvider] = useState<SocialProvider | null>(null);
  const [unlinkingProvider, setUnlinkingProvider] = useState<SocialProvider | null>(null);
  const [showUnlinkDialog, setShowUnlinkDialog] = useState(false);
  const [processingUnlink, setProcessingUnlink] = useState(false);

  // Check for OAuth callback
  useEffect(() => {
    const code = searchParams.get('code');
    const state = searchParams.get('state');
    const error = searchParams.get('error');
    const provider = searchParams.get('provider') as SocialProvider | null;

    if (error) {
      toast.error(isZh ? `授权失败: ${error}` : `Authorization failed: ${error}`);
      // Clear URL params
      navigation.replace('/settings/social-binding');
      return;
    }

    if (code && provider) {
      handleOAuthCallback(provider, code, state);
    }
  }, [searchParams]);

  // Load social identities on mount
  useEffect(() => {
    loadSocialIdentities();
  }, []);

  const loadSocialIdentities = async () => {
    try {
      setLoading(true);
      const response = await authApi.getSocialIdentities();
      setIdentities(response.identities || []);
    } catch (error: any) {
      console.error('Failed to load social identities:', error);
      toast.error(isZh ? '加载社交账号失败' : 'Failed to load social accounts');
    } finally {
      setLoading(false);
    }
  };

  const handleOAuthCallback = async (
    provider: SocialProvider,
    code: string,
    state: string | null
  ) => {
    try {
      setBindingProvider(provider);

      // Exchange code for access token
      // Note: In production, this should be done on the backend
      // For now, we'll use the code directly as the access token for demo
      // In real implementation, you need to exchange code for token via your backend

      // Check if account is already linked to another user
      // const checkResult = await authApi.checkSocialAccount(provider, socialUserId);
      // if (checkResult.exists) {
      //   toast.error(isZh ? '该社交账号已被其他用户绑定' : 'This social account is already linked to another user');
      //   return;
      // }

      // Link the social account
      await authApi.linkSocialAccount({
        provider,
        accessToken: code,
      });

      toast.success(
        isZh
          ? `${providers.find((p) => p.id === provider)?.name} 账号绑定成功`
          : `${providers.find((p) => p.id === provider)?.name} account linked successfully`
      );

      // Refresh the list
      await loadSocialIdentities();
    } catch (error: any) {
      console.error('Failed to bind social account:', error);
      toast.error(
        isZh
          ? `绑定失败: ${error.message || '未知错误'}`
          : `Binding failed: ${error.message || 'Unknown error'}`
      );
    } finally {
      setBindingProvider(null);
      // Clear URL params
      navigation.replace('/settings/social-binding');
    }
  };

  const handleBind = async (provider: SocialProvider) => {
    try {
      setBindingProvider(provider);

      // Get OAuth URL from backend
      const redirectURI = `${window.location.origin}/settings/social-binding`;
      const state = JSON.stringify({
        provider,
        action: 'bind',
        timestamp: Date.now(),
      });

      const response = await authApi.getSocialAuthURL(provider, redirectURI, state);

      // Redirect to OAuth provider
      window.location.href = response.url;
    } catch (error: any) {
      console.error('Failed to get OAuth URL:', error);
      toast.error(isZh ? '获取授权链接失败' : 'Failed to get authorization URL');
      setBindingProvider(null);
    }
  };

  const handleUnlinkClick = (provider: SocialProvider) => {
    setUnlinkingProvider(provider);
    setShowUnlinkDialog(true);
  };

  const handleConfirmUnlink = async () => {
    if (!unlinkingProvider) return;

    try {
      setProcessingUnlink(true);

      await authApi.unlinkSocialAccount({
        provider: unlinkingProvider,
      });

      toast.success(
        isZh
          ? `${providers.find((p) => p.id === unlinkingProvider)?.name} 账号解绑成功`
          : `${providers.find((p) => p.id === unlinkingProvider)?.name} account unlinked successfully`
      );

      // Refresh the list
      await loadSocialIdentities();
    } catch (error: any) {
      console.error('Failed to unlink social account:', error);
      toast.error(
        isZh
          ? `解绑失败: ${error.message || '未知错误'}`
          : `Unlink failed: ${error.message || 'Unknown error'}`
      );
    } finally {
      setProcessingUnlink(false);
      setShowUnlinkDialog(false);
      setUnlinkingProvider(null);
    }
  };

  const isProviderLinked = (providerId: SocialProvider): boolean => {
    return identities.some((identity) => identity.provider === providerId);
  };

  const getLinkedIdentity = (providerId: SocialProvider): SocialIdentity | undefined => {
    return identities.find((identity) => identity.provider === providerId);
  };

  return (
    <div className="container max-w-2xl mx-auto py-8 px-4">
      <Card>
        <CardHeader>
          <CardTitle className="text-2xl">
            {isZh ? '社交账号绑定' : 'Social Account Binding'}
          </CardTitle>
          <CardDescription>
            {isZh
              ? '绑定社交账号，方便快速登录和账号安全'
              : 'Link social accounts for quick login and account security'}
          </CardDescription>
        </CardHeader>

        <CardContent className="space-y-6">
          {/* Info Alert */}
          <div className="bg-blue-50 border border-blue-200 rounded-lg p-4 flex items-start gap-3">
            <AlertCircle className="w-5 h-5 text-blue-500 mt-0.5 flex-shrink-0" />
            <div className="text-sm text-blue-700">
              <p className="font-medium mb-1">
                {isZh ? '绑定说明' : 'Binding Instructions'}
              </p>
              <p>
                {isZh
                  ? '绑定社交账号后，您可以使用这些账号快速登录。每个社交账号只能绑定到一个平台账号。'
                  : 'After linking social accounts, you can use them for quick login. Each social account can only be linked to one platform account.'}
              </p>
            </div>
          </div>

          <Separator />

          {/* Provider List */}
          <div className="space-y-4">
            {providers.map((provider) => {
              const linked = isProviderLinked(provider.id);
              const identity = getLinkedIdentity(provider.id);
              const isBinding = bindingProvider === provider.id;

              return (
                <div
                  key={provider.id}
                  className={`flex items-center justify-between p-4 rounded-lg border ${
                    linked ? 'border-green-200 bg-green-50/30' : 'border-gray-200'
                  }`}
                >
                  <div className="flex items-center gap-4">
                    <div
                      className={`w-10 h-10 rounded-full flex items-center justify-center ${
                        provider.bgColor
                      } ${provider.color}`}
                    >
                      {provider.icon}
                    </div>
                    <div>
                      <div className="flex items-center gap-2">
                        <h3 className="font-medium">{provider.name}</h3>
                        {linked && (
                          <Badge className="bg-green-100 text-green-700 border-transparent hover:bg-green-100">
                            <CheckCircle2 className="w-3 h-3 mr-1" />
                            {isZh ? '已绑定' : 'Linked'}
                          </Badge>
                        )}
                      </div>
                      {linked && identity && (
                        <p className="text-sm text-gray-500 mt-0.5">
                          {identity.userName || identity.email}
                        </p>
                      )}
                      {!linked && (
                        <p className="text-sm text-gray-500 mt-0.5">
                          {isZh ? '未绑定' : 'Not linked'}
                        </p>
                      )}
                    </div>
                  </div>

                  <div>
                    {linked ? (
                      <Button
                        variant="outline"
                        size="sm"
                        onClick={() => handleUnlinkClick(provider.id)}
                        disabled={isBinding || processingUnlink}
                      >
                        <Unlink className="w-4 h-4 mr-2" />
                        {isZh ? '解绑' : 'Unlink'}
                      </Button>
                    ) : (
                      <Button
                        variant="outline"
                        size="sm"
                        onClick={() => handleBind(provider.id)}
                        disabled={isBinding || loading}
                      >
                        {isBinding ? (
                          <>
                            <Loader2 className="w-4 h-4 mr-2 animate-spin" />
                            {isZh ? '绑定中...' : 'Binding...'}
                          </>
                        ) : (
                          <>
                            <Link2 className="w-4 h-4 mr-2" />
                            {isZh ? '绑定' : 'Link'}
                          </>
                        )}
                      </Button>
                    )}
                  </div>
                </div>
              );
            })}
          </div>

          {/* Security Note */}
          <Separator />

          <div className="text-sm text-gray-500">
            <p className="flex items-center gap-2">
              <AlertCircle className="w-4 h-4" />
              {isZh
                ? '为了账号安全，建议您至少绑定一个社交账号作为备用登录方式。'
                : 'For account security, we recommend linking at least one social account as a backup login method.'}
            </p>
          </div>
        </CardContent>
      </Card>

      {/* Unlink Confirmation Dialog */}
      <AlertDialog open={showUnlinkDialog} onOpenChange={setShowUnlinkDialog}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>
              {isZh ? '确认解绑' : 'Confirm Unlink'}
            </AlertDialogTitle>
            <AlertDialogDescription>
              {isZh
                ? `确定要解绑 ${
                    providers.find((p) => p.id === unlinkingProvider)?.name
                  } 账号吗？解绑后将无法使用该账号登录。`
                : `Are you sure you want to unlink your ${
                    providers.find((p) => p.id === unlinkingProvider)?.name
                  } account? You won't be able to login with it after unlinking.`}
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel disabled={processingUnlink}>
              {isZh ? '取消' : 'Cancel'}
            </AlertDialogCancel>
            <AlertDialogAction
              onClick={handleConfirmUnlink}
              disabled={processingUnlink}
              className="bg-red-500 hover:bg-red-600"
            >
              {processingUnlink ? (
                <>
                  <Loader2 className="w-4 h-4 mr-2 animate-spin" />
                  {isZh ? '解绑中...' : 'Unlinking...'}
                </>
              ) : (
                <>
                  <Unlink className="w-4 h-4 mr-2" />
                  {isZh ? '确认解绑' : 'Confirm Unlink'}
                </>
              )}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  );
}
