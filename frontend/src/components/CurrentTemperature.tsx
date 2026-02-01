import { useTemperatureStore } from '../hooks/useTemperatureStore'

function CurrentTemperature() {
  const { currentTemperature } = useTemperatureStore()

  if (!currentTemperature) {
    return (
      <div className="bg-white rounded-lg shadow-md p-6">
        <h2 className="text-xl font-semibold text-gray-700 mb-4">Current Temperature</h2>
        <p className="text-gray-500">Loading...</p>
      </div>
    )
  }

  const temp = parseFloat(currentTemperature.temp)
  const isAlert = temp > 30

  return (
    <div className={`bg-white rounded-lg shadow-md p-6 ${isAlert ? 'border-l-4 border-red-500' : ''}`}>
      <h2 className="text-xl font-semibold text-gray-700 mb-4">Current Temperature</h2>
      <div className="flex items-center justify-center">
        <div className={`text-7xl font-bold ${isAlert ? 'text-red-600' : 'text-blue-600'}`}>
          {temp.toFixed(1)}°C
        </div>
      </div>
      <p className="text-center text-gray-500 mt-4">
        Last updated: {new Date(currentTemperature.timestamp).toLocaleString()}
      </p>
      {isAlert && (
        <div className="mt-4 bg-red-100 text-red-700 px-4 py-2 rounded text-center">
          <strong>⚠️ High Temperature Alert!</strong> Temperature exceeds 30°C
        </div>
      )}
    </div>
  )
}

export default CurrentTemperature
