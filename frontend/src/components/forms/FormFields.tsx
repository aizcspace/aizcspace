import React from 'react';
import { type UseFormReturn, type FieldValues, type Path } from 'react-hook-form';
import { Input } from '@/components/ui/input';
import { Textarea } from '@/components/ui/textarea';
import { Label } from '@/components/ui/label';
import { getFieldError, hasFieldError } from '@/hooks/useValidatedForm';
import { cn } from '@/lib/utils';

/**
 * 通用表单字段组件
 * 自动集成错误显示和验证状态
 */

interface FormFieldProps<T extends FieldValues> {
  form: UseFormReturn<T>;
  name: Path<T>;
  label?: string;
  placeholder?: string;
  description?: string;
  required?: boolean;
  className?: string;
}

interface FormInputProps<T extends FieldValues> extends FormFieldProps<T> {
  type?: 'text' | 'email' | 'password' | 'number' | 'url';
  autoComplete?: string;
}

interface FormTextareaProps<T extends FieldValues> extends FormFieldProps<T> {
  rows?: number;
}

interface FormSelectProps<T extends FieldValues> extends FormFieldProps<T> {
  options: { value: string; label: string }[];
  emptyText?: string;
}

/**
 * 输入框字段
 */
export function FormInput<T extends FieldValues>({
  form,
  name,
  label,
  placeholder,
  description,
  required,
  type = 'text',
  autoComplete,
  className,
}: FormInputProps<T>) {
  const error = getFieldError(form, name as string);
  const hasError = hasFieldError(form, name as string);

  return (
    <div className={cn('space-y-2', className)}>
      {label && (
        <Label htmlFor={name as string}>
          {label}
          {required && <span className="text-red-500 ml-1">*</span>}
        </Label>
      )}
      <Input
        id={name as string}
        type={type}
        placeholder={placeholder}
        autoComplete={autoComplete}
        {...form.register(name)}
        className={cn(hasError && 'border-red-500 focus-visible:ring-red-500')}
        aria-invalid={hasError}
        aria-describedby={error ? `${name}-error` : undefined}
      />
      {description && !error && (
        <p className="text-sm text-muted-foreground">{description}</p>
      )}
      {error && (
        <p id={`${name}-error`} className="text-sm text-red-500">
          {error}
        </p>
      )}
    </div>
  );
}

/**
 * 文本域字段
 */
export function FormTextarea<T extends FieldValues>({
  form,
  name,
  label,
  placeholder,
  description,
  required,
  rows = 4,
  className,
}: FormTextareaProps<T>) {
  const error = getFieldError(form, name as string);
  const hasError = hasFieldError(form, name as string);

  return (
    <div className={cn('space-y-2', className)}>
      {label && (
        <Label htmlFor={name as string}>
          {label}
          {required && <span className="text-red-500 ml-1">*</span>}
        </Label>
      )}
      <Textarea
        id={name as string}
        placeholder={placeholder}
        rows={rows}
        {...form.register(name)}
        className={cn(hasError && 'border-red-500 focus-visible:ring-red-500')}
        aria-invalid={hasError}
        aria-describedby={error ? `${name}-error` : undefined}
      />
      {description && !error && (
        <p className="text-sm text-muted-foreground">{description}</p>
      )}
      {error && (
        <p id={`${name}-error`} className="text-sm text-red-500">
          {error}
        </p>
      )}
    </div>
  );
}

/**
 * 选择框字段
 */
export function FormSelect<T extends FieldValues>({
  form,
  name,
  label,
  placeholder,
  description,
  required,
  options,
  emptyText = '请选择',
  className,
}: FormSelectProps<T>) {
  const error = getFieldError(form, name as string);
  const hasError = hasFieldError(form, name as string);

  return (
    <div className={cn('space-y-2', className)}>
      {label && (
        <Label htmlFor={name as string}>
          {label}
          {required && <span className="text-red-500 ml-1">*</span>}
        </Label>
      )}
      <select
        id={name as string}
        {...form.register(name)}
        className={cn(
          'flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-50',
          hasError && 'border-red-500 focus-visible:ring-red-500'
        )}
        aria-invalid={hasError}
        aria-describedby={error ? `${name}-error` : undefined}
      >
        {placeholder && (
          <option value="" disabled>
            {placeholder || emptyText}
          </option>
        )}
        {options.map((option) => (
          <option key={option.value} value={option.value}>
            {option.label}
          </option>
        ))}
      </select>
      {description && !error && (
        <p className="text-sm text-muted-foreground">{description}</p>
      )}
      {error && (
        <p id={`${name}-error`} className="text-sm text-red-500">
          {error}
        </p>
      )}
    </div>
  );
}

/**
 * 文件上传字段
 */
interface FormFileProps<T extends FieldValues> extends FormFieldProps<T> {
  accept?: string;
  onChange?: (file: File | null) => void;
}

export function FormFile<T extends FieldValues>({
  form,
  name,
  label,
  description,
  required,
  accept,
  onChange,
  className,
}: FormFileProps<T>) {
  const error = getFieldError(form, name as string);
  const hasError = hasFieldError(form, name as string);

  const handleFileChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0] || null;
    form.setValue(name, file as any);
    if (onChange) {
      onChange(file);
    }
  };

  return (
    <div className={cn('space-y-2', className)}>
      {label && (
        <Label htmlFor={name as string}>
          {label}
          {required && <span className="text-red-500 ml-1">*</span>}
        </Label>
      )}
      <Input
        id={name as string}
        type="file"
        accept={accept}
        onChange={handleFileChange}
        className={cn(hasError && 'border-red-500')}
        aria-invalid={hasError}
        aria-describedby={error ? `${name}-error` : undefined}
      />
      {description && !error && (
        <p className="text-sm text-muted-foreground">{description}</p>
      )}
      {error && (
        <p id={`${name}-error`} className="text-sm text-red-500">
          {error}
        </p>
      )}
    </div>
  );
}

/**
 * 表单提交按钮
 */
interface FormSubmitButtonProps {
  form: UseFormReturn<any>;
  children: React.ReactNode;
  loadingText?: string;
  className?: string;
  variant?: 'default' | 'destructive' | 'outline' | 'secondary' | 'ghost' | 'link';
}

export function FormSubmitButton({
  form,
  children,
  loadingText = '提交中...',
  className,
}: FormSubmitButtonProps) {
  const isSubmitting = form.formState.isSubmitting;

  return (
    <button
      type="submit"
      disabled={isSubmitting}
      className={cn(
        'inline-flex items-center justify-center rounded-md text-sm font-medium ring-offset-background transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 disabled:pointer-events-none disabled:opacity-50',
        'bg-primary text-primary-foreground hover:bg-primary/90 h-10 px-4 py-2',
        className
      )}
    >
      {isSubmitting ? (
        <>
          <svg
            className="animate-spin -ml-1 mr-2 h-4 w-4"
            xmlns="http://www.w3.org/2000/svg"
            fill="none"
            viewBox="0 0 24 24"
          >
            <circle
              className="opacity-25"
              cx="12"
              cy="12"
              r="10"
              stroke="currentColor"
              strokeWidth="4"
            />
            <path
              className="opacity-75"
              fill="currentColor"
              d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"
            />
          </svg>
          {loadingText}
        </>
      ) : (
        children
      )}
    </button>
  );
}
