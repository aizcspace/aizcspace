import { useForm, type UseFormReturn, type FieldValues, type UseFormProps } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { z } from 'zod';
import { useCallback } from 'react';
import { toast } from 'sonner';

/**
 * 通用表单 Hook
 * 集成 React Hook Form + Zod + Toast 提示
 */

export interface UseValidatedFormOptions<T extends FieldValues> extends UseFormProps<T> {
  schema: z.ZodSchema<T>;
  onSuccess?: (data: T) => void | Promise<void>;
  onError?: (error: unknown) => void;
  successMessage?: string;
  errorMessage?: string;
}

export function useValidatedForm<T extends FieldValues>({
  schema,
  onSuccess,
  onError,
  successMessage = '操作成功',
  errorMessage = '操作失败',
  ...formOptions
}: UseValidatedFormOptions<T>): UseFormReturn<T> & {
  handleSubmitWithToast: (onSubmit: (data: T) => Promise<void>) => (e?: React.BaseSyntheticEvent) => Promise<void>;
} {
  const form = useForm<T>({
    resolver: zodResolver(schema),
    mode: 'onBlur', // 失焦时验证
    ...formOptions,
  });

  /**
   * 带 Toast 提示的提交处理器
   */
  const handleSubmitWithToast = useCallback(
    (onSubmit: (data: T) => Promise<void>) => {
      return form.handleSubmit(async (data) => {
        try {
          await onSubmit(data);
          if (onSuccess) {
            await onSuccess(data);
          }
          toast.success(successMessage);
        } catch (error) {
          console.error('Form submission error:', error);
          if (onError) {
            onError(error);
          }
          const message = error instanceof Error ? error.message : errorMessage;
          toast.error(message);
        }
      });
    },
    [form, onSuccess, onError, successMessage, errorMessage]
  );

  return {
    ...form,
    handleSubmitWithToast,
  };
}

/**
 * 表单字段错误显示组件辅助函数
 */
export function getFieldError(form: UseFormReturn<any>, fieldName: string): string | undefined {
  const error = form.formState.errors[fieldName];
  return error?.message as string | undefined;
}

/**
 * 检查表单字段是否有错误
 */
export function hasFieldError(form: UseFormReturn<any>, fieldName: string): boolean {
  return !!form.formState.errors[fieldName];
}

/**
 * 检查表单是否正在提交
 */
export function isFormSubmitting(form: UseFormReturn<any>): boolean {
  return form.formState.isSubmitting;
}

/**
 * 检查表单是否有效
 */
export function isFormValid(form: UseFormReturn<any>): boolean {
  return form.formState.isValid;
}

/**
 * 重置表单到初始状态
 */
export function resetFormWithDefaults<T extends FieldValues>(
  form: UseFormReturn<T>,
  defaults?: Partial<T>
) {
  form.reset(defaults as T);
}
