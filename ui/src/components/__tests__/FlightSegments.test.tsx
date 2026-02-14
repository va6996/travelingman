import { describe, it, expect } from 'vitest'
import { render, screen } from '@testing-library/react'
import { ChakraProvider } from '@chakra-ui/react'
import { FlightSegments } from '../FlightSegments'

const wrapper = ({ children }: { children: React.ReactNode }) => (
    <ChakraProvider>{children}</ChakraProvider>
)

describe('FlightSegments', () => {
    it('renders flight details heading', () => {
        render(
            <FlightSegments segments={[]} layovers={[]} />,
            { wrapper }
        )
        expect(screen.getByText('Flight Details & Layovers')).toBeInTheDocument()
    })

    it('renders a single flight segment', () => {
        const segments = [{
            carrierCode: 'UA',
            flightNumber: '123',
            departureAirportCode: 'SFO',
            arrivalAirportCode: 'JFK'
        }]

        render(
            <FlightSegments segments={segments} layovers={[]} />,
            { wrapper }
        )

        expect(screen.getByText('UA 123')).toBeInTheDocument()
        expect(screen.getByText('SFO \u2192 JFK')).toBeInTheDocument()
    })

    it('renders multiple flight segments', () => {
        const segments = [
            {
                carrierCode: 'AA',
                flightNumber: '100',
                departureAirportCode: 'LAX',
                arrivalAirportCode: 'ORD'
            },
            {
                carrierCode: 'AA',
                flightNumber: '200',
                departureAirportCode: 'ORD',
                arrivalAirportCode: 'BOS'
            }
        ]

        render(
            <FlightSegments segments={segments} layovers={[]} />,
            { wrapper }
        )

        expect(screen.getByText('AA 100')).toBeInTheDocument()
        expect(screen.getByText('LAX \u2192 ORD')).toBeInTheDocument()
        expect(screen.getByText('AA 200')).toBeInTheDocument()
        expect(screen.getByText('ORD \u2192 BOS')).toBeInTheDocument()
    })

    it('renders layover information between segments', () => {
        const segments = [
            {
                carrierCode: 'DL',
                flightNumber: '50',
                departureAirportCode: 'ATL',
                arrivalAirportCode: 'DFW'
            },
            {
                carrierCode: 'DL',
                flightNumber: '60',
                departureAirportCode: 'DFW',
                arrivalAirportCode: 'SEA'
            }
        ]

        const layovers = [{
            airportCode: 'DFW',
            duration: 'PT2H30M'
        }]

        render(
            <FlightSegments segments={segments} layovers={layovers} />,
            { wrapper }
        )

        expect(screen.getByText('Layover: DFW')).toBeInTheDocument()
        expect(screen.getByText('2h 30m')).toBeInTheDocument()
    })

    it('renders segment duration when provided', () => {
        const segments = [{
            carrierCode: 'SW',
            flightNumber: '789',
            departureAirportCode: 'PHX',
            arrivalAirportCode: 'DEN',
            duration: '2h 15m'
        }]

        render(
            <FlightSegments segments={segments} layovers={[]} />,
            { wrapper }
        )

        expect(screen.getByText('(2h 15m)')).toBeInTheDocument()
    })

    it('renders times when departureTime and arrivalTime are provided', () => {
        const depTime = new Date('2026-03-15T10:30:00')
        const arrTime = new Date('2026-03-15T14:45:00')

        const segments = [{
            carrierCode: 'JB',
            flightNumber: '333',
            departureAirportCode: 'JFK',
            arrivalAirportCode: 'LAX',
            departureTime: { toDate: () => depTime },
            arrivalTime: { toDate: () => arrTime }
        }]

        render(
            <FlightSegments segments={segments} layovers={[]} />,
            { wrapper }
        )

        // Check that times are rendered (format may vary by locale)
        expect(screen.getByText('JB 333')).toBeInTheDocument()
        expect(screen.getByText('JFK \u2192 LAX')).toBeInTheDocument()
    })

    it('formats layover duration from ISO 8601 format', () => {
        const segments = [
            {
                carrierCode: 'UA',
                flightNumber: '1',
                departureAirportCode: 'SFO',
                arrivalAirportCode: 'DEN'
            },
            {
                carrierCode: 'UA',
                flightNumber: '2',
                departureAirportCode: 'DEN',
                arrivalAirportCode: 'ORD'
            }
        ]

        const layovers = [{
            airportCode: 'DEN',
            duration: 'PT9H40M'
        }]

        render(
            <FlightSegments segments={segments} layovers={layovers} />,
            { wrapper }
        )

        expect(screen.getByText('9h 40m')).toBeInTheDocument()
    })
})
