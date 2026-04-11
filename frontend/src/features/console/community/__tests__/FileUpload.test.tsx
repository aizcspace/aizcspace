/**
 * FileUpload 组件单元测试
 */

import { describe, it, expect, vi } from 'vitest';
import { render, screen, fireEvent } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { FileUpload, type UploadFile } from '../components/file-upload/FileUpload';

describe('FileUpload', () => {
  const mockOnFilesSelected = vi.fn();
  const mockOnFileRemove = vi.fn();

  const mockFiles: UploadFile[] = [
    {
      id: 'file1',
      file: new File(['content'], 'test.txt', { type: 'text/plain' }),
      name: 'test.txt',
      size: 100,
      type: 'text/plain',
      progress: 0,
      status: 'pending',
    },
    {
      id: 'file2',
      file: new File(['image content'], 'test.png', { type: 'image/png' }),
      name: 'test.png',
      size: 1024 * 1024, // 1MB
      type: 'image/png',
      progress: 50,
      status: 'uploading',
    },
  ];

  it('renders drop zone when no files', () => {
    render(
      <FileUpload
        files={[]}
        onFilesSelected={mockOnFilesSelected}
        onFileRemove={mockOnFileRemove}
      />
    );

    expect(screen.getByText('拖拽文件到此处，或')).toBeInTheDocument();
    expect(screen.getByText('点击选择')).toBeInTheDocument();
  });

  it('renders file list when files exist', () => {
    render(
      <FileUpload
        files={mockFiles}
        onFilesSelected={mockOnFilesSelected}
        onFileRemove={mockOnFileRemove}
      />
    );

    expect(screen.getByText('test.txt')).toBeInTheDocument();
    expect(screen.getByText('test.png')).toBeInTheDocument();
  });

  it('displays correct file size', () => {
    render(
      <FileUpload
        files={mockFiles}
        onFilesSelected={mockOnFilesSelected}
        onFileRemove={mockOnFileRemove}
      />
    );

    expect(screen.getByText('100 B')).toBeInTheDocument();
    expect(screen.getByText('1 MB')).toBeInTheDocument();
  });

  it('shows progress bar for uploading files', () => {
    render(
      <FileUpload
        files={mockFiles}
        onFilesSelected={mockOnFilesSelected}
        onFileRemove={mockOnFileRemove}
      />
    );

    expect(screen.getByText('50%')).toBeInTheDocument();
  });

  it('calls onFileRemove when remove button is clicked', async () => {
    render(
      <FileUpload
        files={mockFiles}
        onFilesSelected={mockOnFilesSelected}
        onFileRemove={mockOnFileRemove}
      />
    );

    const removeButtons = screen.getAllByRole('button', { name: '' });
    await userEvent.click(removeButtons[0]);

    expect(mockOnFileRemove).toHaveBeenCalledWith('file1');
  });

  it('hides drop zone when max files reached', () => {
    render(
      <FileUpload
        files={mockFiles}
        onFilesSelected={mockOnFilesSelected}
        onFileRemove={mockOnFileRemove}
        maxFiles={2}
      />
    );

    expect(screen.queryByText('拖拽文件到此处，或')).not.toBeInTheDocument();
    expect(screen.getByText('已达到最大文件数量限制 (2)')).toBeInTheDocument();
  });

  it('disables interaction when disabled prop is true', () => {
    render(
      <FileUpload
        files={[]}
        onFilesSelected={mockOnFilesSelected}
        onFileRemove={mockOnFileRemove}
        disabled
      />
    );

    const dropZone = screen.getByText('拖拽文件到此处，或').closest('div');
    expect(dropZone).toHaveClass('opacity-50', 'cursor-not-allowed');
  });

  it('shows error state for files with errors', () => {
    const filesWithError: UploadFile[] = [
      {
        ...mockFiles[0],
        status: 'error',
        error: '文件大小超过限制',
      },
    ];

    render(
      <FileUpload
        files={filesWithError}
        onFilesSelected={mockOnFilesSelected}
        onFileRemove={mockOnFileRemove}
      />
    );

    expect(screen.getByText('文件大小超过限制')).toBeInTheDocument();
  });
});
