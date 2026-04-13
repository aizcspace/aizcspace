import { useState } from 'react';
import { useNavigationAdapter } from '@/packages/core/platform';
import {
  MessageSquare,
  Plus,
  Bell,
  Search,
  Flame,
  Clock,
  HelpCircle,
  Bookmark,
  User,
  Settings,
} from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Badge } from '@/components/ui/badge';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from '@/components/ui/dialog';
import { useToast } from '@/hooks/use-toast';
import { PostList } from '../components/PostList';
import { PostEditor } from '../components/CommentEditor';
import { useUnreadCount } from '../hooks/useForum';

export default function ForumPage() {
  const navigation = useNavigationAdapter();
  const { toast } = useToast();
  const [searchQuery, setSearchQuery] = useState('');
  const [showCreateDialog, setShowCreateDialog] = useState(false);
  const [viewMode, setViewMode] = useState<'list' | 'card'>('list');

  const { data: unreadData } = useUnreadCount();
  const unreadCount = unreadData?.data?.count || 0;

  const handleSearch = (e: React.FormEvent) => {
    e.preventDefault();
    if (searchQuery.trim()) {
      navigation.push(`/console/forum/search?q=${encodeURIComponent(searchQuery)}`);
    }
  };

  return (
    <div className="container mx-auto space-y-6 p-6">
      {/* Header */}
      <div className="flex flex-col gap-4 md:flex-row md:items-center md:justify-between">
        <div className="flex items-center gap-3">
          <div className="flex h-10 w-10 items-center justify-center rounded-lg bg-primary">
            <MessageSquare className="h-5 w-5 text-primary-foreground" />
          </div>
          <div>
            <h1 className="text-2xl font-bold">论坛</h1>
            <p className="text-sm text-muted-foreground">交流讨论，分享知识</p>
          </div>
        </div>

        <div className="flex items-center gap-2">
          {/* Search */}
          <form onSubmit={handleSearch} className="relative">
            <Search className="absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
            <Input
              placeholder="搜索帖子..."
              value={searchQuery}
              onChange={(e) => setSearchQuery(e.target.value)}
              className="w-64 pl-9"
            />
          </form>

          {/* Notifications */}
          <Button
            variant="outline"
            size="icon"
            className="relative"
            onClick={() => navigation.push('/console/forum/notifications')}
          >
            <Bell className="h-4 w-4" />
            {unreadCount > 0 && (
              <Badge
                variant="destructive"
                className="absolute -right-1 -top-1 h-5 w-5 items-center justify-center rounded-full p-0 text-xs"
              >
                {unreadCount > 99 ? '99+' : unreadCount}
              </Badge>
            )}
          </Button>

          {/* Create Post */}
          <Dialog open={showCreateDialog} onOpenChange={setShowCreateDialog}>
            <DialogTrigger asChild>
              <Button>
                <Plus className="mr-2 h-4 w-4" />
                发帖
              </Button>
            </DialogTrigger>
            <DialogContent className="max-w-3xl">
              <DialogHeader>
                <DialogTitle>发布新帖</DialogTitle>
              </DialogHeader>
              <PostEditor
                onSuccess={() => {
                  setShowCreateDialog(false);
                  toast({ title: '发布成功' });
                }}
                onCancel={() => setShowCreateDialog(false)}
              />
            </DialogContent>
          </Dialog>
        </div>
      </div>

      {/* Main Content */}
      <div className="grid grid-cols-1 gap-6 lg:grid-cols-4">
        {/* Sidebar */}
        <div className="space-y-4 lg:col-span-1">
          {/* Quick Links */}
          <div className="rounded-lg border bg-card p-4">
            <h3 className="mb-3 font-semibold">快速导航</h3>
            <nav className="space-y-1">
              <Button
                variant="ghost"
                className="w-full justify-start"
                onClick={() => navigation.push('/console/forum')}
              >
                <Clock className="mr-2 h-4 w-4" />
                最新帖子
              </Button>
              <Button
                variant="ghost"
                className="w-full justify-start"
                onClick={() => navigation.push('/console/forum?sort=popular')}
              >
                <Flame className="mr-2 h-4 w-4" />
                热门帖子
              </Button>
              <Button
                variant="ghost"
                className="w-full justify-start"
                onClick={() => navigation.push('/console/forum?type=question')}
              >
                <HelpCircle className="mr-2 h-4 w-4" />
                问答专区
              </Button>
              <Button
                variant="ghost"
                className="w-full justify-start"
                onClick={() => navigation.push('/console/forum/favorites')}
              >
                <Bookmark className="mr-2 h-4 w-4" />
                我的收藏
              </Button>
              <Button
                variant="ghost"
                className="w-full justify-start"
                onClick={() => navigation.push('/console/forum/profile')}
              >
                <User className="mr-2 h-4 w-4" />
                个人主页
              </Button>
            </nav>
          </div>

          {/* Categories */}
          <div className="rounded-lg border bg-card p-4">
            <h3 className="mb-3 font-semibold">分类</h3>
            <nav className="space-y-1">
              <Button variant="ghost" className="w-full justify-start">
                技术讨论
                <Badge variant="secondary" className="ml-auto">128</Badge>
              </Button>
              <Button variant="ghost" className="w-full justify-start">
                产品反馈
                <Badge variant="secondary" className="ml-auto">56</Badge>
              </Button>
              <Button variant="ghost" className="w-full justify-start">
                经验分享
                <Badge variant="secondary" className="ml-auto">89</Badge>
              </Button>
              <Button variant="ghost" className="w-full justify-start">
                闲聊灌水
                <Badge variant="secondary" className="ml-auto">234</Badge>
              </Button>
            </nav>
          </div>

          {/* Hot Tags */}
          <div className="rounded-lg border bg-card p-4">
            <h3 className="mb-3 font-semibold">热门标签</h3>
            <div className="flex flex-wrap gap-2">
              {['AI', '区块链', 'Web3', '开发', '设计', '产品'].map((tag) => (
                <Badge
                  key={tag}
                  variant="secondary"
                  className="cursor-pointer hover:bg-primary hover:text-primary-foreground"
                  onClick={() => navigation.push(`/console/forum?tag=${tag}`)}
                >
                  #{tag}
                </Badge>
              ))}
            </div>
          </div>
        </div>

        {/* Content */}
        <div className="lg:col-span-3">
          <Tabs defaultValue="all" className="space-y-4">
            <TabsList>
              <TabsTrigger value="all">全部</TabsTrigger>
              <TabsTrigger value="essence">精华</TabsTrigger>
              <TabsTrigger value="question">问答</TabsTrigger>
              <TabsTrigger value="share">分享</TabsTrigger>
            </TabsList>

            <TabsContent value="all" className="space-y-4">
              <PostList sortBy="latest" viewMode={viewMode} />
            </TabsContent>

            <TabsContent value="essence" className="space-y-4">
              <PostList sortBy="popular" viewMode={viewMode} />
            </TabsContent>

            <TabsContent value="question" className="space-y-4">
              <PostList type="question" viewMode={viewMode} />
            </TabsContent>

            <TabsContent value="share" className="space-y-4">
              <PostList type="share" viewMode={viewMode} />
            </TabsContent>
          </Tabs>
        </div>
      </div>
    </div>
  );
}
