import { useInterval } from './useInterval'
import { renderHook, act } from '@testing-library/react'
import { afterEach, beforeEach, describe, it, expect, vi } from 'vitest'

describe('useInterval', () => {
  beforeEach(() => {
    vi.useFakeTimers()
  })

  afterEach(() => {
    vi.useRealTimers()
  })

  it('should call callback after delay', () => {
    const callback = vi.fn()
    const delay = 1000

    const { result } = renderHook(() => useInterval(callback, delay))

    expect(callback).not.toHaveBeenCalled()

    act(() => {
      vi.advanceTimersByTime(1000)
    })

    expect(callback).toHaveBeenCalledTimes(1)
  })

  it('should not call callback when delay is null', () => {
    const callback = vi.fn()

    const { result } = renderHook(() => useInterval(callback, null))

    act(() => {
      vi.advanceTimersByTime(1000)
    })

    expect(callback).not.toHaveBeenCalled()
  })

  it('should call callback multiple times', () => {
    const callback = vi.fn()
    const delay = 500

    const { result } = renderHook(() => useInterval(callback, delay))

    act(() => {
      vi.advanceTimersByTime(1500)
    })

    expect(callback).toHaveBeenCalledTimes(3)
  })

  it('should stop calling after unmount', () => {
    const callback = vi.fn()
    const delay = 500

    const { unmount } = renderHook(() => useInterval(callback, delay))

    act(() => {
      vi.advanceTimersByTime(500)
    })

    expect(callback).toHaveBeenCalledTimes(1)

    unmount()

    act(() => {
      vi.advanceTimersByTime(1000)
    })

    expect(callback).toHaveBeenCalledTimes(1)
  })
})
