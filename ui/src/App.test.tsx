import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen, fireEvent } from '@testing-library/react'
import { ChakraProvider } from '@chakra-ui/react'
import App from './App'

// Mock the useClient hook
vi.mock('./useClient', () => ({
    useClient: () => ({
        planTrip: vi.fn().mockResolvedValue({
            itineraries: []
        })
    })
}))

const wrapper = ({ children }: { children: React.ReactNode }) => (
    <ChakraProvider>{children}</ChakraProvider>
)

describe('App', () => {
    beforeEach(() => {
        vi.clearAllMocks()
    })

    it('renders the app title', () => {
        render(<App />, { wrapper })
        expect(screen.getByText('Traveling Man')).toBeInTheDocument()
    })

    it('renders the subtitle prompt', () => {
        render(<App />, { wrapper })
        expect(screen.getByText('Where do you want to go?')).toBeInTheDocument()
    })

    it('renders the query input', () => {
        render(<App />, { wrapper })
        expect(screen.getByPlaceholderText(/Ex: Trip to Paris/)).toBeInTheDocument()
    })

    it('renders the plan button', () => {
        render(<App />, { wrapper })
        expect(screen.getByRole('button', { name: 'Plan Trip' })).toBeInTheDocument()
    })

    it('allows typing in the query input', () => {
        render(<App />, { wrapper })
        const input = screen.getByPlaceholderText(/Ex: Trip to Paris/) as HTMLTextAreaElement
        fireEvent.change(input, { target: { value: 'Trip to Tokyo' } })
        expect(input.value).toBe('Trip to Tokyo')
    })

    it('renders meerkat mascot image', () => {
        render(<App />, { wrapper })
        expect(screen.getByAltText('Traveling Man Mascot')).toBeInTheDocument()
    })
})
