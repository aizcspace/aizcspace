/**
 * GAAS Platform - TypeScript 类型定义
 * 主入口文件
 */

export * from './contracts';

// 导出常用类型别名
export type Address = string;
export type Hash = string;
export type Timestamp = number;
export type BigNumberish = string | number | bigint;
