import { describe, it, expect, vi } from 'vitest'
import { renderHook } from '@testing-library/react'
import { useClient } from '../useClient'

// Mock transport
vi.mock('../transport', () => ({
    transport: {}
}))

// Mock @connectrpc/connect
vi.mock('@connectrpc/connect', () => ({
    createPromiseClient: vi.fn((service, _transport) => ({
        serviceName: service.typeName
    }))
}))

// Create a mock service type
const mockService = {
    typeName: 'MockService',
    methods: {}
}

describe('useClient', () => {
    it('returns a client instance', () => {
        const { result } = renderHook(() => useClient(mockService as any))
        expect(result.current).toBeDefined()
        expect(result.current.serviceName).toBe('MockService')
    })

    it('returns the same client instance on re-render', () => {
        const { result, rerender } = renderHook(() => useClient(mockService as any))
        const firstClient = result.current
        rerender()
        expect(result.current).toBe(firstClient)
    })

    it('returns different clients for different services', () => {
        const anotherService = {
            typeName: 'AnotherService',
            methods: {}
        }

        const { result: result1 } = renderHook(() => useClient(mockService as any))
        const { result: result2 } = renderHook(() => useClient(anotherService as any))

        expect(result1.current.serviceName).toBe('MockService')
        expect(result2.current.serviceName).toBe('AnotherService')
    })
})
