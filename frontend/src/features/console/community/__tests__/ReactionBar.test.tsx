/**
 * ReactionBar 组件单元测试
 */

import { describe, it, expect, vi } from 'vitest';
import { render, screen, fireEvent } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { ReactionBar } from '../components/post/ReactionBar';

describe('ReactionBar', () => {
  const mockReactions: [string, { count: number; hasCurrentUser: boolean }][] = [
    ['👍', { count: 5, hasCurrentUser: true }],
    ['❤️', { count: 3, hasCurrentUser: false }],
    ['🎉', { count: 2, hasCurrentUser: false }],
  ];

  it('renders all reactions correctly', () => {
    render(
      <ReactionBar
        reactions={mockReactions}
        onReact={() => {}}
        onOpenPicker={() => {}}
      />
    );

    expect(screen.getByText('👍')).toBeInTheDocument();
    expect(screen.getByText('5')).toBeInTheDocument();
    expect(screen.getByText('❤️')).toBeInTheDocument();
    expect(screen.getByText('3')).toBeInTheDocument();
    expect(screen.getByText('🎉')).toBeInTheDocument();
    expect(screen.getByText('2')).toBeInTheDocument();
  });

  it('highlights reactions from current user', () => {
    render(
      <ReactionBar
        reactions={mockReactions}
        onReact={() => {}}
        onOpenPicker={() => {}}
      />
    );

    // 用户已添加的反应应该有特殊样式
    const userReaction = screen.getByText('👍').closest('button');
    expect(userReaction).toHaveClass('bg-blue-500/20');
  });

  it('calls onReact when reaction is clicked', async () => {
    const onReact = vi.fn();
    render(
      <ReactionBar
        reactions={mockReactions}
        onReact={onReact}
        onOpenPicker={() => {}}
      />
    );

    const reactionButton = screen.getByText('👍').closest('button');
    if (reactionButton) {
      await userEvent.click(reactionButton);
    }

    expect(onReact).toHaveBeenCalledWith('👍');
  });

  it('calls onOpenPicker when add button is clicked', async () => {
    const onOpenPicker = vi.fn();
    render(
      <ReactionBar
        reactions={mockReactions}
        onReact={() => {}}
        onOpenPicker={onOpenPicker}
      />
    );

    // 点击添加反应按钮
    const addButton = screen.getByTitle('添加反应');
    await userEvent.click(addButton);

    expect(onOpenPicker).toHaveBeenCalled();
  });

  it('renders empty state correctly', () => {
    render(
      <ReactionBar
        reactions={[]}
        onReact={() => {}}
        onOpenPicker={() => {}}
      />
    );

    // 只有添加按钮
    expect(screen.getByTitle('添加反应')).toBeInTheDocument();
    expect(screen.queryByText('👍')).not.toBeInTheDocument();
  });

  it('displays correct count for each reaction', () => {
    const reactions: [string, { count: number; hasCurrentUser: boolean }][] = [
      ['🔥', { count: 100, hasCurrentUser: false }],
    ];

    render(
      <ReactionBar
        reactions={reactions}
        onReact={() => {}}
        onOpenPicker={() => {}}
      />
    );

    expect(screen.getByText('100')).toBeInTheDocument();
  });
});
