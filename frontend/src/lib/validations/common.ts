import { z } from 'zod';

/**
 * 通用验证规则库
 * 统一的 Zod Schema 定义
 */

// ============ 基础字段验证 ============

// 用户名验证
export const usernameSchema = z
  .string()
  .min(3, '用户名至少需要3个字符')
  .max(20, '用户名不能超过20个字符')
  .regex(/^[a-zA-Z0-9_-]+$/, '用户名只能包含字母、数字、下划线和连字符');

// 邮箱验证
export const emailSchema = z
  .string()
  .email('请输入有效的邮箱地址')
  .min(1, '邮箱不能为空');

// 密码验证
export const passwordSchema = z
  .string()
  .min(8, '密码至少需要8个字符')
  .max(64, '密码不能超过64个字符')
  .regex(/[A-Z]/, '密码必须包含至少一个大写字母')
  .regex(/[a-z]/, '密码必须包含至少一个小写字母')
  .regex(/[0-9]/, '密码必须包含至少一个数字')
  .regex(/[^A-Za-z0-9]/, '密码必须包含至少一个特殊字符');

// 简单密码（用于某些场景）
export const simplePasswordSchema = z
  .string()
  .min(6, '密码至少需要6个字符')
  .max(64, '密码不能超过64个字符');

// URL 验证
export const urlSchema = z
  .string()
  .url('请输入有效的URL地址')
  .min(1, 'URL不能为空');

// 钱包地址验证（以太坊）
export const ethereumAddressSchema = z
  .string()
  .regex(/^0x[a-fA-F0-9]{40}$/, '请输入有效的以太坊地址');

// 仓库名验证（GitHub/GitLab）
export const repoNameSchema = z
  .string()
  .min(1, '仓库名不能为空')
  .max(100, '仓库名不能超过100个字符')
  .regex(/^[a-zA-Z0-9-_]+$/, '仓库名只能包含字母、数字、连字符和下划线');

// ============ 数值验证 ============

// 正数验证
export const positiveNumberSchema = z
  .number()
  .positive('必须是正数');

// 非负数验证
export const nonNegativeNumberSchema = z
  .number()
  .nonnegative('不能是负数');

// 金额验证（最多2位小数）
export const amountSchema = z
  .number()
  .positive('金额必须大于0')
  .refine((val) => {
    const str = val.toString();
    const parts = str.split('.');
    return !parts[1] || parts[1].length <= 2;
  }, '金额最多保留2位小数');

// 百分比验证（0-100）
export const percentageSchema = z
  .number()
  .min(0, '百分比不能小于0')
  .max(100, '百分比不能大于100');

// ============ 日期时间验证 ============

// 未来日期验证
export const futureDateSchema = z
  .string()
  .refine((val) => new Date(val) > new Date(), '日期必须是未来时间');

// 日期范围验证
export const createDateRangeSchema = (fieldName = '时间') => z.object({
  startDate: z.string().min(1, `${fieldName}开始时间不能为空`),
  endDate: z.string().min(1, `${fieldName}结束时间不能为空`),
}).refine(
  (data) => new Date(data.startDate) < new Date(data.endDate),
  { message: '结束时间必须晚于开始时间', path: ['endDate'] }
);

// ============ 文本内容验证 ============

// 标题验证
export const titleSchema = z
  .string()
  .min(1, '标题不能为空')
  .max(100, '标题不能超过100个字符')
  .trim();

// 描述验证
export const descriptionSchema = z
  .string()
  .min(10, '描述至少需要10个字符')
  .max(5000, '描述不能超过5000个字符')
  .trim();

// 简短描述
export const shortDescriptionSchema = z
  .string()
  .min(1, '描述不能为空')
  .max(500, '描述不能超过500个字符')
  .trim();

// ============ 数组验证 ============

// 标签数组验证
export const tagsSchema = z
  .array(z.string())
  .min(1, '至少需要选择一个标签')
  .max(10, '最多只能选择10个标签');

// 可选标签
export const optionalTagsSchema = z
  .array(z.string())
  .max(10, '最多只能选择10个标签')
  .optional();

// ============ 文件验证 ============

// 图片文件验证
export const imageFileSchema = z
  .instanceof(File)
  .refine((file) => file.size <= 5 * 1024 * 1024, '图片大小不能超过5MB')
  .refine(
    (file) => ['image/jpeg', 'image/png', 'image/webp', 'image/gif'].includes(file.type),
    '只支持 JPG、PNG、WebP、GIF 格式'
  );

// 文档文件验证
export const documentFileSchema = z
  .instanceof(File)
  .refine((file) => file.size <= 10 * 1024 * 1024, '文件大小不能超过10MB')
  .refine(
    (file) => [
      'application/pdf',
      'application/msword',
      'application/vnd.openxmlformats-officedocument.wordprocessingml.document',
      'text/plain',
      'text/markdown',
    ].includes(file.type),
    '只支持 PDF、Word、TXT、Markdown 格式'
  );

// ============ 复合验证 ============

// 确认密码验证
export const createPasswordConfirmSchema = () => z.object({
  password: passwordSchema,
  confirmPassword: z.string().min(1, '请确认密码'),
}).refine(
  (data) => data.password === data.confirmPassword,
  { message: '两次输入的密码不一致', path: ['confirmPassword'] }
);

// 联系方式验证（邮箱或手机）
export const contactSchema = z
  .string()
  .min(1, '联系方式不能为空')
  .refine(
    (val) => {
      // 邮箱格式
      const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
      // 手机格式（中国）
      const phoneRegex = /^1[3-9]\d{9}$/;
      return emailRegex.test(val) || phoneRegex.test(val);
    },
    '请输入有效的邮箱或手机号'
  );

// ============ 条件验证辅助函数 ============

/**
 * 创建可选字段的 Schema
 */
export const optional = <T extends z.ZodTypeAny>(schema: T) =>
  schema.optional().or(z.literal(''));

/**
 * 创建条件必填字段
 */
export const conditionalRequired = <T extends z.ZodTypeAny>(
  schema: T,
  condition: boolean,
  message = '该字段为必填项'
) =>
  condition ? schema : schema.optional();

// ============ 错误消息本地化 ============

/**
 * Zod 错误消息本地化配置
 */
export const zodErrorMap: any = (issue: any, ctx: any) => {
  if (issue.code === z.ZodIssueCode.invalid_type) {
    if (issue.expected === 'string') {
      return { message: '请输入文本内容' };
    }
    if (issue.expected === 'number') {
      return { message: '请输入有效的数字' };
    }
  }
  if (issue.code === z.ZodIssueCode.too_small) {
    if (issue.type === 'string') {
      return { message: `至少需要${issue.minimum}个字符` };
    }
    if (issue.type === 'number') {
      return { message: `最小值为${issue.minimum}` };
    }
    if (issue.type === 'array') {
      return { message: `至少需要${issue.minimum}项` };
    }
  }
  if (issue.code === z.ZodIssueCode.too_big) {
    if (issue.type === 'string') {
      return { message: `不能超过${issue.maximum}个字符` };
    }
    if (issue.type === 'number') {
      return { message: `最大值为${issue.maximum}` };
    }
    if (issue.type === 'array') {
      return { message: `最多只能${issue.maximum}项` };
    }
  }
  return { message: ctx.defaultError };
};

// 设置全局错误消息
z.setErrorMap(zodErrorMap);
