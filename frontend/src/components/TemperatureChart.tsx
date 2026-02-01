import {
  LineChart,
  Line,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  Legend,
  ResponsiveContainer,
} from 'recharts'
import { useTemperatureStore } from '../hooks/useTemperatureStore'

function TemperatureChart() {
  const { history } = useTemperatureStore()

  // Format data for Recharts
  const chartData = history.map((reading) => ({
    time: new Date(reading.timestamp).toLocaleTimeString(),
    temp: reading.temp,
  }))

  return (
    <div className="bg-white rounded-lg shadow-md p-6">
      <h2 className="text-xl font-semibold text-gray-700 mb-4">
        Temperature History (Last Hour)
      </h2>
      <ResponsiveContainer width="100%" height={400}>
        <LineChart data={chartData}>
          <CartesianGrid strokeDasharray="3 3" />
          <XAxis dataKey="time" />
          <YAxis
            domain={[20, 40]}
            label={{ value: 'Temperature (°C)', angle: -90, position: 'insideLeft' }}
          />
          <Tooltip />
          <Legend />
          <Line
            type="monotone"
            dataKey="temp"
            stroke="#2563eb"
            strokeWidth={2}
            dot={false}
            name="Temperature"
          />
          {/* Alert threshold line */}
          <Line
            type="monotone"
            dataKey={() => 30}
            stroke="#dc2626"
            strokeWidth={2}
            strokeDasharray="5 5"
            dot={false}
            name="Alert Threshold"
          />
        </LineChart>
      </ResponsiveContainer>
    </div>
  )
}

export default TemperatureChart
