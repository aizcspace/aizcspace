import { useState, useCallback } from 'react';
import { motion } from 'framer-motion';
import {
  Upload,
  FileText,
  X,
  Check,
  AlertCircle,
  File,
  Image,
  FileSpreadsheet,
  FileCode,
  Loader2,
  Cloud,
  Link,
  Database,
} from 'lucide-react';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Badge } from '@/components/ui/badge';
import { Progress } from '@/components/ui/progress';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { useLanguage } from '@/context/LanguageContext';
import { cn } from '@/lib/utils';

// Animation component
const FadeIn = ({ children, delay = 0 }: { children: React.ReactNode; delay?: number }) => (
  <motion.div
    initial={{ opacity: 0, y: 20 }}
    animate={{ opacity: 1, y: 0 }}
    transition={{ duration: 0.5, delay, ease: [0.25, 0.4, 0.25, 1] }}
  >
    {children}
  </motion.div>
);

// GlassCard component
const GlassCard = ({ children, className = '', hover = true, onDragOver, onDragLeave, onDrop, onClick }: { children: React.ReactNode; className?: string; hover?: boolean; onDragOver?: (e: React.DragEvent) => void; onDragLeave?: (e: React.DragEvent) => void; onDrop?: (e: React.DragEvent) => void; onClick?: () => void }) => (
  <div
    className={cn(
      'relative overflow-hidden rounded-2xl border border-white/10 bg-slate-900/50 backdrop-blur-xl',
      hover && 'group hover:border-white/20 transition-all duration-500',
      className
    )}
    onDragOver={onDragOver}
    onDragLeave={onDragLeave}
    onDrop={onDrop}
    onClick={onClick}
  >
    <div className="absolute inset-0 bg-gradient-to-br from-blue-500/5 via-purple-500/5 to-pink-500/5 opacity-0 group-hover:opacity-100 transition-opacity duration-500" />
    <div className="relative z-10">{children}</div>
  </div>
);

interface UploadFile {
  id: string;
  name: string;
  size: number;
  type: string;
  progress: number;
  status: 'uploading' | 'completed' | 'error';
}

interface DocumentUploadProps {
  onUpload?: (files: File[]) => void;
}

export function DocumentUpload({ onUpload }: DocumentUploadProps) {
  const { isZh } = useLanguage();
  const [files, setFiles] = useState<UploadFile[]>([]);
  const [isDragging, setIsDragging] = useState(false);
  const [urlInput, setUrlInput] = useState('');

  const getFileIcon = (type: string) => {
    if (type.startsWith('image/')) return Image;
    if (type.includes('spreadsheet') || type.includes('excel')) return FileSpreadsheet;
    if (type.includes('code') || type.includes('json') || type.includes('xml')) return FileCode;
    return FileText;
  };

  const formatFileSize = (bytes: number) => {
    if (bytes === 0) return '0 Bytes';
    const k = 1024;
    const sizes = ['Bytes', 'KB', 'MB', 'GB'];
    const i = Math.floor(Math.log(bytes) / Math.log(k));
    return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i];
  };

  const handleDragOver = useCallback((e: React.DragEvent) => {
    e.preventDefault();
    setIsDragging(true);
  }, []);

  const handleDragLeave = useCallback((e: React.DragEvent) => {
    e.preventDefault();
    setIsDragging(false);
  }, []);

  const handleDrop = useCallback((e: React.DragEvent) => {
    e.preventDefault();
    setIsDragging(false);
    const droppedFiles = Array.from(e.dataTransfer.files);
    handleFiles(droppedFiles);
  }, []);

  const handleFileInput = useCallback((e: React.ChangeEvent<HTMLInputElement>) => {
    const selectedFiles = Array.from(e.target.files || []);
    handleFiles(selectedFiles);
  }, []);

  const handleFiles = (newFiles: File[]) => {
    const uploadFiles: UploadFile[] = newFiles.map((file) => ({
      id: Math.random().toString(36).substr(2, 9),
      name: file.name,
      size: file.size,
      type: file.type,
      progress: 0,
      status: 'uploading',
    }));

    setFiles((prev) => [...prev, ...uploadFiles]);

    // Simulate upload progress
    uploadFiles.forEach((file) => {
      const interval = setInterval(() => {
        setFiles((prev) =>
          prev.map((f) => {
            if (f.id === file.id) {
              const newProgress = f.progress + Math.random() * 30;
              if (newProgress >= 100) {
                clearInterval(interval);
                return { ...f, progress: 100, status: 'completed' };
              }
              return { ...f, progress: newProgress };
            }
            return f;
          })
        );
      }, 500);
    });
  };

  const removeFile = (id: string) => {
    setFiles((prev) => prev.filter((f) => f.id !== id));
  };

  const supportedFormats = [
    { ext: 'PDF', desc: 'Portable Document Format' },
    { ext: 'DOCX', desc: 'Word Document' },
    { ext: 'TXT', desc: 'Plain Text' },
    { ext: 'MD', desc: 'Markdown' },
    { ext: 'JSON', desc: 'JSON Data' },
    { ext: 'CSV', desc: 'Comma Separated Values' },
  ];

  return (
    <div className="space-y-6">
      {/* Header */}
      <FadeIn>
        <div>
          <h1 className="text-2xl font-bold text-white">
            {isZh ? '文档上传' : 'Document Upload'}
          </h1>
          <p className="text-slate-400 mt-1">
            {isZh ? '上传文档到您的知识库' : 'Upload documents to your knowledge base'}
          </p>
        </div>
      </FadeIn>

      {/* Upload Methods */}
      <FadeIn delay={0.1}>
        <Tabs defaultValue="file" className="w-full">
          <TabsList className="grid w-full grid-cols-3 bg-slate-800/50">
            <TabsTrigger value="file" className="data-[state=active]:bg-gradient-to-r data-[state=active]:from-blue-500 data-[state=active]:to-purple-500">
              <Upload className="w-4 h-4 mr-2" />
              {isZh ? '文件上传' : 'File Upload'}
            </TabsTrigger>
            <TabsTrigger value="url" className="data-[state=active]:bg-gradient-to-r data-[state=active]:from-blue-500 data-[state=active]:to-purple-500">
              <Link className="w-4 h-4 mr-2" />
              {isZh ? 'URL 导入' : 'URL Import'}
            </TabsTrigger>
            <TabsTrigger value="cloud" className="data-[state=active]:bg-gradient-to-r data-[state=active]:from-blue-500 data-[state=active]:to-purple-500">
              <Cloud className="w-4 h-4 mr-2" />
              {isZh ? '云存储' : 'Cloud Storage'}
            </TabsTrigger>
          </TabsList>

          {/* File Upload Tab */}
          <TabsContent value="file" className="mt-6">
            <GlassCard
              className={cn(
                'p-8 border-2 border-dashed transition-colors',
                isDragging
                  ? 'border-blue-500 bg-blue-500/5'
                  : 'border-slate-700'
              )}
              hover={false}
              onDragOver={handleDragOver}
              onDragLeave={handleDragLeave}
              onDrop={handleDrop}
            >
              <div className="text-center">
                <div className="w-16 h-16 mx-auto rounded-full bg-gradient-to-br from-blue-500 to-purple-500 flex items-center justify-center mb-4">
                  <Upload className="w-8 h-8 text-white" />
                </div>
                <h3 className="text-white font-semibold text-lg">
                  {isZh ? '拖拽文件到这里' : 'Drag files here'}
                </h3>
                <p className="text-slate-400 mt-2">
                  {isZh ? '或者点击选择文件' : 'or click to select files'}
                </p>
                <input
                  type="file"
                  multiple
                  className="hidden"
                  id="file-upload"
                  onChange={handleFileInput}
                  accept=".pdf,.docx,.txt,.md,.json,.csv"
                />
                <Button
                  variant="outline"
                  className="mt-4 border-slate-700 text-slate-300"
                  onClick={() => document.getElementById('file-upload')?.click()}
                >
                  {isZh ? '选择文件' : 'Select Files'}
                </Button>
              </div>
            </GlassCard>

            {/* Supported Formats */}
            <div className="mt-6">
              <h4 className="text-slate-400 text-sm mb-3">
                {isZh ? '支持的格式' : 'Supported Formats'}
              </h4>
              <div className="flex flex-wrap gap-2">
                {supportedFormats.map((format) => (
                  <Badge
                    key={format.ext}
                    variant="secondary"
                    className="bg-slate-800 text-slate-300 border-slate-700"
                  >
                    {format.ext}
                  </Badge>
                ))}
              </div>
            </div>
          </TabsContent>

          {/* URL Import Tab */}
          <TabsContent value="url" className="mt-6">
            <GlassCard className="p-6">
              <div className="space-y-4">
                <div>
                  <Label className="text-slate-300">{isZh ? '网页 URL' : 'Web URL'}</Label>
                  <div className="flex gap-2 mt-2">
                    <Input
                      placeholder="https://example.com/document"
                      value={urlInput}
                      onChange={(e) => setUrlInput(e.target.value)}
                      className="bg-slate-800/50 border-slate-700 text-white"
                    />
                    <Button className="bg-gradient-to-r from-blue-500 to-purple-500">
                      {isZh ? '导入' : 'Import'}
                    </Button>
                  </div>
                </div>
                <div className="p-4 bg-amber-500/10 rounded-lg border border-amber-500/20">
                  <div className="flex items-start gap-3">
                    <AlertCircle className="w-5 h-5 text-amber-400 mt-0.5" />
                    <div>
                      <p className="text-amber-400 font-medium">
                        {isZh ? '注意' : 'Note'}
                      </p>
                      <p className="text-amber-300/80 text-sm mt-1">
                        {isZh
                          ? '确保您有权导入该网页内容。某些网站可能限制爬取。'
                          : 'Make sure you have permission to import this web content. Some websites may restrict crawling.'}
                      </p>
                    </div>
                  </div>
                </div>
              </div>
            </GlassCard>
          </TabsContent>

          {/* Cloud Storage Tab */}
          <TabsContent value="cloud" className="mt-6">
            <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
              {[
                { name: 'Google Drive', icon: Cloud, color: 'from-blue-500 to-cyan-500' },
                { name: 'Dropbox', icon: Cloud, color: 'from-purple-500 to-pink-500' },
                { name: 'OneDrive', icon: Cloud, color: 'from-blue-600 to-blue-400' },
              ].map((service) => (
                <GlassCard key={service.name} className="p-6 cursor-pointer">
                  <div className="flex flex-col items-center text-center">
                    <div className={cn(
                      'w-12 h-12 rounded-xl bg-gradient-to-br flex items-center justify-center mb-3',
                      service.color
                    )}>
                      <service.icon className="w-6 h-6 text-white" />
                    </div>
                    <h4 className="text-white font-medium">{service.name}</h4>
                    <p className="text-slate-400 text-sm mt-1">
                      {isZh ? '点击连接' : 'Click to connect'}
                    </p>
                  </div>
                </GlassCard>
              ))}
            </div>
          </TabsContent>
        </Tabs>
      </FadeIn>

      {/* Upload Progress */}
      {files.length > 0 && (
        <FadeIn delay={0.2}>
          <h3 className="text-lg font-semibold text-white mb-4">
            {isZh ? '上传进度' : 'Upload Progress'}
          </h3>
          <div className="space-y-3">
            {files.map((file) => {
              const Icon = getFileIcon(file.type);
              return (
                <GlassCard key={file.id} className="p-4" hover={false}>
                  <div className="flex items-center gap-4">
                    <div className="w-10 h-10 rounded-lg bg-gradient-to-br from-blue-500 to-purple-500 flex items-center justify-center">
                      <Icon className="w-5 h-5 text-white" />
                    </div>
                    <div className="flex-1 min-w-0">
                      <div className="flex items-center justify-between">
                        <p className="text-white font-medium truncate">{file.name}</p>
                        <button
                          onClick={() => removeFile(file.id)}
                          className="text-slate-400 hover:text-red-400"
                        >
                          <X className="w-4 h-4" />
                        </button>
                      </div>
                      <p className="text-slate-400 text-sm">{formatFileSize(file.size)}</p>
                      <div className="flex items-center gap-2 mt-2">
                        <Progress value={file.progress} className="flex-1 h-2 bg-slate-700" />
                        <span className="text-slate-400 text-sm w-12 text-right">
                          {file.progress.toFixed(0)}%
                        </span>
                        {file.status === 'completed' && (
                          <Check className="w-4 h-4 text-emerald-400" />
                        )}
                      </div>
                    </div>
                  </div>
                </GlassCard>
              );
            })}
          </div>
        </FadeIn>
      )}
    </div>
  );
}

export default DocumentUpload;
