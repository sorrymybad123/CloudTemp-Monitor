import { useEffect } from 'react'
import { useTemperatureStore } from '../hooks/useTemperatureStore'
import CurrentTemperature from './CurrentTemperature'
import TemperatureChart from './TemperatureChart'
import AlertList from './AlertList'

const REFRESH_INTERVAL = 10000 // 10 seconds

function Dashboard() {
  const { fetchCurrentTemperature, fetchHistory, fetchAlerts, loading, error } = useTemperatureStore()

  useEffect(() => {
    // Initial fetch
    fetchCurrentTemperature()
    fetchHistory(360) // Last 1 hour (360 readings at 10-second intervals)
    fetchAlerts(100)

    // Set up auto-refresh
    const interval = setInterval(() => {
      fetchCurrentTemperature()
      fetchHistory(360)
      fetchAlerts(100)
    }, REFRESH_INTERVAL)

    return () => clearInterval(interval)
  }, [fetchCurrentTemperature, fetchHistory, fetchAlerts])

  return (
    <div className="container mx-auto px-4 py-8">
      <header className="mb-8">
        <h1 className="text-4xl font-bold text-gray-800">CloudTemp Monitor</h1>
        <p className="text-gray-600 mt-2">Real-time temperature monitoring system</p>
      </header>

      {error && (
        <div className="bg-red-100 border border-red-400 text-red-700 px-4 py-3 rounded mb-6">
          <strong className="font-bold">Error:</strong>
          <span className="block sm:inline">{error}</span>
        </div>
      )}

      {loading && (
        <div className="bg-blue-100 border border-blue-400 text-blue-700 px-4 py-3 rounded mb-6">
          Loading data...
        </div>
      )}

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <div className="lg:col-span-2">
          <CurrentTemperature />
        </div>

        <div className="lg:col-span-2">
          <TemperatureChart />
        </div>

        <div className="lg:col-span-2">
          <AlertList />
        </div>
      </div>
    </div>
  )
}

export default Dashboard
