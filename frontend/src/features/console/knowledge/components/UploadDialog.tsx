import { useState } from 'react';
import { Dialog, DialogContent, DialogHeader, DialogTitle } from '../../../../components/ui/dialog';
import { Button } from '../../../../components/ui/button';
import { Input } from '../../../../components/ui/input';
import { useLanguage } from '../../../../context/LanguageContext';
import { uploadDocument } from '../../../../services/knowledge';
import { toast } from 'sonner';
import { Upload, X } from 'lucide-react';

interface UploadDialogProps {
  open: boolean;
  onClose: () => void;
  collectionId: string;
  collectionName: string;
  projectId: string;
}

export default function UploadDialog({ open, onClose, collectionId, collectionName, projectId }: UploadDialogProps) {
  const [files, setFiles] = useState<File[]>([]);
  const [namespace, setNamespace] = useState('');
  const [uploading, setUploading] = useState(false);
  const { isZh } = useLanguage();

  const handleUpload = async () => {
    if (files.length === 0) {
      toast.error(isZh ? '请选择文件' : 'Please select files');
      return;
    }

    setUploading(true);
    try {
      for (const file of files) {
        await uploadDocument(
          file,
          namespace.trim() ? { namespace: namespace.trim() } : undefined,
          { project_id: projectId, collection_id: collectionId }
        );
      }
      toast.success(isZh ? '上传成功' : 'Upload successful');
      setFiles([]);
      setNamespace('');
      onClose();
    } catch (error) {
      toast.error(isZh ? '上传失败' : 'Upload failed');
    } finally {
      setUploading(false);
    }
  };

  return (
    <Dialog open={open} onOpenChange={onClose}>
      <DialogContent className="max-w-2xl">
        <DialogHeader>
          <DialogTitle>{isZh ? '上传文档' : 'Upload Documents'} - {collectionName}</DialogTitle>
        </DialogHeader>

        <div className="space-y-4">
          <div>
            <label className="text-sm font-medium">{isZh ? 'Namespace（可选）' : 'Namespace (Optional)'}</label>
            <Input
              placeholder={isZh ? '输入 namespace' : 'Enter namespace'}
              value={namespace}
              onChange={(e) => setNamespace(e.target.value)}
              className="mt-1"
            />
          </div>

          <div>
            <label className="text-sm font-medium">{isZh ? '选择文件' : 'Select Files'}</label>
            <div
              className="mt-2 border-2 border-dashed rounded-lg p-8 text-center cursor-pointer hover:border-blue-400 transition-colors"
              onClick={() => {
                const input = document.createElement('input');
                input.type = 'file';
                input.multiple = true;
                input.onchange = (e: any) => setFiles(Array.from(e.target.files || []));
                input.click();
              }}
            >
              <Upload className="w-12 h-12 mx-auto text-gray-400 mb-2" />
              <p className="text-sm text-gray-600">
                {isZh ? '点击选择文件或拖拽到此处' : 'Click to select files or drag here'}
              </p>
            </div>
          </div>

          {files.length > 0 && (
            <div className="space-y-2">
              <label className="text-sm font-medium">{isZh ? `已选择 ${files.length} 个文件` : `${files.length} files selected`}</label>
              <div className="max-h-40 overflow-y-auto space-y-1">
                {files.map((file, i) => (
                  <div key={i} className="flex items-center justify-between bg-gray-50 p-2 rounded">
                    <span className="text-sm truncate">{file.name}</span>
                    <Button
                      size="sm"
                      variant="ghost"
                      onClick={() => setFiles(files.filter((_, idx) => idx !== i))}
                    >
                      <X className="w-4 h-4" />
                    </Button>
                  </div>
                ))}
              </div>
            </div>
          )}

          <div className="flex justify-end gap-2">
            <Button variant="outline" onClick={onClose} disabled={uploading}>
              {isZh ? '取消' : 'Cancel'}
            </Button>
            <Button onClick={handleUpload} disabled={uploading || files.length === 0}>
              {uploading ? (isZh ? '上传中...' : 'Uploading...') : (isZh ? '上传' : 'Upload')}
            </Button>
          </div>
        </div>
      </DialogContent>
    </Dialog>
  );
}
