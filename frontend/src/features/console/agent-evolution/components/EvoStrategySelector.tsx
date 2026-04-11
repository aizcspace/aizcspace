/**
 * EvoStrategySelector — 进化策略选择器
 * 下拉选择 balanced/innovate/harden/repair-only，带说明和风险等级
 */

import React from 'react';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import { Badge } from '@/components/ui/badge';
import { cn } from '@/lib/utils';
import type { EvolveStrategy } from '../types';
import { STRATEGY_OPTIONS } from '../types';

interface EvoStrategySelectorProps {
  value: EvolveStrategy;
  onChange: (strategy: EvolveStrategy) => void;
  disabled?: boolean;
  className?: string;
}

const RISK_VARIANT: Record<string, 'default' | 'secondary' | 'destructive'> = {
  low: 'secondary',
  medium: 'default',
  high: 'destructive',
};

const RISK_LABEL: Record<string, string> = {
  low: '低风险',
  medium: '中风险',
  high: '高风险',
};

const EvoStrategySelector: React.FC<EvoStrategySelectorProps> = ({
  value,
  onChange,
  disabled = false,
  className,
}) => {
  const selected = STRATEGY_OPTIONS.find((o) => o.value === value);

  return (
    <div className={cn('flex flex-col gap-1.5', className)}>
      <Select
        value={value}
        onValueChange={(v) => onChange(v as EvolveStrategy)}
        disabled={disabled}
      >
        <SelectTrigger className="w-[200px]">
          <SelectValue placeholder="选择进化策略" />
        </SelectTrigger>
        <SelectContent>
          {STRATEGY_OPTIONS.map((opt) => (
            <SelectItem key={opt.value} value={opt.value}>
              <div className="flex items-center gap-2">
                <span>{opt.label}</span>
                <Badge
                  variant={RISK_VARIANT[opt.risk]}
                  className="text-[10px] px-1 py-0 h-4"
                >
                  {RISK_LABEL[opt.risk]}
                </Badge>
              </div>
            </SelectItem>
          ))}
        </SelectContent>
      </Select>

      {selected && (
        <p className="text-xs text-muted-foreground px-1">{selected.description}</p>
      )}
    </div>
  );
};

export default EvoStrategySelector;
