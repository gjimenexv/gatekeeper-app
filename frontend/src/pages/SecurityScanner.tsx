import { useState } from 'react'
import { Html5Qrcode } from 'html5-qrcode'
import { securityAPI } from '../services/api'

export default function SecurityScanner() {
  const [scanning, setScanning] = useState(false)
  const [result, setResult] = useState<any>(null)
  const [error, setError] = useState('')
  const [scanner, setScanner] = useState<Html5Qrcode | null>(null)

  const startScanning = async () => {
    try {
      const html5QrCode = new Html5Qrcode('reader')
      setScanner(html5QrCode)

      await html5QrCode.start(
        { facingMode: 'environment' },
        {
          fps: 10,
          qrbox: { width: 250, height: 250 }
        },
        onScanSuccess,
        onScanFailure
      )

      setScanning(true)
      setError('')
      setResult(null)
    } catch (err) {
      setError('Failed to start camera. Please ensure camera permissions are granted.')
      console.error('Error starting scanner:', err)
    }
  }

  const stopScanning = async () => {
    if (scanner) {
      try {
        await scanner.stop()
        scanner.clear()
      } catch (err) {
        console.error('Error stopping scanner:', err)
      }
    }
    setScanning(false)
  }

  const onScanSuccess = async (decodedText: string) => {
    stopScanning()

    try {
      const response = await securityAPI.validateQR(decodedText)
      setResult(response.data)
      setError('')
    } catch (err) {
      setError('Failed to validate QR code')
      console.error('Validation error:', err)
    }
  }

  const onScanFailure = (error: any) => {
    // Ignore scan failures (happens continuously while scanning)
  }

  return (
    <div className="max-w-2xl mx-auto">
      <div className="bg-white shadow sm:rounded-lg">
        <div className="px-4 py-5 sm:p-6">
          <h3 className="text-lg leading-6 font-medium text-gray-900">
            QR Code Scanner
          </h3>
          <div className="mt-5">
            <div id="reader" className="w-full" style={{ display: scanning ? 'block' : 'none' }}></div>

            {!scanning && !result && (
              <div className="text-center py-12">
                <svg
                  className="mx-auto h-12 w-12 text-gray-400"
                  fill="none"
                  viewBox="0 0 24 24"
                  stroke="currentColor"
                >
                  <path
                    strokeLinecap="round"
                    strokeLinejoin="round"
                    strokeWidth={2}
                    d="M12 4v1m6 11h2m-6 0h-2v4m0-11v3m0 0h.01M12 12h4.01M16 20h4M4 12h4m12 0h.01M5 8h2a1 1 0 001-1V5a1 1 0 00-1-1H5a1 1 0 00-1 1v2a1 1 0 001 1zm12 0h2a1 1 0 001-1V5a1 1 0 00-1-1h-2a1 1 0 00-1 1v2a1 1 0 001 1zM5 20h2a1 1 0 001-1v-2a1 1 0 00-1-1H5a1 1 0 00-1 1v2a1 1 0 001 1z"
                  />
                </svg>
                <h3 className="mt-2 text-sm font-medium text-gray-900">Scan QR Code</h3>
                <p className="mt-1 text-sm text-gray-500">
                  Click the button below to start scanning
                </p>
              </div>
            )}

            {error && (
              <div className="rounded-md bg-red-50 p-4 mb-4">
                <p className="text-sm text-red-800">{error}</p>
              </div>
            )}

            {result && (
              <div className={`rounded-md p-4 mb-4 ${result.valid ? 'bg-green-50' : 'bg-red-50'}`}>
                <div className="flex">
                  <div className="flex-shrink-0">
                    {result.valid ? (
                      <svg className="h-5 w-5 text-green-400" viewBox="0 0 20 20" fill="currentColor">
                        <path fillRule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.707-9.293a1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z" clipRule="evenodd" />
                      </svg>
                    ) : (
                      <svg className="h-5 w-5 text-red-400" viewBox="0 0 20 20" fill="currentColor">
                        <path fillRule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.707 7.293a1 1 0 00-1.414 1.414L8.586 10l-1.293 1.293a1 1 0 101.414 1.414L10 11.414l1.293 1.293a1 1 0 001.414-1.414L11.414 10l1.293-1.293a1 1 0 00-1.414-1.414L10 8.586 8.707 7.293z" clipRule="evenodd" />
                      </svg>
                    )}
                  </div>
                  <div className="ml-3 flex-1">
                    <h3 className={`text-sm font-medium ${result.valid ? 'text-green-800' : 'text-red-800'}`}>
                      {result.valid ? 'Entry Granted' : 'Entry Denied'}
                    </h3>
                    {result.valid && result.entry_details && (
                      <div className="mt-2 text-sm text-green-700">
                        <p><strong>Guest:</strong> {result.entry_details.guest_name}</p>
                        <p><strong>Landlord:</strong> {result.entry_details.landlord_name}</p>
                        <p><strong>Purpose:</strong> {result.entry_details.purpose}</p>
                        <p><strong>Type:</strong> {result.entry_details.entry_type}</p>
                      </div>
                    )}
                    {!result.valid && (
                      <p className="mt-2 text-sm text-red-700">{result.error}</p>
                    )}
                  </div>
                </div>
              </div>
            )}

            <div className="mt-5">
              {scanning ? (
                <button
                  onClick={stopScanning}
                  className="w-full inline-flex justify-center items-center px-4 py-2 border border-transparent shadow-sm text-sm font-medium rounded-md text-white bg-red-600 hover:bg-red-700"
                >
                  Stop Scanning
                </button>
              ) : (
                <button
                  onClick={startScanning}
                  className="w-full inline-flex justify-center items-center px-4 py-2 border border-transparent shadow-sm text-sm font-medium rounded-md text-white bg-indigo-600 hover:bg-indigo-700"
                >
                  Start Scanning
                </button>
              )}
            </div>

            {result && !scanning && (
              <div className="mt-3">
                <button
                  onClick={() => {
                    setResult(null)
                    setError('')
                  }}
                  className="w-full inline-flex justify-center items-center px-4 py-2 border border-gray-300 shadow-sm text-sm font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50"
                >
                  Scan Another Code
                </button>
              </div>
            )}
          </div>
        </div>
      </div>
    </div>
  )
}
