import axios from 'axios'

interface Alert {
  temp: number
  timestamp: string
}

const API_BASE_URL = import.meta.env.VITE_API_BASE_URL || '/api'

export const alertService = {
  async getAlerts(limit: number): Promise<Alert[]> {
    const response = await axios.get<Alert[]>(`${API_BASE_URL}/alerts`, {
      params: { limit },
    })
    return response.data
  },
}
