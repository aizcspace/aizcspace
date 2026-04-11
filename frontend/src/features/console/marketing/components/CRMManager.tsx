import { useState } from 'react';
import { useLanguage } from '@/context/LanguageContext';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from '@/components/ui/dialog';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table';
import { Badge } from '@/components/ui/badge';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import {
  Users,
  Plus,
  MoreHorizontal,
  Mail,
  Phone,
  Building2,
  Tag,
  Filter,
  Search,
  Star,
} from 'lucide-react';
import { motion } from 'framer-motion';
import { useListContacts, useCreateContact, useUpdateContactStatus } from '../hooks/useMarketing';
import useMarketingStore from '../store/marketingStore';
import type { CRMContact } from '../api/marketingApi';

const statusLabels: Record<string, { label: string; color: string }> = {
  lead: { label: '线索', color: 'bg-blue-500/20 text-blue-300' },
  qualified: { label: '合格', color: 'bg-yellow-500/20 text-yellow-300' },
  customer: { label: '客户', color: 'bg-green-500/20 text-green-300' },
  churned: { label: '流失', color: 'bg-gray-500/20 text-gray-300' },
};

export function CRMManager() {
  const { isZh } = useLanguage();
  const contacts = useMarketingStore((state) => state.contacts);
  const [searchQuery, setSearchQuery] = useState('');
  const [statusFilter, setStatusFilter] = useState<string>('');
  const [isCreateDialogOpen, setIsCreateDialogOpen] = useState(false);

  const { data: contactsData } = useListContacts({ status: statusFilter });
  const createContact = useCreateContact();
  const updateStatus = useUpdateContactStatus();

  const [newContact, setNewContact] = useState<Partial<CRMContact>>({
    status: 'lead',
    tags: [],
  });

  const handleCreateContact = async () => {
    if (!newContact.email || !newContact.first_name) return;
    await createContact.mutateAsync(newContact);
    setIsCreateDialogOpen(false);
    setNewContact({ status: 'lead', tags: [] });
  };

  const filteredContacts = contacts.filter((contact) => {
    const matchesSearch =
      !searchQuery ||
      contact.email.toLowerCase().includes(searchQuery.toLowerCase()) ||
      contact.first_name.toLowerCase().includes(searchQuery.toLowerCase()) ||
      contact.last_name.toLowerCase().includes(searchQuery.toLowerCase()) ||
      contact.company?.toLowerCase().includes(searchQuery.toLowerCase());

    const matchesStatus = !statusFilter || contact.status === statusFilter;

    return matchesSearch && matchesStatus;
  });

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex items-center justify-between">
        <div>
          <h2 className="text-2xl font-bold text-white">
            {isZh ? '客户管理' : 'CRM Manager'}
          </h2>
          <p className="text-gray-400 mt-1">
            {isZh ? '管理客户线索和销售漏斗' : 'Manage customer leads and sales pipeline'}
          </p>
        </div>
        <Dialog open={isCreateDialogOpen} onOpenChange={setIsCreateDialogOpen}>
          <DialogTrigger asChild>
            <Button className="bg-gradient-to-r from-purple-500 to-pink-500">
              <Plus className="w-4 h-4 mr-2" />
              {isZh ? '添加联系人' : 'Add Contact'}
            </Button>
          </DialogTrigger>
          <DialogContent className="bg-slate-900 border-white/10">
            <DialogHeader>
              <DialogTitle className="text-white">{isZh ? '新建联系人' : 'New Contact'}</DialogTitle>
              <DialogDescription className="text-gray-400">
                {isZh ? '添加新的客户线索' : 'Add a new customer lead'}
              </DialogDescription>
            </DialogHeader>
            <div className="space-y-4 py-4">
              <div className="grid grid-cols-2 gap-4">
                <div className="space-y-2">
                  <Label className="text-gray-300">{isZh ? '名' : 'First Name'}</Label>
                  <Input
                    value={newContact.first_name || ''}
                    onChange={(e) => setNewContact({ ...newContact, first_name: e.target.value })}
                    className="bg-slate-800/50 border-white/10 text-white"
                  />
                </div>
                <div className="space-y-2">
                  <Label className="text-gray-300">{isZh ? '姓' : 'Last Name'}</Label>
                  <Input
                    value={newContact.last_name || ''}
                    onChange={(e) => setNewContact({ ...newContact, last_name: e.target.value })}
                    className="bg-slate-800/50 border-white/10 text-white"
                  />
                </div>
              </div>
              <div className="space-y-2">
                <Label className="text-gray-300">{isZh ? '邮箱' : 'Email'} *</Label>
                <Input
                  type="email"
                  value={newContact.email || ''}
                  onChange={(e) => setNewContact({ ...newContact, email: e.target.value })}
                  className="bg-slate-800/50 border-white/10 text-white"
                />
              </div>
              <div className="space-y-2">
                <Label className="text-gray-300">{isZh ? '电话' : 'Phone'}</Label>
                <Input
                  value={newContact.phone || ''}
                  onChange={(e) => setNewContact({ ...newContact, phone: e.target.value })}
                  className="bg-slate-800/50 border-white/10 text-white"
                />
              </div>
              <div className="space-y-2">
                <Label className="text-gray-300">{isZh ? '公司' : 'Company'}</Label>
                <Input
                  value={newContact.company || ''}
                  onChange={(e) => setNewContact({ ...newContact, company: e.target.value })}
                  className="bg-slate-800/50 border-white/10 text-white"
                />
              </div>
            </div>
            <div className="flex justify-end gap-2">
              <Button variant="outline" onClick={() => setIsCreateDialogOpen(false)}>
                {isZh ? '取消' : 'Cancel'}
              </Button>
              <Button
                onClick={handleCreateContact}
                disabled={createContact.isPending}
                className="bg-gradient-to-r from-purple-500 to-pink-500"
              >
                {createContact.isPending ? 'Creating...' : isZh ? '创建' : 'Create'}
              </Button>
            </div>
          </DialogContent>
        </Dialog>
      </div>


      {/* Filters */}
      <div className="flex gap-4">
        <div className="flex-1 relative">
          <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-gray-400" />
          <Input
            placeholder={isZh ? '搜索联系人...' : 'Search contacts...'}
            value={searchQuery}
            onChange={(e) => setSearchQuery(e.target.value)}
            className="pl-10 bg-slate-800/50 border-white/10 text-white"
          />
        </div>
        <select
          value={statusFilter}
          onChange={(e) => setStatusFilter(e.target.value)}
          className="px-3 py-2 rounded-md bg-slate-800/50 border border-white/10 text-white"
        >
          <option value="">{isZh ? '全部状态' : 'All Statuses'}</option>
          <option value="lead">{isZh ? '线索' : 'Lead'}</option>
          <option value="qualified">{isZh ? '合格' : 'Qualified'}</option>
          <option value="customer">{isZh ? '客户' : 'Customer'}</option>
          <option value="churned">{isZh ? '流失' : 'Churned'}</option>
        </select>
      </div>

      {/* Contacts Table */}
      <Card className="bg-slate-900/50 border-white/10">
        <CardContent className="p-0">
          <Table>
            <TableHeader>
              <TableRow className="border-white/10 hover:bg-transparent">
                <TableHead className="text-gray-400">{isZh ? '联系人' : 'Contact'}</TableHead>
                <TableHead className="text-gray-400">{isZh ? '公司' : 'Company'}</TableHead>
                <TableHead className="text-gray-400">{isZh ? '状态' : 'Status'}</TableHead>
                <TableHead className="text-gray-400">{isZh ? '评分' : 'Score'}</TableHead>
                <TableHead className="text-gray-400">{isZh ? '标签' : 'Tags'}</TableHead>
                <TableHead className="text-gray-400 text-right">{isZh ? '操作' : 'Actions'}</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {filteredContacts.map((contact, index) => (
                <motion.tr
                  key={contact.id}
                  initial={{ opacity: 0, y: 20 }}
                  animate={{ opacity: 1, y: 0 }}
                  transition={{ delay: index * 0.05 }}
                  className="border-white/10 hover:bg-slate-800/50"
                >
                  <TableCell>
                    <div className="flex items-center gap-3">
                      <div className="w-10 h-10 rounded-full bg-gradient-to-br from-purple-500 to-pink-500 flex items-center justify-center">
                        <span className="text-white font-medium">
                          {contact.first_name[0]}{contact.last_name[0]}
                        </span>
                      </div>
                      <div>
                        <p className="text-white font-medium">
                          {contact.first_name} {contact.last_name}
                        </p>
                        <p className="text-sm text-gray-400">{contact.email}</p>
                      </div>
                    </div>
                  </TableCell>
                  <TableCell>
                    <div className="flex items-center gap-2 text-gray-300">
                      {contact.company && <Building2 className="w-4 h-4 text-gray-400" />}
                      {contact.company || '-'}
                    </div>
                  </TableCell>
                  <TableCell>
                    <Badge className={statusLabels[contact.status]?.color || ''}>
                      {statusLabels[contact.status]?.label || contact.status}
                    </Badge>
                  </TableCell>
                  <TableCell>
                    <div className="flex items-center gap-1">
                      <Star className="w-4 h-4 text-yellow-400" />
                      <span className="text-white">{contact.score}</span>
                    </div>
                  </TableCell>
                  <TableCell>
                    <div className="flex flex-wrap gap-1">
                      {contact.tags?.slice(0, 3).map((tag) => (
                        <Badge
                          key={tag}
                          variant="secondary"
                          className="bg-purple-500/20 text-purple-300 text-xs"
                        >
                          {tag}
                        </Badge>
                      ))}
                      {contact.tags?.length > 3 && (
                        <Badge variant="secondary" className="text-xs">
                          +{contact.tags.length - 3}
                        </Badge>
                      )}
                    </div>
                  </TableCell>
                  <TableCell className="text-right">
                    <DropdownMenu>
                      <DropdownMenuTrigger asChild>
                        <Button variant="ghost" size="icon" className="text-gray-400">
                          <MoreHorizontal className="w-4 h-4" />
                        </Button>
                      </DropdownMenuTrigger>
                      <DropdownMenuContent className="bg-slate-800 border-white/10">
                        <DropdownMenuItem
                          onClick={() => updateStatus.mutate({ id: contact.id, status: 'qualified' })}
                          className="text-gray-300 hover:text-white"
                        >
                          {isZh ? '标记为合格' : 'Mark as Qualified'}
                        </DropdownMenuItem>
                        <DropdownMenuItem
                          onClick={() => updateStatus.mutate({ id: contact.id, status: 'customer' })}
                          className="text-gray-300 hover:text-white"
                        >
                          {isZh ? '标记为客户' : 'Mark as Customer'}
                        </DropdownMenuItem>
                        <DropdownMenuItem
                          onClick={() => updateStatus.mutate({ id: contact.id, status: 'churned' })}
                          className="text-gray-300 hover:text-white"
                        >
                          {isZh ? '标记为流失' : 'Mark as Churned'}
                        </DropdownMenuItem>
                      </DropdownMenuContent>
                    </DropdownMenu>
                  </TableCell>
                </motion.tr>
              ))}
            </TableBody>
          </Table>
        </CardContent>
      </Card>
    </div>
  );
}
