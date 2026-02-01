import { create } from 'zustand'
import { temperatureService } from '../services/temperatureService'
import { alertService } from '../services/alertService'

interface TemperatureReading {
  temp: number
  timestamp: string
}

interface Alert {
  temp: number
  timestamp: string
}

interface TemperatureStore {
  currentTemperature: { temp: string; timestamp: string } | null
  history: TemperatureReading[]
  alerts: Alert[]
  loading: boolean
  error: string | null
  fetchCurrentTemperature: () => Promise<void>
  fetchHistory: (limit: number) => Promise<void>
  fetchAlerts: (limit: number) => Promise<void>
}

export const useTemperatureStore = create<TemperatureStore>((set) => ({
  currentTemperature: null,
  history: [],
  alerts: [],
  loading: false,
  error: null,

  fetchCurrentTemperature: async () => {
    set({ loading: true, error: null })
    try {
      const data = await temperatureService.getCurrent()
      set({ currentTemperature: data, loading: false })
    } catch (error) {
      set({ error: 'Failed to fetch current temperature', loading: false })
    }
  },

  fetchHistory: async (limit: number) => {
    set({ loading: true, error: null })
    try {
      const data = await temperatureService.getHistory(limit)
      set({ history: data, loading: false })
    } catch (error) {
      set({ error: 'Failed to fetch temperature history', loading: false })
    }
  },

  fetchAlerts: async (limit: number) => {
    set({ loading: true, error: null })
    try {
      const data = await alertService.getAlerts(limit)
      set({ alerts: data, loading: false })
    } catch (error) {
      set({ error: 'Failed to fetch alerts', loading: false })
    }
  },
}))
