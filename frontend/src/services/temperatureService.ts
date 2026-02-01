import axios from 'axios'

interface TemperatureReading {
  temp: number
  timestamp: string
}

interface CurrentTemperatureResponse {
  temp: string
  timestamp: string
}

const API_BASE_URL = import.meta.env.VITE_API_BASE_URL || '/api'

export const temperatureService = {
  async getCurrent(): Promise<CurrentTemperatureResponse> {
    const response = await axios.get<CurrentTemperatureResponse>(
      `${API_BASE_URL}/temperature/current`
    )
    return response.data
  },

  async getHistory(limit: number): Promise<TemperatureReading[]> {
    const response = await axios.get<TemperatureReading[]>(
      `${API_BASE_URL}/temperature/history`,
      { params: { limit } }
    )
    return response.data
  },
}
